package admin

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDeriveAntigravityRedirectURI_Origin优先(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("POST", "http://internal.local/api/v1/admin/antigravity/oauth/auth-url", nil)
	req.Header.Set("Origin", "https://panel.example.com")
	c.Request = req

	got := deriveAntigravityRedirectURI(c)
	want := "https://panel.example.com/auth/callback"
	if got != want {
		t.Fatalf("deriveAntigravityRedirectURI() = %q, want %q", got, want)
	}
}

func TestDeriveAntigravityRedirectURI_ForwardedHost(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest("POST", "http://127.0.0.1:8085/api/v1/admin/antigravity/oauth/auth-url", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "oauth.example.com")
	c.Request = req

	got := deriveAntigravityRedirectURI(c)
	want := "https://oauth.example.com/auth/callback"
	if got != want {
		t.Fatalf("deriveAntigravityRedirectURI() = %q, want %q", got, want)
	}
}
