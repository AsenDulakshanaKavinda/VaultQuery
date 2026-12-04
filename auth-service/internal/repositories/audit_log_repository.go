package repositories

import (
	"auth_service/internal/models"
	"context"
	"database/sql"
)

type AuditLogRepository struct {
	db *sql.DB
}

func NewAuditLogRepository(db *sql.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, u *models.AuditLog) error {
	return nil
}

func (r *AuditLogRepository) FindByUserID(ctx context.Context, userID string, limit int, offset string) error {
	return nil
}

func (r *AuditLogRepository) DeleteOlderThan(ctx context.Context, date string) error {
	return nil
}