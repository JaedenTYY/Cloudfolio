package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"golang.org/x/crypto/argon2"
	"net/mail"
	"strings"
	"time"
)

// AccountStore is the shared identity and session boundary.
type AccountStore interface {
	Register(context.Context, repository.Account) error
	AccountByEmail(context.Context, string) (repository.Account, error)
	Account(context.Context, string) (repository.Account, error)
	ChangePassword(context.Context, repository.Account, string, repository.Session) error
	PutSession(context.Context, string, repository.Session) error
	Session(context.Context, string) (repository.Session, error)
	Revoke(context.Context, string, string, bool) error
}

// Accounts authenticates requests on any instance.
type Accounts struct{ Store AccountStore }

// Identity is the only account data returned to the browser.
type Identity struct {
	ID        string `json:"userId"`
	Email     string `json:"email"`
	CSRF      string `json:"csrfToken,omitempty"`
	Expires   int64  `json:"expiresAt,omitempty"`
	ExpiresIn int64  `json:"expiresIn,omitempty"`
}

func sessionIdentity(a repository.Account, session repository.Session) Identity {
	return Identity{
		ID: a.UserID, Email: a.Email, CSRF: session.CSRF,
		Expires: session.Expires, ExpiresIn: session.Expires - time.Now().Unix(),
	}
}

// ErrCredentials avoids revealing which credential was incorrect.
var ErrCredentials = errors.New("invalid_credentials")

// Both errors are safe to show because the caller is already signed in.
var (
	ErrWrongPassword = errors.New("wrong_password")
	ErrSamePassword  = errors.New("same_password")
)

// Bound Argon2 memory on a one GiB instance.
var hashSlots = make(chan struct{}, 4)

func passwordHash(ctx context.Context, password string, salt []byte) ([]byte, error) {
	select {
	case hashSlots <- struct{}{}:
		defer func() { <-hashSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32), nil
}
func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Credentials registers a profile or signs in with a new signed session.
func (s Accounts) Credentials(ctx context.Context, email, password string, register bool) (Identity, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return Identity{}, "", portfolio.ErrInvalid
	}
	if register {
		if weakPassword(password, email) {
			return Identity{}, "", ErrWeakPassword
		}
		a := repository.Account{UserID: rand.Text(), Email: email, Salt: []byte(rand.Text())}
		a.Hash, err = passwordHash(ctx, password, a.Salt)
		if err != nil {
			return Identity{}, "", err
		}
		return Identity{ID: a.UserID, Email: email}, "", s.Store.Register(ctx, a)
	}
	if len(password) < 8 || len(password) > 256 {
		return Identity{}, "", ErrCredentials
	}
	a, err := s.Store.AccountByEmail(ctx, email)
	if err != nil && !errors.Is(err, portfolio.ErrMissing) {
		return Identity{}, "", err
	}
	hash, err := passwordHash(ctx, password, a.Salt)
	if err != nil {
		return Identity{}, "", err
	}
	if subtle.ConstantTimeCompare(hash, a.Hash) != 1 {
		return Identity{}, "", ErrCredentials
	}
	session, token, err := issueSession(a, time.Now())
	if err != nil {
		return Identity{}, "", err
	}
	if err := s.Store.PutSession(ctx, digest(token), session); err != nil {
		return Identity{}, "", err
	}
	return sessionIdentity(a, session), token, nil
}

// ChangePassword requires the current password so that an unlocked browser is
// not enough to take over an account. It signs out every other session.
func (s Accounts) ChangePassword(ctx context.Context, id, current, next string) (Identity, string, error) {
	if len(current) < 8 || len(current) > 256 {
		return Identity{}, "", ErrWrongPassword
	}
	a, err := s.Store.Account(ctx, id)
	if err != nil {
		return Identity{}, "", err
	}
	hash, err := passwordHash(ctx, current, a.Salt)
	if err != nil {
		return Identity{}, "", err
	}
	if subtle.ConstantTimeCompare(hash, a.Hash) != 1 {
		return Identity{}, "", ErrWrongPassword
	}
	if next == current {
		return Identity{}, "", ErrSamePassword
	}
	if weakPassword(next, a.Email) {
		return Identity{}, "", ErrWeakPassword
	}
	a.Salt = []byte(rand.Text())
	if a.Hash, err = passwordHash(ctx, next, a.Salt); err != nil {
		return Identity{}, "", err
	}
	a.Version++
	session, token, err := issueSession(a, time.Now())
	if err != nil {
		return Identity{}, "", err
	}
	if err := s.Store.ChangePassword(ctx, a, digest(token), session); err != nil {
		return Identity{}, "", err
	}
	return sessionIdentity(a, session), token, nil
}

// Authenticate checks expiry and revocation even while expired rows await TTL.
func (s Accounts) Authenticate(ctx context.Context, token string) (Identity, error) {
	if len(token) > 1024 || strings.Count(token, ".") != 2 {
		return Identity{}, ErrCredentials
	}
	session, err := s.Store.Session(ctx, digest(token))
	if err != nil {
		return Identity{}, err
	}
	if !validSession(token, session, time.Now()) {
		return Identity{}, ErrCredentials
	}
	a, err := s.Store.Account(ctx, session.UserID)
	if err != nil {
		return Identity{}, err
	}
	identity := sessionIdentity(a, session)
	if a.Version != session.Version || identity.ExpiresIn <= 0 {
		return Identity{}, ErrCredentials
	}
	return identity, nil
}

// Logout invalidates the cookie server-side before the browser discards it.
func (s Accounts) Logout(ctx context.Context, id, token string, all bool) error {
	return s.Store.Revoke(ctx, id, digest(token), all)
}
