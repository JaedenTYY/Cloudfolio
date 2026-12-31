package service

import (
	"context"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"strings"
	"testing"
	"time"
)

func TestSignedSession(t *testing.T) {
	now := time.Unix(1800000000, 0)
	session, token, err := issueSession(repository.Account{UserID: "ada"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if session.Expires != now.Unix()+3600 || !validSession(token, session, now.Add(time.Hour-time.Second)) {
		t.Fatal("expected a session valid for one hour")
	}
	if validSession(token, session, now.Add(time.Hour)) || validSession(token+"x", session, now) {
		t.Fatal("expired or modified JWT accepted")
	}
	if !validSession(token, session, now.Add(-5*time.Second)) || validSession(token, session, now.Add(-6*time.Second)) {
		t.Fatal("issuance skew must be bounded to five seconds")
	}
	changed := session
	changed.UserID = "someone-else"
	if validSession(token, changed, now) {
		t.Fatal("accepted another owner's session")
	}
	changed = session
	changed.Expires++
	if validSession(token, changed, now) {
		t.Fatal("stored deadline overrode signed deadline")
	}
	changed = session
	changed.VerifyKey = make([]byte, len(session.VerifyKey))
	if validSession(token, changed, now) {
		t.Fatal("accepted a different signing key")
	}
	if _, err := (Accounts{}).Authenticate(t.Context(), strings.Repeat("a", 52)); err != ErrCredentials {
		t.Fatal("expected old cookies to require sign-in")
	}
}

type expired struct {
	AccountStore
	row repository.Session
}

func (s expired) Session(context.Context, string) (repository.Session, error) {
	return s.row, nil
}

func TestExpiredSession(t *testing.T) {
	row, token, err := issueSession(repository.Account{UserID: "ada"}, time.Now().Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	accounts := Accounts{Store: expired{row: row}}
	if _, err := accounts.Authenticate(t.Context(), token); err != ErrCredentials {
		t.Fatal("accepted an expired session awaiting TTL cleanup")
	}
}

func TestPasswordPolicy(t *testing.T) {
	const email = "ada@example.org"
	for _, password := range []string{"short", "   sevench  ", "password1", "Password12345678!", "aaaaaaaabbbbbbbb", "lemonlemonlemon", strings.ToUpper(email), strings.Repeat("🐿", 65), "一二三四五六七"} {
		if _, _, err := (Accounts{}).Credentials(t.Context(), email, password, true); err != ErrWeakPassword {
			t.Errorf("expected weak password error, got %v", err)
		}
	}
	for _, password := range []string{"maple river orchard", "maple-42", "一二三四五六七八", strings.Repeat("x", 249) + "orchard"} {
		if weakPassword(password, email) {
			t.Error("valid passphrase rejected")
		}
	}
}

type legacyAccount struct {
	AccountStore
	account repository.Account
}

func (s legacyAccount) AccountByEmail(context.Context, string) (repository.Account, error) {
	return s.account, nil
}
func (legacyAccount) PutSession(context.Context, string, repository.Session) error { return nil }

func TestLegacyPasswordLogin(t *testing.T) {
	a := repository.Account{UserID: "ada", Email: "ada@example.org", Salt: []byte("local test only")}
	hash, err := passwordHash(t.Context(), "oldpass1", a.Salt)
	if err != nil {
		t.Fatal(err)
	}
	a.Hash = hash
	accounts := Accounts{Store: legacyAccount{account: a}}
	if _, _, err := accounts.Credentials(t.Context(), a.Email, "oldpass1", false); err != nil {
		t.Fatal(err)
	}
}

func TestRejectInvalidImage(t *testing.T) {
	if _, err := (Images{}).Upload(t.Context(), "user", "image/jpeg", []byte("no image")); err != portfolio.ErrMedia {
		t.Fatal(err)
	}
}
