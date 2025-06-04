package models

type RegisterRequest struct {
	Email          string `json:"email" example:"user1@example.com"`
	Password       string `json:"password" example:"password1"`
	RetypePassword string `json:"retype_password" example:"password1"`
}

type RegisterResponse struct {
	Success      bool         `json:"success" example:"true"`
	ErrorCode    int          `json:"error_code,omitempty" example:"0"`
	DataRegister DataRegister `json:"data"`
}

type DataRegister struct {
	Message string `json:"message" example:"verification link sent to email"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"user1@example.com"`
	Password string `json:"password" example:"password1"`
}

type AuthResponse struct {
	Success   bool      `json:"success" example:"true"`
	ErrorCode int       `json:"error_code,omitempty" example:"0"`
	Data      LoginData `json:"data"`
}

type LoginData struct {
	AccessToken  string `json:"access_token" example:"string"`
	RefreshToken string `json:"refresh_token" example:"string"`
	Message      string `json:"message" example:""`
}

type VerifyRequest struct {
	Email string `json:"email" example:"user1@example.com"`
	Hash  string `json:"hash" example:""`
}

type AuthorizeOut struct {
	UserID       int    `json:"user_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ErrorCode    int    `json:"error_code"`
}

type AuthorizeEmailIn struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	RetypePassword string `json:"retype_password"`
}

type AuthorizeRefreshIn struct {
	UserID int `json:"user_id"`
}

type RegisterIn struct {
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	Password       string `json:"password"`
	IdempotencyKey string `json:"idempotency_key"`
}

type RegisterOut struct {
	Status    int `json:"status"`
	ErrorCode int `json:"error_code"`
}

type VerifyEmailIn struct {
	Hash  string `json:"hash"`
	Email string `json:"email"`
}

type VerifyEmailOut struct {
	Success   bool `json:"success"`
	ErrorCode int  `json:"error_code"`
}

type ExtractUserIn struct {
	TokenString string `json:"token_string"`
	TokenType   int    `json:"token_type"`
}

type ExtractUserOut struct {
	UserFrom  UserFromClaims `json:"user_from"`
	ErrorCode int            `json:"error_code"`
}
