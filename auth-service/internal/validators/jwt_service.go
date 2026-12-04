package validators

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

type TokenClaims struct {
	Role      string `json:"role,omitempty"`
	Group     string `json:"group,omitempty"`
	TokenType string `json:"token_type"`

	jwt.RegisteredClaims
}

// readPrivateKey reads an RSA private key from a PEM file and returns it as an *rsa.PrivateKey.
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	return key, nil
}

// readPublicKey reads an RSA public key from a PEM file and returns it as an *rsa.PublicKey.
func loadPublicKey(path string) (*rsa.PublicKey, error) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}
	key, err := jwt.ParseRSAPublicKeyFromPEM(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	return key, nil
}

func GenerateToken(
	userID string,
	role string,
	group string,
	privateKey *rsa.PrivateKey,
	issuer string,
	expiry time.Duration,
) (string, error) {
	now := time.Now().UTC()

	claims := TokenClaims{
		Role:      role,
		Group:     group,
		TokenType: AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			ID:        uuid.New().String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodRS256,
		claims,
	)
	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return signedToken, nil
}

func ValidateToken(
	tokenString string,
	publicKey *rsa.PublicKey,
	issuer string,
) (*TokenClaims, error) {
	claims := &TokenClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(toke *jwt.Token) (any, error) {
			if toke.Method != jwt.SigningMethodRS256 {
				return nil, errors.New("unexpected signing algorithm")
			}
			return publicKey, nil
		},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid access token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid access token")
	}

	if claims.TokenType != AccessTokenType {
		return nil, errors.New("token is not an access token")
	}

	if claims.Subject == "" {
		return nil, errors.New("token subject is missing")
	}

	return claims, nil
}

func getRefreshSecret() {}

func GenerateRefreshToken() {}

func ValidateRefreshToken() {}
