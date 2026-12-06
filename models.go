package main

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// User представляет пользователя в системе
type User struct {
	ID           int       `json:"id" example:"1"`
	Email        string    `json:"email" example:"user@example.com"`
	Username     string    `json:"username" example:"testuser"`
	PasswordHash string    `json:"-"` // "-" исключает поле из JSON и из Swagger-схемы
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest структура для запроса регистрации
type RegisterRequest struct {
	Email    string `json:"email" example:"user@example.com" binding:"required"`
	Username string `json:"username" example:"testuser" binding:"required"`
	Password string `json:"password" example:"SecurePass123" binding:"required"`
}

// LoginRequest структура для запроса входа
type LoginRequest struct {
	Email    string `json:"email" example:"user@example.com" binding:"required"`
	Password string `json:"password" example:"SecurePass123" binding:"required"`
}

// AuthResponse структура ответа с токеном
type AuthResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiZXhwIjoxNzk2NTk0Mzc4fQ.4AdcjW3m1vG..."`
	User  User   `json:"user"`
}

// Claims структура для JWT токена
type Claims struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type ErrorResponse struct {
	Error string `json:"error" example:"Invalid email or password"`
}

type HealthResponse struct {
	Status  string `json:"status" example:"ok"`
	Message string `json:"message" example:"Service is running"`
}
