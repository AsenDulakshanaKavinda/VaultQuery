package services

import (
	"context"
)

type UserService interface {
    GetByID(ctx context.Context, userID string) (*domain.User, error)
    UpdateProfile(ctx context.Context, userID string, input UpdateProfileInput) error
    DeleteAccount(ctx context.Context, userID string) error

    ListUsers(ctx context.Context, limit, offset int) ([]domain.User, error)
    UpdateUser(ctx context.Context, userID string, input UpdateUserInput) error
    UpdateUserStatus(ctx context.Context, userID, status string) error
    DeleteUser(ctx context.Context, userID string) error
}