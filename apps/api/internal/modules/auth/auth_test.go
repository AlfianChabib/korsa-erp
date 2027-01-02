package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"korsa-erp/apps/api/internal/modules/auth"
	"korsa-erp/apps/api/internal/platform/config"
	"korsa-erp/apps/api/internal/server"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthServiceLogin(t *testing.T) {
	svc := auth.NewAuthService()

	t.Run("valid credentials normalize email and return unique tokens", func(t *testing.T) {
		first, err := svc.Login(context.Background(), "  ADMIN@KORSA.LOCAL  ", "password123")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if first.AccessToken == "" || first.TokenType != "Bearer" || first.ExpiresIn != 900 {
			t.Fatalf("unexpected login result: %+v", first)
		}
		if first.User.Email != "admin@korsa.local" || first.User.Role != "OWNER_ADMIN" {
			t.Fatalf("unexpected user profile: %+v", first.User)
		}

		second, err := svc.Login(context.Background(), "admin@korsa.local", "password123")
		if err != nil {
			t.Fatalf("expected no error on second login, got %v", err)
		}
		if second.AccessToken == first.AccessToken {
			t.Fatal("expected distinct tokens across logins")
		}
	})

	cases := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: "admin@korsa.local", password: "wrongpassword"},
		{name: "unknown email", email: "unknown@korsa.local", password: "password123"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Login(context.Background(), tc.email, tc.password)
			if !errors.Is(err, auth.ErrInvalidCredentials) {
				t.Fatalf("expected ErrInvalidCredentials, got %v", err)
			}
		})
	}
}

func TestLoginEndpoint(t *testing.T) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name:    "korsa-api",
			Env:     "test",
			Port:    "8080",
			BaseUrl: "http://localhost:8080",
		},
	}
	router, _ := server.NewRouter(cfg, nil)

	cases := []struct {
		name            string
		body            string
		wantStatus      int
		wantContentType string
		checkBody       func(t *testing.T, body []byte)
	}{
		{
			name:            "success",
			body:            `{"email":"admin@korsa.local","password":"password123"}`,
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			checkBody: func(t *testing.T, body []byte) {
				var resp auth.LoginResult
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("unmarshal response: %v", err)
				}
				if resp.AccessToken == "" || resp.TokenType != "Bearer" || resp.ExpiresIn != 900 {
					t.Fatalf("unexpected response body: %+v", resp)
				}
				if resp.User.Email != "admin@korsa.local" || resp.User.Role != "OWNER_ADMIN" {
					t.Fatalf("unexpected user body: %+v", resp.User)
				}
			},
		},
		{
			name:            "wrong credentials return 401 problem+json",
			body:            `{"email":"admin@korsa.local","password":"wrongpassword"}`,
			wantStatus:      http.StatusUnauthorized,
			wantContentType: "application/problem+json",
		},
		{
			name:            "invalid payload returns 422 problem+json",
			body:            `{"email":"not-an-email","password":"short"}`,
			wantStatus:      http.StatusUnprocessableEntity,
			wantContentType: "application/problem+json",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			ct := rec.Header().Get("Content-Type")
			if !strings.HasPrefix(ct, tc.wantContentType) {
				t.Fatalf("Content-Type = %q, want prefix %q", ct, tc.wantContentType)
			}
			if tc.checkBody != nil {
				tc.checkBody(t, rec.Body.Bytes())
			}
		})
	}
}
