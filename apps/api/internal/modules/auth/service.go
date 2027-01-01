package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

const defaultTokenTTLSeconds = 900

type demoAccount struct {
	user     AuthUser
	password string
}

type AuthService struct {
	accounts map[string]demoAccount
}

func NewAuthService() *AuthService {
	// TODO: replace with database-backed repository & Argon2id/bcrypt password verification.
	return &AuthService{
		accounts: map[string]demoAccount{
			"admin@korsa.local": {
				user: AuthUser{
					ID:    "01950000-0000-7000-8000-000000000001",
					Email: "admin@korsa.local",
					Name:  "Korsa Admin",
					Role:  "OWNER_ADMIN",
				},
				password: "password123",
			},
		},
	}
}

func (s *AuthService) Login(_ context.Context, email, password string) (*LoginResult, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	acc, ok := s.accounts[normalizedEmail]
	if !ok {
		return nil, ErrInvalidCredentials
	}
	if subtle.ConstantTimeCompare([]byte(password), []byte(acc.password)) != 1 {
		return nil, ErrInvalidCredentials
	}

	token, err := generateOpaqueToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &LoginResult{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   defaultTokenTTLSeconds,
		User:        acc.user,
	}, nil
}

func generateOpaqueToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
