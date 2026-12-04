package services

import (
	"context"
)

type PasswordResetService interface {
    RequestPasswordReset(ctx context.Context, email string) error
    ResetPassword(ctx context.Context, token, newPassword string) error
}