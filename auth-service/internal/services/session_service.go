package services

import (
	"context"
)

type SessionService interface {
    CreateSession(ctx context.Context, session *domain.RefreshToken) error
    RotateRefreshToken(ctx context.Context, oldTokenHash, newTokenHash []byte) error
    RevokeSession(ctx context.Context, tokenHash []byte) error
    RevokeAllSessions(ctx context.Context, userID string) error
    GetUserSessions(ctx context.Context, userID string) ([]domain.RefreshToken, error)
    CleanupExpiredSessions(ctx context.Context) error
}