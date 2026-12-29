package service

import (
	"context"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"testing"
	"time"
)

type expired struct{ AccountStore }

func (expired) Session(context.Context, string) (repository.Session, error) {
	return repository.Session{Expires: time.Now().Unix() - 1}, nil
}
func TestExpiredSession(t *testing.T) {
	if _, err := (Accounts{Store: expired{}}).Authenticate(t.Context(), string(make([]byte, 52))); err != ErrCredentials {
		t.Fatal(err)
	}
}
func TestRejectInvalidImage(t *testing.T) {
	if _, err := (Images{}).Upload(t.Context(), "user", "image/jpeg", []byte("no image")); err != portfolio.ErrMedia {
		t.Fatal(err)
	}
}
