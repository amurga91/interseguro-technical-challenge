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

var ErrInvalidToken = errors.New("token inválido o expirado")

// Verifier valida JWT HS256 firmados con un secreto compartido
// (el mismo JWT_SECRET que usa el servicio de endosos al emitir el token).
type Verifier struct {
	secret []byte
	now    func() time.Time
}

func NewVerifier(secret string) *Verifier {
	return &Verifier{secret: []byte(secret), now: time.Now}
}

func (v *Verifier) sign(msg string) []byte {
	m := hmac.New(sha256.New, v.secret)
	m.Write([]byte(msg))
	return m.Sum(nil)
}

// Verify comprueba algoritmo, firma y expiración.
func (v *Verifier) Verify(token string) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ErrInvalidToken
	}
	enc := base64.RawURLEncoding

	headerRaw, err := enc.DecodeString(parts[0])
	if err != nil {
		return ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(headerRaw, &header) != nil || header.Alg != "HS256" {
		return ErrInvalidToken
	}

	sig, err := enc.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, v.sign(parts[0]+"."+parts[1])) {
		return ErrInvalidToken
	}

	payloadRaw, err := enc.DecodeString(parts[1])
	if err != nil {
		return ErrInvalidToken
	}
	var claims struct {
		Exp *int64 `json:"exp"`
	}
	if json.Unmarshal(payloadRaw, &claims) != nil || claims.Exp == nil || v.now().Unix() >= *claims.Exp {
		return ErrInvalidToken
	}
	return nil
}

// Issue genera un token HS256 (usado en pruebas; el login real vive en el servicio de endosos).
func (v *Verifier) Issue(subject string, ttl time.Duration) string {
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, _ := json.Marshal(map[string]any{"sub": subject, "iat": v.now().Unix(), "exp": v.now().Add(ttl).Unix()})
	body := header + "." + enc.EncodeToString(payload)
	return body + "." + enc.EncodeToString(v.sign(body))
}
