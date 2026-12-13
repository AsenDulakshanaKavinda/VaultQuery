package repositories

import (
	"auth_service/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrVerificationNotFound = errors.New("verification record not found")

type VerificationRepository struct {
	db *sql.DB
}

func NewVerificationRepository(db *sql.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

const verificationColumns = `token_hash, user_id, expires_at, used_at, created_at`

// scanEmailVerificationColumn scans a single row into an EmailVerification struct.
// It returns an error if scanning fails.
func scanEmailVerificationColumn(row interface{ Scan(dest ...any) error }) (*models.EmailVerification, error) {
	v := &models.EmailVerification{}
	err := row.Scan(
		&v.TokenHash,
		&v.UserID,
		&v.ExpiresAt,
		&v.UsedAt,
		&v.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Create inserts a new email verification record into the database.
func (r *VerificationRepository) Create(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
        DELETE FROM email_verifications
        WHERE user_id = $1 AND used_at IS NULL
    `, userID)
	if err != nil {
		return fmt.Errorf("failed to invalidate old tokens: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO email_verifications (
            token_hash, user_id, expires_at
        )
        VALUES ($1, $2, $3)
    `, tokenHash, userID, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to create verification token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit verification token: %w", err)
	}

	return nil
}

// ConsumeAndVerify consumes a verification token and verifies the associated user's email.
// It returns an error if the token is invalid, expired, or if the verification fails.
func (r *VerificationRepository) ConsumeAndVerify(
	ctx context.Context,
	tokenHash []byte,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var userID uuid.UUID

	err = tx.QueryRowContext(ctx, `
        UPDATE email_verifications
        SET used_at = now()
        WHERE token_hash = $1
          AND used_at IS NULL
          AND expires_at > now()
        RETURNING user_id
    `, tokenHash).Scan(&userID)

	if err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return fmt.Errorf("failed to consume verification token: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
        UPDATE users
        SET
            email_verified = TRUE,
            email_verified_at = COALESCE(email_verified_at, now()),
            updated_at = now()
        WHERE id = $1
    `, userID)

	if err != nil {
		return fmt.Errorf("failed to verify user email: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit email verification: %w", err)
	}

	return nil
}

// FindByTokenHash retrieves an email verification record by its token hash.
// It returns an error if the record is not found or if the query fails.
func (r *VerificationRepository) FindByTokenHash(ctx context.Context, hash string) (*models.EmailVerification, error) {
	query := fmt.Sprintf(`SELECT %s FROM email_verifications WHERE token_hash = $1`, verificationColumns)

	v, err := scanEmailVerificationColumn(r.db.QueryRowContext(ctx, query, []byte(hash)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no verification record for given token hash", ErrVerificationNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find verification by token hash: %w", err)
	}
	return v, nil
}

// MarkedAsUsed marks an email verification record as used by setting the used_at timestamp.
// It returns an error if the record is not found or if the update fails.
func (r *VerificationRepository) MarkedAsUsed(ctx context.Context, id string) error {
	now := time.Now().UTC()
	query := `
		UPDATE email_verifications
		SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, []byte(id), now)
	if err != nil {
		return fmt.Errorf("failed to mark verification as used: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no unused verification record found", ErrVerificationNotFound)
	}
	return nil
}

// DeleteByUserID deletes all email verification records associated with a given user ID.
// It returns an error if no records are found or if the deletion fails.
func (r *VerificationRepository) DeleteByUserID(ctx context.Context, id string) error {
	query := `DELETE FROM email_verifications WHERE user_id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete verifications by user ID: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no verification records for user ID %s", ErrVerificationNotFound, id)
	}
	return nil
}

// DeleteExpired removes all email verification records that have expired.
// It returns an error if the deletion fails.
func (r *VerificationRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM email_verifications WHERE expires_at <= $1`

	_, err := r.db.ExecContext(ctx, query, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to delete expired verifications: %w", err)
	}
	return nil
}

// DeleteByTokenHash removes a verification token using its SHA-256 hash.
func (r *VerificationRepository) DeleteByTokenHash(
	ctx context.Context,
	tokenHash []byte,
) error {
	query := `
		DELETE FROM email_verifications
		WHERE token_hash = $1
	`

	_, err := r.db.ExecContext(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("failed to delete verification token: %w", err)
	}

	return nil
}
