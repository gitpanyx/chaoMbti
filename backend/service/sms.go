// Package service 短信验证码：下发、校验与防刷。
//
// 当前仅接入 mock 服务商（不真正发短信，验证码由接口在非生产环境下回显），
// 后续接入真实服务商时，在 dispatchSms 中按 cfg.Provider 增加分支即可，调用方无需改动。
// 验证码为进程内存储（短时效、一次性），重启后失效，符合其临时凭证的定位。
package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"sync"
	"time"

	"mini-app-backend/config"
)

// PhonePattern 中国大陆手机号校验规则（与前端保持一致）
var PhonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

// MaxSmsAttempts 单个验证码允许的最大校验失败次数，超过即作废
const MaxSmsAttempts = 5

// smsCodeEntry 某个手机号当前生效的验证码
type smsCodeEntry struct {
	code      string
	expiresAt time.Time
	attempts  int
}

var (
	smsMu        sync.Mutex
	smsCodes     = map[string]smsCodeEntry{} // 手机号 → 当前验证码
	smsLastSent  = map[string]time.Time{}    // 手机号 → 上次发送时间（防重发）
	smsSentDay   = map[string]string{}       // 手机号 → 计数所属日期
	smsSentCount = map[string]int{}          // 手机号 → 当日发送次数
)

// SendSmsCode 为手机号生成并下发验证码，返回本次验证码（供非生产环境回显调试）。
// 触发重发间隔或每日上限时返回错误，不会真正下发。
func SendSmsCode(phone string, cfg config.SMSConfig) (string, error) {
	now := time.Now()

	smsMu.Lock()
	if last, ok := smsLastSent[phone]; ok {
		if cooldown := time.Duration(cfg.CooldownSeconds) * time.Second; cooldown > 0 && now.Sub(last) < cooldown {
			wait := int((cooldown - now.Sub(last)).Seconds()) + 1
			smsMu.Unlock()
			return "", fmt.Errorf("发送太频繁，请 %d 秒后再试", wait)
		}
	}
	day := now.Format("20060102")
	if smsSentDay[phone] != day {
		smsSentDay[phone] = day
		smsSentCount[phone] = 0
	}
	if cfg.DailyLimitPerPhone > 0 && smsSentCount[phone] >= cfg.DailyLimitPerPhone {
		smsMu.Unlock()
		return "", fmt.Errorf("今日验证码次数已达上限，请明日再试")
	}

	code := randomSmsCode()
	smsCodes[phone] = smsCodeEntry{code: code, expiresAt: now.Add(time.Duration(cfg.CodeTTLSeconds) * time.Second)}
	smsLastSent[phone] = now
	smsSentCount[phone]++
	smsMu.Unlock()

	if err := dispatchSms(phone, code, cfg); err != nil {
		return "", err
	}
	return code, nil
}

// VerifySmsCode 校验验证码；校验通过即消费掉（一次性），失败累计次数超限则作废。
// 无论成功与否都会清理已过期或超限的记录。
func VerifySmsCode(phone, code string) error {
	smsMu.Lock()
	defer smsMu.Unlock()

	entry, ok := smsCodes[phone]
	if !ok {
		return fmt.Errorf("请先获取验证码")
	}
	if time.Now().After(entry.expiresAt) {
		delete(smsCodes, phone)
		return fmt.Errorf("验证码已过期，请重新获取")
	}
	if entry.attempts >= MaxSmsAttempts {
		delete(smsCodes, phone)
		return fmt.Errorf("尝试次数过多，请重新获取验证码")
	}
	if entry.code != code {
		entry.attempts++
		smsCodes[phone] = entry
		return fmt.Errorf("验证码不正确")
	}
	delete(smsCodes, phone)
	return nil
}

// randomSmsCode 生成 6 位数字验证码（加密安全随机）
func randomSmsCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "000000"
	}
	return fmt.Sprintf("%06d", n.Int64())
}

// dispatchSms 按配置的服务商下发短信
func dispatchSms(phone, code string, cfg config.SMSConfig) error {
	switch cfg.Provider {
	case "", "mock":
		// Mock 模式不真正发短信：验证码由控制器在非生产环境下回显给前端调试。
		return nil
	default:
		return fmt.Errorf("短信服务商 %q 尚未接入", cfg.Provider)
	}
}
