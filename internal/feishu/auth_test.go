package feishu

import (
	"testing"
	"time"
)

func TestTokenManager_New(t *testing.T) {
	tm := NewTokenManager("test-app-id", "test-app-secret")
	if tm == nil {
		t.Error("创建TokenManager失败")
	}
	if tm.appID != "test-app-id" {
		t.Errorf("appID不正确: %s", tm.appID)
	}
	if tm.appSecret != "test-app-secret" {
		t.Errorf("appSecret不正确: %s", tm.appSecret)
	}
}

func TestTokenManager_Cache(t *testing.T) {
	tm := NewTokenManager("test-app-id", "test-app-secret")

	// 模拟设置token
	tm.mu.Lock()
	tm.accessToken = "test-token"
	tm.expiresAt = time.Now().Add(1 * time.Hour)
	tm.mu.Unlock()

	// 检查是否使用缓存
	tm.mu.RLock()
	if tm.accessToken != "test-token" {
		t.Errorf("缓存的token不正确: %s", tm.accessToken)
	}
	if !time.Now().Before(tm.expiresAt) {
		t.Error("token过期时间不正确")
	}
	tm.mu.RUnlock()
}
