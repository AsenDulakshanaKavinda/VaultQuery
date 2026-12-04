package services

import (
	"context"
)

type EmailVerificationService interface {
    SendVerificationEmail(ctx context.Context, userID string) error
    VerifyEmail(ctx context.Context, token string) error
    ResendVerificationEmail(ctx context.Context, email string) error
}