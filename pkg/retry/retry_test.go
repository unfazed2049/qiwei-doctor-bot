package retry

import (
	"errors"
	"testing"
	"time"
)

func TestDo_Success(t *testing.T) {
	attempts := 0
	err := Do(func() error {
		attempts++
		return nil
	}, &DefaultConfig)

	if err != nil {
		t.Errorf("期望成功，但返回错误: %v", err)
	}
	if attempts != 1 {
		t.Errorf("期望尝试1次，实际尝试了%d次", attempts)
	}
}

func TestDo_RetryAndSuccess(t *testing.T) {
	attempts := 0
	err := Do(func() error {
		attempts++
		if attempts < 2 {
			return errors.New("临时错误")
		}
		return nil
	}, &DefaultConfig)

	if err != nil {
		t.Errorf("期望最终成功，但返回错误: %v", err)
	}
	if attempts != 2 {
		t.Errorf("期望尝试2次，实际尝试了%d次", attempts)
	}
}

func TestDo_MaxAttemptsReached(t *testing.T) {
	attempts := 0
	config := Config{
		MaxAttempts:  3,
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     100 * time.Millisecond,
		Multiplier:   2.0,
	}

	err := Do(func() error {
		attempts++
		return errors.New("持续错误")
	}, &config)

	if err == nil {
		t.Error("期望返回错误，但成功了")
	}
	if attempts != 3 {
		t.Errorf("期望尝试3次，实际尝试了%d次", attempts)
	}
}

func TestDoWithResult_Success(t *testing.T) {
	attempts := 0
	result, err := DoWithResult(func() (string, error) {
		attempts++
		return "success", nil
	}, &DefaultConfig)

	if err != nil {
		t.Errorf("期望成功，但返回错误: %v", err)
	}
	if result != "success" {
		t.Errorf("期望返回'success'，实际返回'%s'", result)
	}
	if attempts != 1 {
		t.Errorf("期望尝试1次，实际尝试了%d次", attempts)
	}
}

func TestDoWithResult_RetryAndSuccess(t *testing.T) {
	attempts := 0
	result, err := DoWithResult(func() (int, error) {
		attempts++
		if attempts < 2 {
			return 0, errors.New("临时错误")
		}
		return 42, nil
	}, &DefaultConfig)

	if err != nil {
		t.Errorf("期望最终成功，但返回错误: %v", err)
	}
	if result != 42 {
		t.Errorf("期望返回42，实际返回%d", result)
	}
	if attempts != 2 {
		t.Errorf("期望尝试2次，实际尝试了%d次", attempts)
	}
}

func TestDo_ExponentialBackoff(t *testing.T) {
	attempts := 0
	config := Config{
		MaxAttempts:  3,
		InitialDelay: 50 * time.Millisecond,
		MaxDelay:     500 * time.Millisecond,
		Multiplier:   2.0,
	}

	start := time.Now()
	_ = Do(func() error {
		attempts++
		return errors.New("错误")
	}, &config)
	elapsed := time.Since(start)

	// 预期延迟: 50ms + 100ms = 150ms (第三次不延迟)
	// 允许一些误差
	if elapsed < 140*time.Millisecond || elapsed > 250*time.Millisecond {
		t.Errorf("指数退避时间不正确: %v", elapsed)
	}
}
