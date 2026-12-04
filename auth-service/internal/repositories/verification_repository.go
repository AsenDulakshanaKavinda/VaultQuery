package repositories

import (
	"auth_service/internal/domain"
	"context"
	"database/sql"
)

type VerificationRepository struct {
	db *sql.DB
}

func NewVerificationRepository(db *sql.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

func (r *VerificationRepository) Create(ctx context.Context, v *domain.Verification) error {
	return nil
}

func (r *VerificationRepository) FindByTokenHash(ctx context.Context, hash string) error {
	return nil
}

func (r *VerificationRepository) MarkedAsUsed(ctx context.Context, id string) error {
	return nil
}

func (r *VerificationRepository) DeleteByUserID(ctx context.Context, id string) error {
	return nil
}

func (r *VerificationRepository) DeleteExpired(ctx context.Context) error {
	return nil
}