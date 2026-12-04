package services

import (
	"context"
)

type PasswordService interface {
    HashPassword(password string) (string, error)
    VerifyPassword(password, passwordHash string) error
    ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}