package repositories

import (
	"auth_service/internal/domain"
	"database/sql"

	"context"
)


type PasswordRestRepository struct {
	db *sql.DB
}

func NewPasswordRestRepository(db *sql.DB) *PasswordRestRepository {
	return &PasswordRestRepository{db: db}
}

func (r *PasswordRestRepository) Create(ctx context.Context, u *domain.User) error {
	return nil
}

func (r *PasswordRestRepository) FindByTokenHash(ctx context.Context, hash string) error {
	return nil
}

func (r *PasswordRestRepository) MarkAsUsed(ctx context.Context, id string) error {
	return  nil
}

func (r *PasswordRestRepository) DeleteByUserID(ctx context.Context, id string) error {
	return  nil
}

func (r *PasswordRestRepository) DeleteExpired(ctx context.Context) error {
	return  nil
}
