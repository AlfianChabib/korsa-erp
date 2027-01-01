package auth

import "errors"

var ErrInvalidCredentials = errors.New("invalid email or password")

type AuthUser struct {
	ID    string `json:"id" doc:"User identifier" example:"01950000-0000-7000-8000-000000000001"`
	Email string `json:"email" format:"email" doc:"User email address" example:"admin@korsa.local"`
	Name  string `json:"name" doc:"User full name" example:"Korsa Admin"`
	Role  string `json:"role" enum:"OWNER_ADMIN,PURCHASING,WAREHOUSE,SALES,FINANCE" doc:"User RBAC role" example:"OWNER_ADMIN"`
}

type LoginInput struct {
	Body struct {
		Email    string `json:"email" format:"email" minLength:"3" maxLength:"254" doc:"User email address" example:"admin@korsa.local"`
		Password string `json:"password" minLength:"8" maxLength:"128" doc:"User password" example:"password123"`
	}
}

type LoginResult struct {
	AccessToken string   `json:"access_token" doc:"Opaque access token for authenticated requests"`
	TokenType   string   `json:"token_type" example:"Bearer" doc:"Token scheme"`
	ExpiresIn   int      `json:"expires_in" example:"900" doc:"Token lifetime in seconds"`
	User        AuthUser `json:"user" doc:"Authenticated user profile"`
}

type LoginOutput struct {
	Body LoginResult
}
