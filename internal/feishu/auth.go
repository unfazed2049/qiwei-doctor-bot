package feishu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"qiwei-doctor-bot/pkg/retry"
	"sync"
	"time"
)

// TokenManager 飞书Token管理器
type TokenManager struct {
	appID     string
	appSecret string
	client    *http.Client

	// Token缓存
	mu          sync.RWMutex
	accessToken string
	expiresAt   time.Time
}

// NewTokenManager 创建Token管理器
func NewTokenManager(appID, appSecret string) *TokenManager {
	return &TokenManager{
		appID:     appID,
		appSecret: appSecret,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// TenantAccessTokenRequest 获取token请求
type TenantAccessTokenRequest struct {
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
}

// TenantAccessTokenResponse 获取token响应
type TenantAccessTokenResponse struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"` // 过期时间，单位：秒
}

// GetAccessToken 获取访问Token（带缓存）
func (tm *TokenManager) GetAccessToken() (string, error) {
	// 检查缓存
	tm.mu.RLock()
	if tm.accessToken != "" && time.Now().Before(tm.expiresAt) {
		token := tm.accessToken
		tm.mu.RUnlock()
		return token, nil
	}
	tm.mu.RUnlock()

	// 刷新Token
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// 双重检查（避免并发重复请求）
	if tm.accessToken != "" && time.Now().Before(tm.expiresAt) {
		return tm.accessToken, nil
	}

	// 请求新Token
	token, expire, err := tm.fetchAccessToken()
	if err != nil {
		return "", err
	}

	// 更新缓存（提前5分钟过期）
	tm.accessToken = token
	tm.expiresAt = time.Now().Add(time.Duration(expire)*time.Second - 5*time.Minute)

	return token, nil
}

// fetchAccessToken 从服务器获取新Token
func (tm *TokenManager) fetchAccessToken() (string, int, error) {
	var token string
	var expire int

	err := retry.Do(func() error {
		t, exp, err := tm.requestToken()
		if err != nil {
			return err
		}
		token = t
		expire = exp
		return nil
	}, &retry.Config{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     4 * time.Second,
		Multiplier:   2.0,
	})

	if err != nil {
		return "", 0, err
	}

	return token, expire, nil
}

// requestToken 发送Token请求
func (tm *TokenManager) requestToken() (string, int, error) {
	// 构造请求
	request := TenantAccessTokenRequest{
		AppID:     tm.appID,
		AppSecret: tm.appSecret,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return "", 0, fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := "https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal"
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return "", 0, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := tm.client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var tokenResp TenantAccessTokenResponse
	if err := json.Unmarshal(respBody, &tokenResp); err != nil {
		return "", 0, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查返回码
	if tokenResp.Code != 0 {
		return "", 0, fmt.Errorf("获取Token失败 (code: %d): %s", tokenResp.Code, tokenResp.Msg)
	}

	if tokenResp.TenantAccessToken == "" {
		return "", 0, fmt.Errorf("获取到空的Token")
	}

	return tokenResp.TenantAccessToken, tokenResp.Expire, nil
}

// RefreshToken 强制刷新Token
func (tm *TokenManager) RefreshToken() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// 清空缓存
	tm.accessToken = ""
	tm.expiresAt = time.Time{}

	// 请求新Token
	token, expire, err := tm.fetchAccessToken()
	if err != nil {
		return err
	}

	// 更新缓存
	tm.accessToken = token
	tm.expiresAt = time.Now().Add(time.Duration(expire)*time.Second - 5*time.Minute)

	return nil
}
