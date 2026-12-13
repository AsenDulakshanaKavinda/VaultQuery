
package models

import (
    "github.com/golang-jwt/jwt/v5"
)

type AccessTokenClaims struct {
    Role      string `json:"role"`
    TokenType string `json:"token_type"`

    jwt.RegisteredClaims
}
