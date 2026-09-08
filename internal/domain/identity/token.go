// Package identity is the in-process identity module (ADR-009). It owns access
// token verification and school membership resolution (school_users is the
// source of truth for membership + role, ADR-013).
package identity

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// Verifier verifies HMAC-signed access tokens locally, without calling a remote
// identity service (ADR-009 / architecture §16).
type Verifier struct {
	secret []byte
}

// NewVerifier builds a token verifier from the shared JWT secret.
func NewVerifier(secret string) *Verifier {
	return &Verifier{secret: []byte(secret)}
}

// Verify validates the token signature and expiry and returns the subject
// (user id). Access tokens carry minimal claims (sub, iss, exp) per ADR-009.
func (v *Verifier) Verify(token string) (string, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.secret, nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return "", errors.New("invalid token claims")
	}
	if typ, _ := claims["typ"].(string); typ == typeRefresh {
		return "", errors.New("refresh token cannot be used as access token")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", errors.New("token missing subject")
	}
	return sub, nil
}
