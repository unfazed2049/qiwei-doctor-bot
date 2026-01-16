package ai

import (
	"testing"
)

func TestParseDoctorInfo(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectName  string
	}{
		{
			name: "完整信息",
			input: `姓名：张三
工作单位：北京协和医院
科室：心内科
职称：主任医师
职务类别：教授
身份证：110101199001011234
银行卡号：6222021234567890123
银行类型：工商银行
电话号码：13812345678`,
			expectError: false,
			expectName:  "张三",
		},
		{
			name: "缺少姓名",
			input: `姓名：无
工作单位：北京协和医院
科室：心内科`,
			expectError: true,
		},
		{
			name: "部分信息为无",
			input: `姓名：李四
工作单位：无
科室：无
职称：主治医师
职务类别：无
身份证：无
银行卡号：无
银行类型：无
电话号码：13987654321`,
			expectError: false,
			expectName:  "李四",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := ParseDoctorInfo(tt.input)
			if tt.expectError {
				if err == nil {
					t.Errorf("期望返回错误，但没有错误")
				}
				return
			}

			if err != nil {
				t.Errorf("不期望返回错误，但返回了: %v", err)
				return
			}

			if info.Name != tt.expectName {
				t.Errorf("姓名不匹配，期望: %s, 实际: %s", tt.expectName, info.Name)
			}
		})
	}
}

func TestBaiLianClient_New(t *testing.T) {
	client := NewBaiLianClient("https://dashscope.aliyuncs.com/compatible-mode/v1", "test-api-key")
	if client == nil {
		t.Error("创建客户端失败")
	}
	if client.baseURL != "https://dashscope.aliyuncs.com/compatible-mode/v1" {
		t.Errorf("baseURL不正确: %s", client.baseURL)
	}
	if client.apiKey != "test-api-key" {
		t.Errorf("apiKey不正确: %s", client.apiKey)
	}
}
