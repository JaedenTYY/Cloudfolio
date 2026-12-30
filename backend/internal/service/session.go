package service

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
)

// SessionLifetime is absolute. Activity never extends the signed deadline.
const SessionLifetime = time.Hour

// Sign once per session. Only the verification key and token digest need
// to survive this request, so every instance can verify and revoke the cookie.
func issueSession(a repository.Account, now time.Time) (repository.Session, string, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return repository.Session{}, "", fmt.Errorf("generate session key: %w", err)
	}
	claims := jwt.RegisteredClaims{
		Issuer: "cloudfolio", Audience: jwt.ClaimStrings{"cloudfolio-api"},
		Subject: a.UserID, ID: rand.Text(),
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(SessionLifetime)),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(private)
	if err != nil {
		return repository.Session{}, "", fmt.Errorf("sign session: %w", err)
	}
	return repository.Session{
		UserID: a.UserID, Version: a.Version, CSRF: rand.Text(),
		Expires: claims.ExpiresAt.Unix(), VerifyKey: public,
	}, token, nil
}

func validSession(raw string, session repository.Session, now time.Time) bool {
	// Keep expiry strict even with a little clock skew allowed for issued-at.
	if session.Expires <= now.Unix() || len(session.VerifyKey) != ed25519.PublicKeySize || session.UserID == "" {
		return false
	}
	var claims jwt.RegisteredClaims
	token, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) {
		return ed25519.PublicKey(session.VerifyKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer("cloudfolio"), jwt.WithAudience("cloudfolio-api"), jwt.WithSubject(session.UserID),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithLeeway(5*time.Second),
		jwt.WithTimeFunc(func() time.Time { return now }))
	return err == nil && token.Valid && claims.ExpiresAt.Unix() == session.Expires &&
		claims.IssuedAt != nil && claims.ExpiresAt.Sub(claims.IssuedAt.Time) == SessionLifetime
}
