package services

import (
	"context"
)

type AuthService interface {
    Register(ctx context.Context, input RegisterInput) error
    Login(ctx context.Context, input LoginInput) (*TokenPair, error)
    RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
    Logout(ctx context.Context, userID, refreshToken string) error
    LogoutAll(ctx context.Context, userID string) error
}