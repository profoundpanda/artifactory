package auth

import (
	"testing"
	"time"
)

func TestSignerPurposeAndExpiry(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	tok, err := s.Sign("handoff", map[string]string{"uid": "u1"}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]string
	if err := s.Verify("handoff", tok, &out); err != nil || out["uid"] != "u1" {
		t.Fatalf("verify: %v %v", out, err)
	}
	if err := s.Verify("session", tok, &out); err == nil {
		t.Fatal("token must not verify for a different purpose")
	}
	if err := s.Verify("handoff", tok+"x", &out); err == nil {
		t.Fatal("tampered token must not verify")
	}
	expired, _ := s.Sign("handoff", nil, -time.Second)
	if err := s.Verify("handoff", expired, nil); err == nil {
		t.Fatal("expired token must not verify")
	}
}

func TestNoncesSingleUse(t *testing.T) {
	n := NewNonces()
	if !n.Use("a", time.Minute) || n.Use("a", time.Minute) {
		t.Fatal("nonce should be usable exactly once")
	}
}

func TestPKCE(t *testing.T) {
	v := RandomToken("")
	if !VerifyPKCE(v, PKCEChallenge(v)) || VerifyPKCE(v, PKCEChallenge(v+"x")) {
		t.Fatal("pkce mismatch")
	}
}

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("correct horse", h) || VerifyPassword("wrong", h) {
		t.Fatal("password verification mismatch")
	}
}
