package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func runWithRole(role string, hasAdminID bool) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) {
		if role != "" {
			c.Set("auth_role", role)
		}
		if hasAdminID {
			c.Set("admin_id", uint(1))
		}
		c.Next()
	}, RequireAdmin(), func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireAdmin(t *testing.T) {
	if code := runWithRole("admin", true); code != http.StatusOK {
		t.Fatalf("管理员应放行，实际 %d", code)
	}
	if code := runWithRole("user", false); code != http.StatusForbidden {
		t.Fatalf("普通用户应 403，实际 %d", code)
	}
	if code := runWithRole("admin", false); code != http.StatusForbidden {
		t.Fatalf("缺 admin_id 应 403，实际 %d", code)
	}
}
