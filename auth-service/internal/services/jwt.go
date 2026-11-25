package services

import (
	"AuthService/internal/config"
	"AuthService/internal/models"
	"crypto/rsa"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid or tampered token")
	ErrExpiredToken = errors.New("token has expired")
)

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

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	key, err := jwt.ParseRSAPublicKeyFromPEM(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	return key, nil
}

// GenerateToken creates a signed JWT string valid for 6 hours
// return signedToken, expiresInSeconds, error
func GenerateToken(user *models.User) (string, int64, error) {
	settings, err := config.LoadSettings()
	if err != nil {
		return "", 0, fmt.Errorf("failed to load settings: %w", err)
	}

	privatekey, err := loadPrivateKey(settings.JWTAccessPrivateKeyPath)
	if err != nil {
		return "", 0, err
	}

	expirationTime := time.Now().Add(6 * time.Hour)
	expiresInSeconds := int64(6 * 60 * 60)

	claims := &models.CustomClaims{
		UserID:       user.ID,
		Username:     user.Name,
		Role:         user.Role,
		Groups:       user.Groups,
		Organization: user.Organization,
	}

	claims.ExpiresAt = jwt.NewNumericDate(expirationTime)
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.Issuer = "AuthService"
	claims.Subject = user.ID
	claims.Audience = jwt.ClaimStrings{"data-platform"}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	signedToken, err := token.SignedString(privatekey)
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, expiresInSeconds, nil
}

func ValidateToken(tokenString string) (*models.CustomClaims, error) {
	settings, err := config.LoadSettings()
	if err != nil {
		return nil, fmt.Errorf("failed to load settings: %w", err)
	}

	publicKey, err := loadPublicKey(settings.JWTAccessPublicKeyPath)
	if err != nil {
		return nil, err
	}

	claims := &models.CustomClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodRS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return publicKey, nil
		},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer("AuthService-Refresh"),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

func getRefreshSecret() string {
	settings, err := config.LoadSettings()
	if err != nil {
		log.Printf("failed to read refresh key: %v\n", err)
	}
	secret := settings.SecretRefreshKey
	if secret == "" {
		return settings.SecretJwtKey
	}
	return secret
}

func GenerateRefreshToken(user *models.User) (string, int64, error) {
	// Set a longer expiration time, for example: 7 days
	expirationTime := time.Now().Add(7 * 24 * time.Hour)
	expiresInSeconds := int64(7 * 24 * 60 * 60)
	refreshJwtSecret := []byte(getRefreshSecret())

	claims := &models.CustomClaims{
		UserID:       user.ID,
		Username:     user.Name,
		Role:         user.Role,
		Groups:       user.Groups,
		Organization: user.Organization,
	}

	claims.ExpiresAt = jwt.NewNumericDate(expirationTime)
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	claims.Issuer = "AuthService-Refresh"
	claims.Subject = user.ID

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(refreshJwtSecret)
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return signedToken, expiresInSeconds, nil
}

// ValidateRefreshToken parses, verifies the signature using the refresh secret, and returns claims from a refresh token string
func ValidateRefreshToken(tokenString string) (*models.CustomClaims, error) {
	// Parse the token with claims validation using the refresh secret
	token, err := jwt.ParseWithClaims(tokenString, &models.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify that the signing method matches the expected HMAC algorithm (HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		refreshJwtSecret := []byte(getRefreshSecret())
		return refreshJwtSecret, nil // Crucial: uses the refresh secret instead of the access secret
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	// Extract and validate claims
	claims, ok := token.Claims.(*models.CustomClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
