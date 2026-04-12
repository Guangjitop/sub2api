package admin

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
)

func TestAntigravityGenerateAuthURL_默认使用Antigravity固定回调(t *testing.T) {
	got := antigravity.ResolveRedirectURI("")
	want := antigravity.DefaultRedirectURI
	if got != want {
		t.Fatalf("ResolveRedirectURI(\"\") = %q, want %q", got, want)
	}
}
