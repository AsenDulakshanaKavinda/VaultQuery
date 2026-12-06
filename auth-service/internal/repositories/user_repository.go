package repositories

import (
	"auth_service/internal/exceptions"
	"auth_service/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// userColumns defines the columns to be selected from the users table.
const userColumns = `
	id, email, name, password_hash, email_verified_at,
	status, role, groups, organization, title, location,
	created_at, updated_at
`

// scanUser scans a single row into a User struct.
// It returns an error if scanning fails.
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
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// Create inserts a new user into the database and returns the created user with timestamps.
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	query := `
		INSERT INTO users (
			id, email, name, password_hash, email_verified_at,
			status, role, groups, organization, title, location,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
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
	).Scan(&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create a new user: %w", err)
	}
	return nil
}

// FindByID retrieves a user by their ID. Returns ErrUserNotFound if no user is found.
func (r *UserRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM users WHERE id = $1`, userColumns)

	u, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find user with given ID: %w", err)
	}
	return u, nil
}

// FindByEmail retrieves a user by their email. Returns ErrUserNotFound if no user is found.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	query := fmt.Sprintf(`SELECT %s FROM users WHERE email = $1`, userColumns)

	u, err := scanUser(r.db.QueryRowContext(ctx, query, email))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no user with email %s", exceptions.ErrUserNotFound, email)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find user with given email: %w", err)
	}
	return u, nil
}

// EmailExists checks if a user with the given email exists.
func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check if email exists: %w", err)
	}
	return exists, nil
}

// Update updates the user's information in the database.
// It returns the updated user or an error.
func (r *UserRepository) Update(ctx context.Context, u *models.User) (*models.User, error) {
	u.UpdatedAt = time.Now().UTC()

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
			updated_at = $11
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
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, u.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	return updated, nil
}

// UpdatePassword updates the user's password hash in the database.
// It returns an error if the user is not found or if the update fails.
func (r *UserRepository) UpdatePassword(ctx context.Context, id string, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $2, updated_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id, passwordHash, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, id)
	}
	return nil
}

// UpdateEmailVerified sets the email_verified_at timestamp for the user with the given ID.
// It returns an error if the user is not found or if the update fails.
func (r *UserRepository) UpdateEmailVerified(ctx context.Context, id string) error {
	now := time.Now().UTC()
	query := `
		UPDATE users
		SET email_verified_at = $2, updated_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id, now, now)
	if err != nil {
		return fmt.Errorf("failed to update email verification status: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, id)
	}
	return nil
}

// UpdateStatus sets the user's status; pass a status string or adjust signature if needed.
func (r *UserRepository) UpdateStatus(ctx context.Context, id string) error {
	return r.SetStatus(ctx, id, "active")
}

// SetStatus updates the status of a user with the given ID.
// It returns an error if the user is not found or if the update fails.
func (r *UserRepository) SetStatus(ctx context.Context, id string, status string) error {
	query := `
		UPDATE users
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id, status, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, id)
	}
	return nil
}

func (r *UserRepository) ListUsers(ctx context.Context, limit int, offset int) ([]*models.User, error) {

	query := fmt.Sprintf(`
        SELECT %s
        FROM users
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `, userColumns)

	rows, err := r.db.QueryContext(
		ctx,
		query,
		limit,
		offset,
	)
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
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

// Delete removes a user from the database by their ID.
// It returns an error if the user is not found or if the deletion fails.
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: no user with ID %s", exceptions.ErrUserNotFound, id)
	}
	return nil
}
