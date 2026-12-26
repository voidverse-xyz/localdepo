package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	Passwordless = "passwordless"
	Protected    = "password"
	Invalid      = "invalid"
	sessionName  = "localdepo_session"
	sessionTTL   = 7 * 24 * time.Hour
	loginWindow  = 15 * time.Minute
	loginLimit   = 10
)

type Access struct {
	Mode   string `json:"mode"`
	Authed bool   `json:"authed"`
}

type Auth struct {
	mode     string
	password [sha256.Size]byte
	secret   []byte
	secure   bool

	mu       sync.Mutex
	failures int
	reset    time.Time
}

func New(password, secret string, secure bool) *Auth {
	auth := &Auth{mode: Invalid, secure: secure}
	if password == "" {
		auth.mode = Passwordless
		return auth
	}
	cleanPassword := strings.TrimSpace(password)
	cleanSecret := strings.TrimSpace(secret)
	if cleanPassword == "" || strings.EqualFold(cleanPassword, "changeme") || len(cleanSecret) < 32 {
		return auth
	}
	switch cleanSecret {
	case "please-change-this-to-a-long-random-string", "please-change-me-to-a-long-random-string":
		return auth
	}
	auth.mode = Protected
	auth.password = sha256.Sum256([]byte(password))
	auth.secret = []byte(secret)
	return auth
}

func (auth *Auth) Mode() string { return auth.mode }

func (auth *Auth) Access(request *http.Request) Access {
	access := Access{Mode: auth.mode, Authed: auth.mode == Passwordless}
	if auth.mode == Protected {
		cookie, err := request.Cookie(sessionName)
		access.Authed = err == nil && auth.verify(cookie.Value)
	}
	return access
}

func (auth *Auth) Login(input string) (int, string) {
	switch auth.mode {
	case Passwordless:
		return http.StatusOK, ""
	case Invalid:
		return http.StatusUnauthorized, ""
	}
	auth.mu.Lock()
	defer auth.mu.Unlock()

	now := time.Now()
	if !now.Before(auth.reset) {
		auth.failures = 0
		auth.reset = now.Add(loginWindow)
	}
	if auth.failures >= loginLimit {
		return http.StatusTooManyRequests, ""
	}
	if digest := sha256.Sum256([]byte(input)); subtle.ConstantTimeCompare(auth.password[:], digest[:]) != 1 {
		auth.failures++
		return http.StatusUnauthorized, ""
	}
	auth.failures = 0
	auth.reset = time.Time{}

	// Preserve the cookie wire format used by 0.1.1.
	payload := "admin." + strconv.FormatInt(now.Add(sessionTTL).Unix(), 10)
	return http.StatusOK, payload + "." + auth.signature(payload)
}

func (auth *Auth) SetCookie(w http.ResponseWriter, r *http.Request, token string) {
	maxAge := int(sessionTTL.Seconds())
	if token == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: auth.secure || r.TLS != nil,
	})
}

func (auth *Auth) verify(token string) bool {
	role, remainder, ok := strings.Cut(token, ".")
	expiry, signature, hasSignature := strings.Cut(remainder, ".")
	if !ok || !hasSignature || role != "admin" || len(signature) != 43 {
		return false
	}
	exp, err := strconv.ParseInt(expiry, 10, 64)
	return err == nil && exp >= time.Now().Unix() &&
		hmac.Equal([]byte(signature), []byte(auth.signature("admin."+expiry)))
}

func (auth *Auth) signature(payload string) string {
	mac := hmac.New(sha256.New, auth.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
