package handler

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"github.com/jaedentyy/cloudfolio/backend/internal/repository"
	"github.com/jaedentyy/cloudfolio/backend/internal/service"
	"net/http"
	"time"
)

// Accounts handles cookie issuance and authenticated routes.
type Accounts struct {
	Service      service.Accounts
	Secure, Fake bool
}

const cookieName = "cloudfolio_session"
const weakPasswordHelp = "Use at least 8 characters. Avoid your email, common passwords and repeated patterns. Maximum 256 bytes."

func (h Accounts) cookie(c *gin.Context, token string, age int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: cookieName, Value: token, MaxAge: age, Path: "/", HttpOnly: true, Secure: h.Secure, SameSite: http.SameSiteLaxMode})
}

func (h Accounts) preAuthCookie() string {
	if h.Secure {
		return "__Host-cloudfolio_preauth"
	}
	return "cloudfolio_preauth"
}

// PreAuth issues a short-lived token before a user has a DynamoDB session.
func (h Accounts) PreAuth(c *gin.Context) {
	token := rand.Text()
	http.SetCookie(c.Writer, &http.Cookie{Name: h.preAuthCookie(), Value: token, Path: "/", Secure: h.Secure, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 600})
	c.JSON(200, gin.H{"csrfToken": token})
}

// Credentials accepts registration and login requests.
func (h Accounts) Credentials(c *gin.Context) {
	nonce, _ := c.Cookie(h.preAuthCookie())
	if nonce == "" || subtle.ConstantTimeCompare([]byte(nonce), []byte(c.GetHeader("X-CSRF-Token"))) != 1 {
		c.JSON(403, gin.H{"code": "csrf_failed", "error": "Please retry sign-in."})
		return
	}
	var input struct{ Email, Password string }
	if err := decode(c, &input); err != nil {
		portfolioError(c, portfolio.Version{}, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	register := c.FullPath() == "/api/v1/register"
	user, token, err := h.Service.Credentials(ctx, input.Email, input.Password, register)
	switch err {
	case portfolio.ErrInvalid:
		c.JSON(400, gin.H{"code": "invalid_input", "error": "Enter a valid email and password."})
	case service.ErrWeakPassword:
		c.JSON(400, gin.H{"code": "weak_password", "error": weakPasswordHelp})
	case repository.ErrEmail:
		c.JSON(409, gin.H{"code": "email_taken", "error": "Email already registered."})
	case service.ErrCredentials:
		c.JSON(401, gin.H{"code": "invalid_credentials", "error": "Check your email and password."})
	case nil:
		if register {
			c.JSON(201, user)
			return
		}
		h.cookie(c, token, int(service.SessionLifetime/time.Second))
		http.SetCookie(c.Writer, &http.Cookie{Name: h.preAuthCookie(), Path: "/", Secure: h.Secure, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
		c.JSON(200, user)
	default:
		portfolioError(c, portfolio.Version{}, err)
	}
}

// Password changes the signed-in owner's password and replaces this browser's cookie.
func (h Accounts) Password(c *gin.Context) {
	var input struct {
		Current string `json:"currentPassword"`
		Next    string `json:"newPassword"`
	}
	if err := decode(c, &input); err != nil {
		portfolioError(c, portfolio.Version{}, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	user, token, err := h.Service.ChangePassword(ctx, c.GetString("userId"), input.Current, input.Next)
	switch err {
	case nil:
		h.cookie(c, token, int(service.SessionLifetime/time.Second))
		c.JSON(200, user)
	// Not 401, which tells React that the session itself has ended.
	case service.ErrWrongPassword:
		c.JSON(400, gin.H{"code": err.Error(), "error": "Your current password is incorrect."})
	case service.ErrSamePassword:
		c.JSON(400, gin.H{"code": err.Error(), "error": "Choose a password that is different from your current one."})
	case service.ErrWeakPassword:
		c.JSON(400, gin.H{"code": err.Error(), "error": weakPasswordHelp})
	case portfolio.ErrConflict:
		c.JSON(409, gin.H{"code": "account_changed", "error": "Your account was changed on another device. Sign in again."})
	default:
		portfolioError(c, portfolio.Version{}, err)
	}
}

// Require checks the session and CSRF before providing a trusted owner ID.
func (h Accounts) Require(c *gin.Context) {
	user := service.Identity{ID: "test-user", Email: "local@example.test", CSRF: "local-test"}
	if !h.Fake {
		token, _ := c.Cookie(cookieName)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		var err error
		user, err = h.Service.Authenticate(ctx, token)
		cancel()
		if err != nil {
			c.Abort()
			if errors.Is(err, service.ErrCredentials) || errors.Is(err, portfolio.ErrMissing) {
				c.JSON(401, gin.H{"code": "unauthenticated", "error": "Sign in first."})
			} else {
				portfolioError(c, portfolio.Version{}, err)
			}
			return
		}
	}
	if c.Request.Method != "GET" && (user.CSRF == "" || c.GetHeader("X-CSRF-Token") != user.CSRF) {
		c.AbortWithStatusJSON(403, gin.H{"code": "csrf_failed", "error": "Please sign in again."})
		return
	}
	c.Set("userId", user.ID)
	c.Set("identity", user)
}

// Session handles current identity and logout requests.
func (h Accounts) Session(c *gin.Context) {
	if c.Request.Method == "GET" {
		c.JSON(200, c.MustGet("identity"))
		return
	}
	if !h.Fake {
		token, _ := c.Cookie(cookieName)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		if err := h.Service.Logout(ctx, c.GetString("userId"), token, c.FullPath() == "/api/v1/logout-all"); err != nil {
			portfolioError(c, portfolio.Version{}, err)
			return
		}
	}
	h.cookie(c, "", -1)
	c.Status(204)
}
