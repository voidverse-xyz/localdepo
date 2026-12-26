package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const testSecret = "a-test-signing-secret-with-more-than-32-bytes"

func TestAdminModesAndCookies(t *testing.T) {
	for _, c := range []struct{ password, secret, want string }{
		{"", "", Passwordless}, {"", "unused", Passwordless},
		{"demo-password", testSecret, Protected}, {" ", testSecret, Invalid},
		{"changeme", testSecret, Invalid}, {"demo-password", "", Invalid},
		{"demo-password", "short", Invalid}, {"demo-password", "please-change-me-to-a-long-random-string", Invalid},
	} {
		auth := New(c.password, c.secret, false)
		r := httptest.NewRequest(http.MethodGet, "/api/auth", nil)
		if access := auth.Access(r); access.Mode != c.want || access.Authed != (c.want == Passwordless) {
			t.Fatalf("expected %s, got %#v", c.want, access)
		}

		status, cookie := auth.Login(c.password)
		if c.want == Invalid {
			if status != http.StatusUnauthorized || cookie != "" {
				t.Fatal("Invalid config accepted login")
			}
		} else if c.want == Protected {
			if status != http.StatusOK || cookie == "" {
				t.Fatal("valid password failed")
			}
			r.AddCookie(&http.Cookie{Name: sessionName, Value: cookie})
			if !auth.Access(r).Authed || New(c.password, testSecret+"changed", false).Access(r).Authed {
				t.Fatal("session does not respect the signing key")
			}
		} else if status != http.StatusOK || cookie != "" {
			t.Fatal("Passwordless editing must not require a cookie")
		}
	}
}

func TestLoginThrottleIsShared(t *testing.T) {
	auth := New("test-password", testSecret, false)
	for range loginLimit {
		if status, _ := auth.Login("wrong"); status != http.StatusUnauthorized {
			t.Fatalf("unexpected status %d", status)
		}
	}
	if status, _ := auth.Login("test-password"); status != http.StatusTooManyRequests {
		t.Fatalf("expected the login attempt limit, got %d", status)
	}
}
