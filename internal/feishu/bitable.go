package feishu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"qiwei-doctor-bot/pkg/retry"
	"time"
)

// BiTableClient 飞书多维表格客户端
type BiTableClient struct {
	tokenManager *TokenManager
	client       *http.Client
}

// NewBiTableClient 创建多维表格客户端
func NewBiTableClient(appID, appSecret string) *BiTableClient {
	return &BiTableClient{
		tokenManager: NewTokenManager(appID, appSecret),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Record 记录结构
type Record struct {
	RecordID string                 `json:"record_id,omitempty"` // 记录ID
	Fields   map[string]interface{} `json:"fields"`              // 字段
}

// SearchRequest 搜索请求
type SearchRequest struct {
	FieldNames []string `json:"field_names,omitempty"` // 要返回的字段名
	Filter     *Filter  `json:"filter,omitempty"`      // 筛选条件
	PageSize   int      `json:"page_size,omitempty"`   // 每页大小
	PageToken  string   `json:"page_token,omitempty"`  // 分页token
}

// Filter 筛选条件
type Filter struct {
	Conjunction string      `json:"conjunction"` // "and" 或 "or"
	Conditions  []Condition `json:"conditions"`  // 条件列表
}

// Condition 单个筛选条件
type Condition struct {
	FieldName string   `json:"field_name"` // 字段名
	Operator  string   `json:"operator"`   // 操作符: "is", "contains", "isEmpty" 等
	Value     []string `json:"value"`      // 值列表
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		HasMore   bool     `json:"has_more"`
		PageToken string   `json:"page_token"`
		Total     int      `json:"total"`
		Items     []Record `json:"items"`
	} `json:"data"`
}

// CreateRequest 创建记录请求
type CreateRequest struct {
	Fields map[string]interface{} `json:"fields"` // 字段
}

// CreateResponse 创建记录响应
type CreateResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Record Record `json:"record"`
	} `json:"data"`
}

// UpdateRequest 更新记录请求
type UpdateRequest struct {
	Fields map[string]interface{} `json:"fields"` // 字段
}

// UpdateResponse 更新记录响应
type UpdateResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Record Record `json:"record"`
	} `json:"data"`
}

// SearchRecordsByName 根据姓名搜索记录
func (c *BiTableClient) SearchRecordsByName(appToken, tableID, name string) ([]Record, error) {
	request := SearchRequest{
		Filter: &Filter{
			Conjunction: "and",
			Conditions: []Condition{
				{
					FieldName: "姓名",
					Operator:  "is",
					Value:     []string{name},
				},
			},
		},
		PageSize: 10,
	}

	var records []Record
	err := retry.Do(func() error {
		recs, err := c.searchRecords(appToken, tableID, request)
		if err != nil {
			return err
		}
		records = recs
		return nil
	}, &retry.Config{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     4 * time.Second,
		Multiplier:   2.0,
	})

	if err != nil {
		return nil, err
	}

	return records, nil
}

// searchRecords 搜索记录
func (c *BiTableClient) searchRecords(appToken, tableID string, request SearchRequest) ([]Record, error) {
	// 获取访问Token
	accessToken, err := c.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取访问Token失败: %w", err)
	}

	// 序列化请求
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("https://open.feishu.cn/open-apis/bitable/v1/apps/%s/tables/%s/records/search", appToken, tableID)
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var searchResp SearchResponse
	if err := json.Unmarshal(respBody, &searchResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查返回码
	if searchResp.Code != 0 {
		return nil, fmt.Errorf("搜索记录失败 (code: %d): %s", searchResp.Code, searchResp.Msg)
	}

	return searchResp.Data.Items, nil
}

// CreateRecord 创建记录
func (c *BiTableClient) CreateRecord(appToken, tableID string, fields map[string]interface{}) (string, error) {
	var recordID string

	err := retry.Do(func() error {
		id, err := c.createRecord(appToken, tableID, fields)
		if err != nil {
			return err
		}
		recordID = id
		return nil
	}, &retry.Config{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     4 * time.Second,
		Multiplier:   2.0,
	})

	if err != nil {
		return "", err
	}

	return recordID, nil
}

// createRecord 创建记录（内部）
func (c *BiTableClient) createRecord(appToken, tableID string, fields map[string]interface{}) (string, error) {
	// 获取访问Token
	accessToken, err := c.tokenManager.GetAccessToken()
	if err != nil {
		return "", fmt.Errorf("获取访问Token失败: %w", err)
	}

	// 构造请求
	request := CreateRequest{
		Fields: fields,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("https://open.feishu.cn/open-apis/bitable/v1/apps/%s/tables/%s/records", appToken, tableID)
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var createResp CreateResponse
	if err := json.Unmarshal(respBody, &createResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查返回码
	if createResp.Code != 0 {
		return "", fmt.Errorf("创建记录失败 (code: %d): %s", createResp.Code, createResp.Msg)
	}

	return createResp.Data.Record.RecordID, nil
}

// UpdateRecord 更新记录
func (c *BiTableClient) UpdateRecord(appToken, tableID, recordID string, fields map[string]interface{}) error {
	err := retry.Do(func() error {
		return c.updateRecord(appToken, tableID, recordID, fields)
	}, &retry.Config{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     4 * time.Second,
		Multiplier:   2.0,
	})

	return err
}

// updateRecord 更新记录（内部）
func (c *BiTableClient) updateRecord(appToken, tableID, recordID string, fields map[string]interface{}) error {
	// 获取访问Token
	accessToken, err := c.tokenManager.GetAccessToken()
	if err != nil {
		return fmt.Errorf("获取访问Token失败: %w", err)
	}

	// 构造请求
	request := UpdateRequest{
		Fields: fields,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("https://open.feishu.cn/open-apis/bitable/v1/apps/%s/tables/%s/records/%s", appToken, tableID, recordID)
	req, err := http.NewRequest("PUT", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var updateResp UpdateResponse
	if err := json.Unmarshal(respBody, &updateResp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查返回码
	if updateResp.Code != 0 {
		return fmt.Errorf("更新记录失败 (code: %d): %s", updateResp.Code, updateResp.Msg)
	}

	return nil
}

// CreateOrUpdateRecord 创建或更新记录（根据姓名查询）
func (c *BiTableClient) CreateOrUpdateRecord(appToken, tableID string, fields map[string]interface{}) (recordID string, isNew bool, err error) {
	// 获取姓名字段
	name, ok := fields["姓名"].(string)
	if !ok || name == "" {
		return "", false, fmt.Errorf("姓名字段不能为空")
	}

	// 搜索是否存在该记录
	records, err := c.SearchRecordsByName(appToken, tableID, name)
	if err != nil {
		return "", false, fmt.Errorf("搜索记录失败: %w", err)
	}

	// 如果不存在，创建新记录
	if len(records) == 0 {
		recordID, err := c.CreateRecord(appToken, tableID, fields)
		if err != nil {
			return "", false, fmt.Errorf("创建记录失败: %w", err)
		}
		return recordID, true, nil
	}

	// 如果存在，更新第一条记录
	existingRecordID := records[0].RecordID
	err = c.UpdateRecord(appToken, tableID, existingRecordID, fields)
	if err != nil {
		return "", false, fmt.Errorf("更新记录失败: %w", err)
	}

	return existingRecordID, false, nil
}
