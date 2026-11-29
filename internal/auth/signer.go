package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var ErrInvalidToken = errors.New("invalid or expired token")

// Signer issues short, tamper-proof tokens. The purpose is part of the signed
// payload so a token minted for one flow can never be replayed in another.
type Signer struct{ key []byte }

func NewSigner(secret []byte) *Signer {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("postview-signer-v1"))
	return &Signer{key: mac.Sum(nil)}
}

type envelope struct {
	Purpose string          `json:"p"`
	Expires int64           `json:"e"`
	Data    json.RawMessage `json:"d"`
}

func (s *Signer) Sign(purpose string, data any, ttl time.Duration) (string, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(envelope{Purpose: purpose, Expires: time.Now().Add(ttl).Unix(), Data: raw})
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(body)
	return enc + "." + s.mac(enc), nil
}

func (s *Signer) Verify(purpose, token string, out any) error {
	enc, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.mac(enc))) {
		return ErrInvalidToken
	}
	body, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return ErrInvalidToken
	}
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil || env.Purpose != purpose || time.Now().Unix() > env.Expires {
		return ErrInvalidToken
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return ErrInvalidToken
	}
	return nil
}

func (s *Signer) mac(data string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
