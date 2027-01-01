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

type passwordStore struct {
	AccountStore
	account repository.Account
	session repository.Session
	saves   int
}

func (s *passwordStore) Account(context.Context, string) (repository.Account, error) {
	return s.account, nil
}
func (s *passwordStore) ChangePassword(_ context.Context, a repository.Account, _ string, session repository.Session) error {
	s.account, s.session, s.saves = a, session, s.saves+1
	return nil
}

func TestChangePassword(t *testing.T) {
	a := repository.Account{UserID: "ada", Email: "ada@example.org", Salt: []byte("local test only"), Version: 3}
	var err error
	if a.Hash, err = passwordHash(t.Context(), "maple-42", a.Salt); err != nil {
		t.Fatal(err)
	}
	store := &passwordStore{account: a}
	accounts := Accounts{Store: store}
	for _, tc := range []struct {
		current, next string
		want          error
	}{
		{"", "river-stone-77", ErrWrongPassword},
		{"wrong-password", "river-stone-77", ErrWrongPassword},
		// A wrong current password must not reveal anything about the new one.
		{"wrong-password", "short", ErrWrongPassword},
		{"maple-42", "maple-42", ErrSamePassword},
		{"maple-42", "short", ErrWeakPassword},
		{"maple-42", "ADA@example.org", ErrWeakPassword},
	} {
		if _, token, err := accounts.ChangePassword(t.Context(), "ada", tc.current, tc.next); err != tc.want || token != "" {
			t.Errorf("got %v, want %v", err, tc.want)
		}
	}
	if store.saves != 0 {
		t.Fatal("a rejected change was saved")
	}
	user, token, err := accounts.ChangePassword(t.Context(), "ada", "maple-42", "river-stone-77")
	if err != nil {
		t.Fatal(err)
	}
	if store.saves != 1 || store.account.Version != 4 || store.session.Version != 4 || user.CSRF != store.session.CSRF {
		t.Fatal("expected one save that raises the session version")
	}
	if !validSession(token, store.session, time.Now()) || string(store.account.Salt) == string(a.Salt) {
		t.Fatal("expected a valid new session and a fresh salt")
	}
	hash, err := passwordHash(t.Context(), "river-stone-77", store.account.Salt)
	if err != nil || string(hash) != string(store.account.Hash) {
		t.Fatal("stored hash does not match the new password")
	}
}

func TestRejectInvalidImage(t *testing.T) {
	if _, err := (Images{}).Upload(t.Context(), "user", "image/jpeg", []byte("no image")); err != portfolio.ErrMedia {
		t.Fatal(err)
	}
}
