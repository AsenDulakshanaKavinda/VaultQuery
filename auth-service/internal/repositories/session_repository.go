package repositories

import (
	"auth_service/internal/models"
	"database/sql"

	"context"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}


func (r *SessionRepository) Create(ctx context.Context, s *models.RefreshToken) error {
	return nil
}

func (r *SessionRepository) FindByID(ctx context.Context, id string) (*models.RefreshToken, error) {
	return nil, nil
}

func (r *SessionRepository) FindByRefreshTokenHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	return nil, nil
}

func (r *SessionRepository) FindAllByUserID(ctx context.Context, id string) ([]*models.RefreshToken, error) {
	return nil, nil
}

func (r *SessionRepository) UpdateRefreshToken(ctx context.Context, sessionID string, hash string, expiresAt int) error {
	return nil
}

func (r *SessionRepository) Revoke(ctx context.Context, id string) error {
	return nil
}

func (r *SessionRepository) RevokeAllByUserID(ctx context.Context, id string) error {
	return nil
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	return nil
}