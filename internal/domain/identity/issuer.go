package identity

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Token type + issuer claims. Access tokens are the only kind the Auth
// middleware accepts; refresh tokens are exchanged at /identity-api/v1/refresh.
const (
	tokenIssuer = "kinderos"
	typeAccess  = "access"
	typeRefresh = "refresh"
)

// Tokens is the access/refresh pair issued on login and refresh.
type Tokens struct {
	Access  string
	Refresh string
}

// Issuer signs HMAC access + refresh tokens locally (ADR-009: identity is
// in-process). It is the signing counterpart of Verifier and shares the secret.
type Issuer struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewIssuer builds a token issuer from the shared secret and configured TTLs.
func NewIssuer(secret string, accessTTL, refreshTTL time.Duration) *Issuer {
	return &Issuer{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// Issue mints a fresh access/refresh pair for the given user id.
func (i *Issuer) Issue(userID string) (*Tokens, error) {
	access, err := i.sign(userID, typeAccess, i.accessTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := i.sign(userID, typeRefresh, i.refreshTTL)
	if err != nil {
		return nil, err
	}
	return &Tokens{Access: access, Refresh: refresh}, nil
}

// ParseRefresh validates a refresh token and returns its subject (user id).
// It rejects any token that is not a refresh token.
func (i *Issuer) ParseRefresh(token string) (string, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return i.secret, nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return "", errors.New("invalid token claims")
	}
	if typ, _ := claims["typ"].(string); typ != typeRefresh {
		return "", errors.New("not a refresh token")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", errors.New("token missing subject")
	}
	return sub, nil
}

func (i *Issuer) sign(userID, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"typ": typ,
		"iss": tokenIssuer,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
}
