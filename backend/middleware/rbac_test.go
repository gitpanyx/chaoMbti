package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func runPerm(adminRole string, key string) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) {
		if adminRole != "" {
			c.Set("admin_role", adminRole)
		}
		c.Next()
	}, RequirePermission(key), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequirePermission(t *testing.T) {
	// super 短路放行
	if code := runPerm("super", "role:manage"); code != http.StatusOK {
		t.Fatalf("super 应放行，实际 %d", code)
	}
	// 无角色 → 403
	if code := runPerm("", "dashboard"); code != http.StatusForbidden {
		t.Fatalf("无角色应 403，实际 %d", code)
	}
}
