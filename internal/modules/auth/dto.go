package auth

import "time"

// LoginRequest adalah payload POST /auth/login.
type LoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=60"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

// RefreshRequest adalah payload POST /auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest bersifat opsional: sesi diambil dari access token.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// ChangePasswordRequest adalah payload POST /auth/change-password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=128"`
}

// RoleInfo ringkasan role.
type RoleInfo struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// ProfileResponse adalah profil user + permission efektif.
type ProfileResponse struct {
	ID                 int64    `json:"id"`
	Username           string   `json:"username"`
	FullName           string   `json:"full_name"`
	Email              *string  `json:"email"`
	EmployeeID         *int64   `json:"employee_id"`
	Role               RoleInfo `json:"role"`
	Permissions        []string `json:"permissions"`
	MustChangePassword bool     `json:"must_change_password"`
}

// AuthResponse adalah hasil login / refresh.
type AuthResponse struct {
	AccessToken      string          `json:"access_token"`
	RefreshToken     string          `json:"refresh_token"`
	TokenType        string          `json:"token_type"`
	AccessExpiresAt  time.Time       `json:"access_expires_at"`
	RefreshExpiresAt time.Time       `json:"refresh_expires_at"`
	User             ProfileResponse `json:"user"`
}

// MenuNode adalah satu node menu sidebar.
type MenuNode struct {
	ID       int64      `json:"id"`
	Code     string     `json:"code"`
	Title    string     `json:"title"`
	Icon     *string    `json:"icon"`
	Path     *string    `json:"path"`
	Children []MenuNode `json:"children,omitempty"`
}
