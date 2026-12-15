// Package middleware 限流中间件（进程内滑动窗口）
package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	rlMu        sync.Mutex
	rlHits      = map[string][]time.Time{}
	rlLastSweep = time.Now()
)

// rlIdentityKey 限流主体键：登录用户用 "u:<id>"，未登录按 IP
func rlIdentityKey(c *gin.Context) string {
	if v, ok := c.Get("user_id"); ok {
		if id, ok := v.(uint); ok && id > 0 {
			return "u:" + strconv.FormatUint(uint64(id), 10)
		}
	}
	return "ip:" + c.ClientIP()
}

// allow 判定某身份在当前分钟窗口内是否放行（perMin<=0 表示不限制），并记录本次命中
func allow(key string, perMin int, now time.Time) bool {
	if perMin <= 0 {
		return true
	}
	windowStart := now.Add(-time.Minute)

	rlMu.Lock()
	defer rlMu.Unlock()

	kept := rlHits[key][:0]
	for _, t := range rlHits[key] {
		if t.After(windowStart) {
			kept = append(kept, t)
		}
	}

	if len(kept) >= perMin {
		rlHits[key] = kept
		return false
	}

	rlHits[key] = append(kept, now)

	// 周期性清理过期的 key，防止内存无限增长
	if now.Sub(rlLastSweep) > 5*time.Minute {
		for k, v := range rlHits {
			n := v[:0]
			for _, t := range v {
				if t.After(windowStart) {
					n = append(n, t)
				}
			}
			if len(n) == 0 {
				delete(rlHits, k)
			} else {
				rlHits[k] = n
			}
		}
		rlLastSweep = now
	}
	return true
}

// RateLimit 返回每身份每分钟最多 perMin 次请求的限流中间件（perMin<=0 表示不限制）
func RateLimit(perMin int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !allow(rlIdentityKey(c), perMin, time.Now()) {
			c.JSON(http.StatusTooManyRequests, gin.H{"code": 429, "msg": "请求太频繁啦，喝杯茶稍后再试～"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimitDynamic 与 RateLimit 相同，但每次请求都实时读取每分钟上限（用于可在线调整的额度策略）
func RateLimitDynamic(limitFn func() int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !allow(rlIdentityKey(c), limitFn(), time.Now()) {
			c.JSON(http.StatusTooManyRequests, gin.H{"code": 429, "msg": "请求太频繁啦，喝杯茶稍后再试～"})
			c.Abort()
			return
		}
		c.Next()
	}
}
