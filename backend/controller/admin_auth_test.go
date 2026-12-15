package controller

import (
	"os"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestSignAdminToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")
	tokenStr, err := signAdminToken(7, "ops")
	if err != nil {
		t.Fatalf("签发失败: %v", err)
	}

	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(tokenStr, claims, func(tk *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if claims["role"] != "admin" {
		t.Fatalf("role 应为 admin，实际 %v", claims["role"])
	}
	if claims["admin_role"] != "ops" {
		t.Fatalf("admin_role 应为 ops，实际 %v", claims["admin_role"])
	}
	if claims["admin_id"].(float64) != 7 {
		t.Fatalf("admin_id 应为 7，实际 %v", claims["admin_id"])
	}
	if _, ok := claims["user_id"]; ok {
		t.Fatalf("管理员 token 不应包含 user_id")
	}
}
