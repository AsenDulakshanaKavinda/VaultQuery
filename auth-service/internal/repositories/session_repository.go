package repositories

import (
	"auth_service/internal/exceptions"
	"auth_service/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"time"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

const sessionColumns = `
	id, user_id, family_id, token_hash, expires_at,
	revoked_at, user_agent, ip_address, created_at
`

// scanRefreshToken scans a single row into a RefreshToken struct.
// It returns an error if scanning fails.
func scanRefreshToken(row interface{ Scan(dest ...any) error }) (*models.RefreshToken, error) {
	s := &models.RefreshToken{}
	var ipStr *string

	err := row.Scan(
		&s.ID,
		&s.UserID,
		&s.FamilyID,
		&s.TokenHash,
		&s.ExpiresAt,
		&s.RevokedAt,
		&s.UserAgent,
		&ipStr,
		&s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if ipStr != nil && *ipStr != "" {
		if parsed := net.ParseIP(*ipStr); parsed != nil {
			s.IPAddress = &parsed
		}
	}

	return s, nil
}

// ipToString converts a net.IP pointer to a string pointer.
// It returns nil if the input is nil or points to a nil IP.
func ipToString(ip *net.IP) *string {
	if ip == nil || *ip == nil {
		return nil
	}
	str := ip.String()
	return &str
}

// Create inserts a new refresh token session into the database.
// It returns an error if the insertion fails.
func (r *SessionRepository) Create(ctx context.Context, s *models.RefreshToken) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}

	query := `
		INSERT INTO refresh_tokens (
			id, user_id, family_id, token_hash, expires_at,
			revoked_at, user_agent, ip_address, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		s.ID,
		s.UserID,
		s.FamilyID,
		s.TokenHash,
		s.ExpiresAt,
		s.RevokedAt,
		s.UserAgent,
		ipToString(s.IPAddress),
		s.CreatedAt,
	).Scan(&s.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create refresh token session: %w", err)
	}
	return nil
}

// FindByID retrieves a refresh token session by its ID.
// It returns an error if the session is not found or if the query fails.
func (r *SessionRepository) FindByID(ctx context.Context, id string) (*models.RefreshToken, error) {
	query := fmt.Sprintf(`SELECT %s FROM refresh_tokens WHERE id = $1`, sessionColumns)

	s, err := scanRefreshToken(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no session with ID %s", exceptions.ErrSessionNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find session by ID: %w", err)
	}
	return s, nil
}

// FindByRefreshTokenHash retrieves a refresh token session by its token hash.
// It returns an error if the session is not found or if the query fails.
func (r *SessionRepository) FindByRefreshTokenHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	query := fmt.Sprintf(`SELECT %s FROM refresh_tokens WHERE token_hash = $1`, sessionColumns)

	s, err := scanRefreshToken(r.db.QueryRowContext(ctx, query, []byte(hash)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no session for given refresh token hash", exceptions.ErrSessionNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find session by refresh token hash: %w", err)
	}
	return s, nil
}

// FindAllByUserID retrieves all refresh token sessions for a given user ID.
// It returns an error if the query fails.
func (r *SessionRepository) FindAllByUserID(ctx context.Context, id string) ([]*models.RefreshToken, error) {
	query := fmt.Sprintf(`
		SELECT %s FROM refresh_tokens
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, sessionColumns)

	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions for user: %w", err)
	}
	defer rows.Close()

	sessions := make([]*models.RefreshToken, 0)
	for rows.Next() {
		s, err := scanRefreshToken(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan refresh token session: %w", err)
		}
		sessions = append(sessions, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating session rows: %w", err)
	}
	return sessions, nil
}

// UpdateRefreshToken updates the token hash and expiration time of a refresh token session.
// It returns an error if the session is not found or if the update fails.
func (r *SessionRepository) UpdateRefreshToken(ctx context.Context, sessionID string, hash string, expiresAt int) error {
	expTime := time.Unix(int64(expiresAt), 0).UTC()
	query := `
		UPDATE refresh_tokens
		SET token_hash = $2, expires_at = $3
		WHERE id = $1 AND revoked_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, sessionID, []byte(hash), expTime)
	if err != nil {
		return fmt.Errorf("failed to update refresh token: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no active session with ID %s", exceptions.ErrSessionNotFound, sessionID)
	}
	return nil
}

// Revoke marks a refresh token session as revoked by setting the revoked_at timestamp.
// It returns an error if the session is not found or if the update fails.
func (r *SessionRepository) Revoke(ctx context.Context, id string) error {
	now := time.Now().UTC()
	query := `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE id = $1 AND revoked_at IS NULL
	`

	res, err := r.db.ExecContext(ctx, query, id, now)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no active session with ID %s", exceptions.ErrSessionNotFound, id)
	}
	return nil
}

// RevokeAllByUserID revokes all active refresh token sessions for a given user ID.
// It returns an error if the update fails.
func (r *SessionRepository) RevokeAllByUserID(ctx context.Context, id string) error {
	now := time.Now().UTC()
	query := `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, id, now)
	if err != nil {
		return fmt.Errorf("failed to revoke user sessions: %w", err)
	}
	return nil
}

// Rotate atomically revokes an old refresh token session and inserts a new refresh token session.
// If either operation fails, the entire transaction is rolled back.
func (r *SessionRepository) Rotate(ctx context.Context, oldSessionID string, newSession *models.RefreshToken) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin session rotation transaction: %w", err)
	}

	// Rollback is safe even if the transaction has already committed.
	defer tx.Rollback()

	// 1. Revoke the old session.
	now := time.Now().UTC()

	revokeQuery := `
        UPDATE refresh_tokens
        SET revoked_at = $2
        WHERE id = $1
          AND revoked_at IS NULL
          AND expires_at > $2
    `

	result, err := tx.ExecContext(
		ctx,
		revokeQuery,
		oldSessionID,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke old session: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check revoked session: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf(
			"%w: old session is missing, expired, or already revoked",
			exceptions.ErrSessionNotFound,
		)
	}

	// 2. Set creation timestamp if missing.
	if newSession.CreatedAt.IsZero() {
		newSession.CreatedAt = now
	}

	// 3. Insert the new session.
	insertQuery := `
        INSERT INTO refresh_tokens (
            id,
            user_id,
            family_id,
            token_hash,
            expires_at,
            revoked_at,
            user_agent,
            ip_address,
            created_at
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    `

	_, err = tx.ExecContext(
		ctx,
		insertQuery,
		newSession.ID,
		newSession.UserID,
		newSession.FamilyID,
		newSession.TokenHash,
		newSession.ExpiresAt,
		newSession.RevokedAt,
		newSession.UserAgent,
		ipToString(newSession.IPAddress),
		newSession.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert new session: %w", err)
	}

	// 4. Commit both operations.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit session rotation: %w", err)
	}

	return nil
}

// DeleteExpired removes all refresh token sessions that have expired.
// It returns an error if the deletion fails.
func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at <= $1`

	_, err := r.db.ExecContext(ctx, query, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}
	return nil
}
