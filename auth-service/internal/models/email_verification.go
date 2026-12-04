package models

import (
    "time"

    "github.com/google/uuid"
)

type EmailVerification struct {
    TokenHash []byte    `json:"-" db:"token_hash"`
    UserID    uuid.UUID `json:"user_id" db:"user_id"`

    ExpiresAt time.Time  `json:"expires_at" db:"expires_at"`
    UsedAt    *time.Time `json:"used_at,omitempty" db:"used_at"`

    CreatedAt time.Time `json:"created_at" db:"created_at"`
}