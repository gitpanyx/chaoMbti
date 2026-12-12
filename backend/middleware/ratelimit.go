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

// RateLimit 返回每身份每分钟最多 perMin 次请求的限流中间件（perMin<=0 表示不限制）
func RateLimit(perMin int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if perMin <= 0 {
			c.Next()
			return
		}

		now := time.Now()
		windowStart := now.Add(-time.Minute)
		key := rlIdentityKey(c)

		rlMu.Lock()
		kept := rlHits[key][:0]
		for _, t := range rlHits[key] {
			if t.After(windowStart) {
				kept = append(kept, t)
			}
		}

		if len(kept) >= perMin {
			rlHits[key] = kept
			rlMu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{"code": 429, "msg": "请求太频繁啦，喝杯茶稍后再试～"})
			c.Abort()
			return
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
		rlMu.Unlock()

		c.Next()
	}
}
