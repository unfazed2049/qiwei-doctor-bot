package retry

import (
	"fmt"
	"time"
)

// Config 重试配置
type Config struct {
	// MaxAttempts 最大尝试次数
	MaxAttempts int
	// InitialDelay 初始延迟时间
	InitialDelay time.Duration
	// MaxDelay 最大延迟时间
	MaxDelay time.Duration
	// Multiplier 指数因子
	Multiplier float64
}

// DefaultConfig 默认重试配置
var DefaultConfig = Config{
	MaxAttempts:  3,
	InitialDelay: 1 * time.Second,
	MaxDelay:     10 * time.Second,
	Multiplier:   2.0,
}

// Do 执行带重试的函数
// fn: 需要执行的函数，返回 error
// config: 重试配置，如果为 nil 则使用默认配置
func Do(fn func() error, config *Config) error {
	if config == nil {
		config = &DefaultConfig
	}

	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// 如果是最后一次尝试，直接返回错误
		if attempt == config.MaxAttempts {
			break
		}

		// 等待后重试
		time.Sleep(delay)

		// 计算下次延迟时间（指数退避）
		delay = time.Duration(float64(delay) * config.Multiplier)
		if delay > config.MaxDelay {
			delay = config.MaxDelay
		}
	}

	return fmt.Errorf("重试%d次后仍然失败: %w", config.MaxAttempts, lastErr)
}

// DoWithResult 执行带重试的函数并返回结果
// fn: 需要执行的函数，返回结果和 error
// config: 重试配置，如果为 nil 则使用默认配置
func DoWithResult[T any](fn func() (T, error), config *Config) (T, error) {
	if config == nil {
		config = &DefaultConfig
	}

	var lastErr error
	var result T
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		res, err := fn()
		if err == nil {
			return res, nil
		}

		lastErr = err

		// 如果是最后一次尝试，直接返回错误
		if attempt == config.MaxAttempts {
			break
		}

		// 等待后重试
		time.Sleep(delay)

		// 计算下次延迟时间（指数退避）
		delay = time.Duration(float64(delay) * config.Multiplier)
		if delay > config.MaxDelay {
			delay = config.MaxDelay
		}
	}

	return result, fmt.Errorf("重试%d次后仍然失败: %w", config.MaxAttempts, lastErr)
}
