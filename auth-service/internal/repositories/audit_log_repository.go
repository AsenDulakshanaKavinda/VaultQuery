package repositories

import (
	"auth_service/internal/models"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"time"
)

type AuditLogRepository struct {
	db *sql.DB
}

func NewAuditLogRepository(db *sql.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

const auditLogColumns = `
	id, user_id, event_type, ip_address, user_agent, metadata, created_at
`
//
func scanAuditLog(row interface{ Scan(dest ...any) error }) (*models.AuditLog, error) {
	a := &models.AuditLog{}
	var ipStr *string
	var metaBytes []byte

	err := row.Scan(
		&a.ID,
		&a.UserID,
		&a.EventType,
		&ipStr,
		&a.UserAgent,
		&metaBytes,
		&a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if ipStr != nil && *ipStr != "" {
		if parsed := net.ParseIP(*ipStr); parsed != nil {
			a.IPAddress = &parsed
		}
	}

	if len(metaBytes) > 0 {
		a.Metadata = json.RawMessage(metaBytes)
	} else {
		a.Metadata = json.RawMessage(`{}`)
	}

	return a, nil
}

//
func auditIPToString(ip *net.IP) *string {
	if ip == nil || *ip == nil {
		return nil
	}
	str := ip.String()
	return &str
}

//
func (r *AuditLogRepository) Create(ctx context.Context, u *models.AuditLog) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}

	metadata := u.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}

	query := `
		INSERT INTO audit_logs (
			id, user_id, event_type, ip_address, user_agent, metadata, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		u.ID,
		u.UserID,
		u.EventType,
		auditIPToString(u.IPAddress),
		u.UserAgent,
		[]byte(metadata),
		u.CreatedAt,
	).Scan(&u.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	return nil
}

// 
func (r *AuditLogRepository) FindByUserID(ctx context.Context, userID string, limit int, offset string) ([]*models.AuditLog, error) {
	offsetInt := 0
	if offset != "" {
		parsedOffset, err := strconv.Atoi(offset)
		if err != nil || parsedOffset < 0 {
			return nil, fmt.Errorf("invalid offset %q: %w", offset, err)
		}
		offsetInt = parsedOffset
	}

	if limit <= 0 {
		limit = 50
	}

	query := fmt.Sprintf(`
		SELECT %s FROM audit_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, auditLogColumns)

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offsetInt)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs for user: %w", err)
	}
	defer rows.Close()

	logs := make([]*models.AuditLog, 0)
	for rows.Next() {
		entry, err := scanAuditLog(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating audit log rows: %w", err)
	}
	return logs, nil
}

// 
func (r *AuditLogRepository) DeleteOlderThan(ctx context.Context, date string) error {
	var cutoff time.Time
	var err error

	if parsedTime, rfcErr := time.Parse(time.RFC3339, date); rfcErr == nil {
		cutoff = parsedTime.UTC()
	} else {
		cutoff, err = time.Parse("2006-01-02", date)
		if err != nil {
			return fmt.Errorf("invalid cutoff date %q (use RFC3339 or YYYY-MM-DD): %w", date, err)
		}
		cutoff = cutoff.UTC()
	}

	query := `DELETE FROM audit_logs WHERE created_at < $1`

	_, err = r.db.ExecContext(ctx, query, cutoff)
	if err != nil {
		return fmt.Errorf("failed to delete old audit logs: %w", err)
	}
	return nil
}