package validators

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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
func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	if path == "" {
		return nil, fmt.Errorf("private key file path can not be empty")
	}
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
func LoadPublicKey(path string) (*rsa.PublicKey, error) {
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

func getRefreshSecret() ([]byte, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_REFRESH_SECRET"))

	if len([]byte(secret)) < 32 {
		return nil, errors.New("JWT_REFRESH_SECRET must contain at least 32 bytes")
	}
	return []byte(secret), nil
}

func GenerateRefreshToken(
	tokenID string,
	userID string,
	issuer string,
	expiry time.Duration,
) (string, error) {
	secret, err := getRefreshSecret()
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	claims := TokenClaims{
		TokenType: RefreshTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			ID:        tokenID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)
	signedToken, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return signedToken, nil
}

func ValidateRefreshToken(
	tokenString string,
	issuer string,
) (*TokenClaims, error) {
	secret, err := getRefreshSecret()
	if err != nil {
		return nil, err
	}

	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing algorithm")
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	if claims.TokenType != RefreshTokenType {
		return nil, errors.New("token is not a refresh token")
	}

	if claims.Subject == "" {
		return nil, errors.New("token subject is missing")
	}

	return claims, nil
}

func HashRefreshToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

func VerifyRefreshTokenHash(token string, storedHash []byte) bool {
	incomingHash := HashRefreshToken(token)

	if len(incomingHash) != len(storedHash) {
		return false
	}

	return subtle.ConstantTimeCompare(
		incomingHash,
		storedHash,
	) == 1
}

func GenerateVerificationToken() (string, []byte, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", nil, err
	}

	token := base64.RawURLEncoding.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(token))

	return token, hash[:], nil
}
