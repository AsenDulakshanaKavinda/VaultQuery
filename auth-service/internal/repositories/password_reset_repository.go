package repositories

import (
	"auth_service/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrPasswordResetNotFound = errors.New("password reset record not found")

type PasswordRestRepository struct {
	db *sql.DB
}

func NewPasswordRestRepository(db *sql.DB) *PasswordRestRepository {
	return &PasswordRestRepository{db: db}
}

const passwordResetColumns = `token_hash, user_id, expires_at, used_at, created_at`

//
func scanPasswordReset(row interface{ Scan(dest ...any) error }) (*models.PasswordReset, error) {
	pr := &models.PasswordReset{}
	err := row.Scan(
		&pr.TokenHash,
		&pr.UserID,
		&pr.ExpiresAt,
		&pr.UsedAt,
		&pr.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

//
func (r *PasswordRestRepository) Create(ctx context.Context, u *models.PasswordReset) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}

	query := `
		INSERT INTO password_resets (token_hash, user_id, expires_at, used_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		u.TokenHash,
		u.UserID,
		u.ExpiresAt,
		u.UsedAt,
		u.CreatedAt,
	).Scan(&u.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create password reset record: %w", err)
	}
	return nil
}

//
func (r *PasswordRestRepository) FindByTokenHash(ctx context.Context, hash string) (*models.PasswordReset, error) {
	query := fmt.Sprintf(`SELECT %s FROM password_resets WHERE token_hash = $1`, passwordResetColumns)

	pr, err := scanPasswordReset(r.db.QueryRowContext(ctx, query, []byte(hash)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no password reset record for given token hash", ErrPasswordResetNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find password reset by token hash: %w", err)
	}
	return pr, nil
}

//
func (r *PasswordRestRepository) MarkAsUsed(ctx context.Context, id string) error {
	now := time.Now().UTC()
	query := `
		UPDATE password_resets
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, []byte(id), now)
	if err != nil {
		return fmt.Errorf("failed to mark password reset as used: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no unused password reset record found", ErrPasswordResetNotFound)
	}
	return nil
}

//
func (r *PasswordRestRepository) DeleteByUserID(ctx context.Context, id string) error {
	query := `DELETE FROM password_resets WHERE user_id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete password resets by user ID: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no password reset records for user ID %s", ErrPasswordResetNotFound, id)
	}
	return nil
}

// 
func (r *PasswordRestRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM password_resets WHERE expires_at <= $1`

	_, err := r.db.ExecContext(ctx, query, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to delete expired password resets: %w", err)
	}
	return nil
}