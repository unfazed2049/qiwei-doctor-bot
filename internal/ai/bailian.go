package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"qiwei-doctor-bot/pkg/retry"
	"strings"
	"time"
)

// BaiLianClient 阿里云百炼客户端
type BaiLianClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewBaiLianClient 创建百炼客户端
func NewBaiLianClient(baseURL, apiKey string) *BaiLianClient {
	return &BaiLianClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Message 消息结构
type Message struct {
	Role    string    `json:"role"`
	Content []Content `json:"content"`
}

// Content 内容结构（支持文本和图片）
type Content struct {
	Type     string    `json:"type"`                // "text" 或 "image_url"
	Text     string    `json:"text,omitempty"`      // 文本内容
	ImageURL *ImageURL `json:"image_url,omitempty"` // 图片URL
}

// ImageURL 图片URL结构
type ImageURL struct {
	URL string `json:"url"` // 支持 http/https URL 或 base64 格式
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice 选择项
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage 使用量统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail 错误详情
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

// ExtractDoctorInfo 从图片中提取医生信息
// imagePaths: 图片文件路径列表（Base64编码）
func (c *BaiLianClient) ExtractDoctorInfo(base64Images []string) (string, error) {
	// 构造提示词
	prompt := `以下是同一个人的多张图片，请整合所有图片中的信息，提取并总结出统一的结果：
需要提取的字段及限定范围：
1. 姓名：该人员的姓名（多张图片不一致时以最清晰的为准）
2. 工作单位：该人员的医院名称（格式为"某某医院"，无则填"无"）
3. 科室：该人员的科室名称（格式为"某某科"，无则填"无"）
4. 职称：仅从"主任医师、副主任医师、主治医师、医师、医士"中选择
5. 职务类别：仅从"教授、副教授、博士、博士后、主任、副主任、博士生导师"中选择
6. 身份证：该人员的身份证
7. 银行卡号：该人员的银行卡号
8. 银行类型：该银行卡的银行类型
9. 电话号码：该人员的电话号码

输出要求：
1. 严格按以下格式输出，每个字段单独一行：
姓名：内容
工作单位：内容
科室：内容
职称：内容
职务类别：内容
身份证：内容
银行卡号：内容
银行类型：内容
电话号码：内容
2. 多张图片信息不一致时，在内容后标注来源
3. 无对应信息的字段填"无"
4. 只输出上述内容，不要其他多余文字`

	// 构造消息内容
	contents := []Content{
		{
			Type: "text",
			Text: prompt,
		},
	}

	// 添加所有图片
	for _, base64Image := range base64Images {
		contents = append(contents, Content{
			Type: "image_url",
			ImageURL: &ImageURL{
				URL: fmt.Sprintf("data:image/jpeg;base64,%s", base64Image),
			},
		})
	}

	// 构造请求
	request := ChatRequest{
		Model: "qwen-vl-plus",
		Messages: []Message{
			{
				Role:    "user",
				Content: contents,
			},
		},
	}

	// 使用重试机制发送请求
	var response *ChatResponse
	err := retry.Do(func() error {
		resp, err := c.chat(request)
		if err != nil {
			return err
		}
		response = resp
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

	// 提取响应内容
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("百炼API返回空响应")
	}

	// 获取第一个content中的text
	if len(response.Choices[0].Message.Content) == 0 {
		return "", fmt.Errorf("百炼API返回内容为空")
	}

	return response.Choices[0].Message.Content[0].Text, nil
}

// chat 发送聊天请求
func (c *BaiLianClient) chat(request ChatRequest) (*ChatResponse, error) {
	// 序列化请求
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("%s/chat/completions", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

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

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err != nil {
			return nil, fmt.Errorf("百炼API返回错误 (状态码: %d): %s", resp.StatusCode, string(respBody))
		}
		return nil, fmt.Errorf("百炼API返回错误: %s", errResp.Error.Message)
	}

	// 解析响应
	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &chatResp, nil
}

// DoctorInfo 医生信息结构
type DoctorInfo struct {
	Name        string `json:"name"`         // 姓名
	Hospital    string `json:"hospital"`     // 工作单位
	Department  string `json:"department"`   // 科室
	Title       string `json:"title"`        // 职称
	Position    string `json:"position"`     // 职务类别
	IDCard      string `json:"id_card"`      // 身份证
	BankCard    string `json:"bank_card"`    // 银行卡号
	BankType    string `json:"bank_type"`    // 银行类型
	PhoneNumber string `json:"phone_number"` // 电话号码
}

// ParseDoctorInfo 解析医生信息文本
func ParseDoctorInfo(text string) (*DoctorInfo, error) {
	info := &DoctorInfo{}
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "：", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "姓名":
			info.Name = value
		case "工作单位":
			info.Hospital = value
		case "科室":
			info.Department = value
		case "职称":
			info.Title = value
		case "职务类别":
			info.Position = value
		case "身份证":
			info.IDCard = value
		case "银行卡号":
			info.BankCard = value
		case "银行类型":
			info.BankType = value
		case "电话号码":
			info.PhoneNumber = value
		}
	}

	// 验证姓名必须存在
	if info.Name == "" || info.Name == "无" {
		return nil, fmt.Errorf("未找到有效的姓名信息")
	}

	return info, nil
}
