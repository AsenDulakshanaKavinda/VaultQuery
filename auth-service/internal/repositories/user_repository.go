// Package handles database operations for user entities.
// It provides methods to create, read, update, and delete users,
// as well as to manage user verification and status.
//
// The UserRepository struct encapsulates a database connection and
// provides methods to interact with the users table in the database.
// It ensures that user data is handled consistently and securely,
// including password hashing and email verification status management.

package repositories

import (
	"auth_service/internal/exceptions"
	"auth_service/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Keep this order synchronized with scanUser.
const userColumns = `
	id, email, name, password_hash, email_verified_at,
	status, role, groups, organization, title, location,
	created_at, updated_at, email_verified
`

// scanUser converts a database row into a User model.
func scanUser(row interface{ Scan(dest ...any) error }) (*models.User, error) {
	u := &models.User{}

	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Name,
		&u.PasswordHash,
		&u.EmailVerifiedAt,
		&u.Status,
		&u.Role,
		&u.Groups,
		&u.Organization,
		&u.Title,
		&u.Location,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.EmailVerified,
	)
	if err != nil {
		return nil, err
	}

	return u, nil
}

// synchronizeVerification keeps the boolean and timestamp consistent.
func synchronizeVerification(u *models.User) {
	if u.EmailVerified {
		if u.EmailVerifiedAt == nil {
			now := time.Now().UTC()
			u.EmailVerifiedAt = &now
		}
	} else {
		u.EmailVerifiedAt = nil
	}
}

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	now := time.Now().UTC()

	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}

	u.UpdatedAt = now

	synchronizeVerification(u)

	query := `
		INSERT INTO users (
			id, email, name, password_hash, email_verified_at,
			status, role, groups, organization, title, location,
			created_at, updated_at, email_verified
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14
		)
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		u.ID,
		u.Email,
		u.Name,
		u.PasswordHash,
		u.EmailVerifiedAt,
		u.Status,
		u.Role,
		u.Groups,
		u.Organization,
		u.Title,
		u.Location,
		u.CreatedAt,
		u.UpdatedAt,
		u.EmailVerified,
	).Scan(&u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" &&
				pqErr.Constraint == "users_email_key" {
				return fmt.Errorf(
					"%w: %s",
					exceptions.ErrEmailAlreadyExists,
					u.Email,
				)
			}
		}

		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// FindByID retrieves a user by ID.
func (r *UserRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE id = $1`

	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("failed to convert str to uuid: %v", err)

	}

	u, err := scanUser(r.db.QueryRowContext(ctx, query, userID))

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf(
				"%w: no user with ID %s",
				exceptions.ErrUserNotFound,
				id,
			)

		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return u, nil
}

// FindByEmail retrieves a user by email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE email = $1`

	u, err := scanUser(r.db.QueryRowContext(ctx, query, email))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf(
			"%w: no user with email %s",
			exceptions.ErrUserNotFound,
			email,
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return u, nil
}

// EmailExists checks whether an email is already registered.
func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS (
		SELECT 1 FROM users WHERE email = $1
	)`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return exists, nil
}

// Update updates user profile information and verification status.
func (r *UserRepository) Update(ctx context.Context, u *models.User) (*models.User, error) {
	u.UpdatedAt = time.Now().UTC()

	synchronizeVerification(u)

	query := fmt.Sprintf(`
		UPDATE users
		SET
			email = $2,
			name = $3,
			email_verified_at = $4,
			status = $5,
			role = $6,
			groups = $7,
			organization = $8,
			title = $9,
			location = $10,
			updated_at = $11,
			email_verified = $12
		WHERE id = $1
		RETURNING %s
	`, userColumns)

	updated, err := scanUser(r.db.QueryRowContext(
		ctx,
		query,
		u.ID,
		u.Email,
		u.Name,
		u.EmailVerifiedAt,
		u.Status,
		u.Role,
		u.Groups,
		u.Organization,
		u.Title,
		u.Location,
		u.UpdatedAt,
		u.EmailVerified,
	))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf(
			"%w: no user with ID %s",
			exceptions.ErrUserNotFound,
			u.ID,
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return updated, nil
}

// UpdatePassword changes a user's password hash.
func (r *UserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $2, updated_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(
		ctx,
		query,
		id,
		passwordHash,
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return checkAffectedRows(res, id)
}

// UpdateEmailVerified marks the user's email as verified.
func (r *UserRepository) UpdateEmailVerified(ctx context.Context, id string) error {
	now := time.Now().UTC()

	query := `
		UPDATE users
		SET
			email_verified = TRUE,
			email_verified_at = $2,
			updated_at = $2
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id, now)
	if err != nil {
		return fmt.Errorf("failed to update email verification: %w", err)
	}

	return checkAffectedRows(res, id)
}

// UpdateStatus sets a user to active.
func (r *UserRepository) UpdateStatus(ctx context.Context, id string) error {
	return r.SetStatus(ctx, id, "active")
}

// SetStatus updates the user's status.
func (r *UserRepository) SetStatus(ctx context.Context, id string, status string) error {
	query := `
		UPDATE users
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(
		ctx,
		query,
		id,
		status,
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}

	return checkAffectedRows(res, id)
}

// ListUsers retrieves users with pagination.
func (r *UserRepository) ListUsers(ctx context.Context, limit int, offset int) ([]*models.User, error) {
	if limit <= 0 {
		limit = 20
	}

	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, userColumns)

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	users := make([]*models.User, 0)

	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}

	return users, nil
}

// Delete removes a user.
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return checkAffectedRows(res, id)
}

// Validate marks a user as email-verified.
// Kept as an alias for compatibility with existing callers.
func (r *UserRepository) Validate(ctx context.Context, id string) error {
	return r.UpdateEmailVerified(ctx, id)
}

// ValidateUserByEmail marks a user as email-verified by their ID.
// This method is typically used after a user clicks on a verification link sent to their email.
func (r *UserRepository) ValidateUserByEmail(ctx context.Context, id string) error {
	query := `
		UPDATE users
		SET email_verified = $2, email_verified_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to update email validation of user: %w", err)
	}

	return checkAffectedRows(res, id)

}

// ApproveUser updates a user's status and profile information.
// This method is typically used by administrators to approve a user's account and set their associated details.
func (r *UserRepository) ApproveUser(ctx context.Context, email, status, groups, organization, title, location string) error {
	query := `
		UPDATE users
		SET status = $2, groups = $3, organization = $4, title = $5, location = $6
		WHERE email = $1
	`
	res, err := r.db.ExecContext(ctx, query, email, status, groups, organization, title, location)
	if err != nil {
		return fmt.Errorf("failed to approve of user: %w", err)
	}

	return checkAffectedRows(res, email)

}

// checkAffectedRows checks whether an UPDATE or DELETE affected a user.
func checkAffectedRows(res sql.Result, id string) error {
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf(
			"%w: no user with ID %s",
			exceptions.ErrUserNotFound,
			id,
		)
	}

	return nil
}
