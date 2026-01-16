package feishu

import (
	"testing"
)

func TestBiTableClient_New(t *testing.T) {
	client := NewBiTableClient("test-app-id", "test-app-secret")
	if client == nil {
		t.Error("创建BiTableClient失败")
	}
	if client.tokenManager == nil {
		t.Error("tokenManager未初始化")
	}
	if client.client == nil {
		t.Error("http client未初始化")
	}
}

func TestCreateOrUpdateRecord_ValidateFields(t *testing.T) {
	client := NewBiTableClient("test-app-id", "test-app-secret")

	// 测试缺少姓名字段
	fields := map[string]interface{}{
		"工作单位": "测试医院",
	}

	_, _, err := client.CreateOrUpdateRecord("test-app-token", "test-table-id", fields)
	if err == nil {
		t.Error("期望返回错误（缺少姓名字段），但没有错误")
	}
}
