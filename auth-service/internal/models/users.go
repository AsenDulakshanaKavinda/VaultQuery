package models


import (
    "time"

    "github.com/google/uuid"
)

type User struct {
    ID           uuid.UUID  `json:"id" db:"id"`
    Email        string     `json:"email" db:"email"`
    Name         string     `json:"name" db:"name"`
    PasswordHash string     `json:"-" db:"password_hash"`

    EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty" db:"email_verified_at"`

    Status       string `json:"status" db:"status"`
    Role         string `json:"role" db:"role"`

    Groups       string `json:"groups" db:"groups"`
    Organization string `json:"organization" db:"organization"`

    Title        *string `json:"title,omitempty" db:"title"`
    Location     *string `json:"location,omitempty" db:"location"`

    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}