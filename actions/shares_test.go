package actions

import (
	"encoding/base64"
	"testing"
)

func TestNewShareTokenProducesUniqueURLSafeTokens(t *testing.T) {
	seen := make(map[string]struct{}, 100)

	for range 100 {
		token, err := newShareToken()
		if err != nil {
			t.Fatalf("newShareToken: %v", err)
		}
		if len(token) != 43 {
			t.Fatalf("expected a 43-character token, got %d characters", len(token))
		}
		if _, err := base64.RawURLEncoding.DecodeString(token); err != nil {
			t.Fatalf("expected a URL-safe token without padding, got %q: %v", token, err)
		}
		if _, duplicate := seen[token]; duplicate {
			t.Fatalf("newShareToken repeated %q", token)
		}
		seen[token] = struct{}{}
	}
}
