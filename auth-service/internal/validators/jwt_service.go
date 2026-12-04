package validators

import (
	"crypto/rsa"
	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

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

// 
func GenerateToken() () {}

//
func ValidateToken() () {}

// 
func getRefreshSecret() {}

// 
func GenerateRefreshToken() () {}

// 
func ValidateRefreshToken() () {}


