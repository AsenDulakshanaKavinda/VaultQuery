package validators

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testIssuer = "auth-service-test"
	testUserID = "550e8400-e29b-41d4-a716-446655440000"
	testRole   = "employee"
	testGroup  = "engineering"
)

func generateTestRSAKey(t *testing.T) (*rsa.PrivateKey, *rsa.PublicKey) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}

	return privateKey, &privateKey.PublicKey
}

func writePrivateKey(t *testing.T, key *rsa.PrivateKey) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "private.pem")

	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})

	if err := os.WriteFile(path, pemBytes, 0600); err != nil {
		t.Fatalf("failed to write private key: %v", err)
	}

	return path
}

func writePublicKey(t *testing.T, key *rsa.PublicKey) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "public.pem")

	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(key),
	})

	if err := os.WriteFile(path, pemBytes, 0600); err != nil {
		t.Fatalf("failed to write public key: %v", err)
	}

	return path
}

// --------------------------------------------------
// RSA KEY LOADING TESTS
// --------------------------------------------------

func TestLoadPrivateKey(t *testing.T) {
	privateKey, _ := generateTestRSAKey(t)
	path := writePrivateKey(t, privateKey)

	loadedKey, err := LoadPrivateKey(path)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if loadedKey.N.Cmp(privateKey.N) != 0 {
		t.Fatal("loaded private key does not match original key")
	}
}

func TestLoadPrivateKey_EmptyPath(t *testing.T) {
	_, err := LoadPrivateKey("")

	if err == nil {
		t.Fatal("expected error for empty private key path")
	}
}

func TestLoadPrivateKey_FileNotFound(t *testing.T) {
	_, err := LoadPrivateKey("nonexistent_private.pem")

	if err == nil {
		t.Fatal("expected error for missing private key file")
	}
}

func TestLoadPrivateKey_InvalidPEM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.pem")

	if err := os.WriteFile(path, []byte("invalid pem"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadPrivateKey(path)

	if err == nil {
		t.Fatal("expected error for invalid PEM")
	}
}

func TestLoadPublicKey(t *testing.T) {
	privateKey, publicKey := generateTestRSAKey(t)
	path := writePublicKey(t, publicKey)

	loadedKey, err := LoadPublicKey(path)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if loadedKey.N.Cmp(publicKey.N) != 0 {
		t.Fatal("loaded public key does not match original key")
	}

	_ = privateKey
}

func TestLoadPublicKey_FileNotFound(t *testing.T) {
	_, err := LoadPublicKey("nonexistent_public.pem")

	if err == nil {
		t.Fatal("expected error for missing public key file")
	}
}

func TestLoadPublicKey_InvalidPEM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.pem")

	if err := os.WriteFile(path, []byte("invalid pem"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadPublicKey(path)

	if err == nil {
		t.Fatal("expected error for invalid PEM")
	}
}

// --------------------------------------------------
// ACCESS TOKEN TESTS
// --------------------------------------------------

func TestGenerateToken(t *testing.T) {
	privateKey, publicKey := generateTestRSAKey(t)

	token, err := GenerateToken(
		testUserID,
		testRole,
		testGroup,
		privateKey,
		testIssuer,
		15*time.Minute,
	)

	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	if token == "" {
		t.Fatal("expected generated token, got empty string")
	}

	claims, err := ValidateToken(token, publicKey, testIssuer)

	if err != nil {
		t.Fatalf("failed to validate generated token: %v", err)
	}

	if claims.Subject != testUserID {
		t.Errorf("expected subject %s, got %s", testUserID, claims.Subject)
	}

	if claims.Role != testRole {
		t.Errorf("expected role %s, got %s", testRole, claims.Role)
	}

	if claims.Group != testGroup {
		t.Errorf("expected group %s, got %s", testGroup, claims.Group)
	}

	if claims.TokenType != AccessTokenType {
		t.Errorf("expected token type %s, got %s", AccessTokenType, claims.TokenType)
	}

	if claims.Issuer != testIssuer {
		t.Errorf("expected issuer %s, got %s", testIssuer, claims.Issuer)
	}

	if claims.ID == "" {
		t.Error("expected token ID, got empty string")
	}

	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		t.Error("expected token expiration to be in the future")
	}
}

func TestValidateToken_Expired(t *testing.T) {
	privateKey, publicKey := generateTestRSAKey(t)

	token, err := GenerateToken(
		testUserID,
		testRole,
		testGroup,
		privateKey,
		testIssuer,
		-1*time.Minute,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateToken(token, publicKey, testIssuer)

	if err == nil {
		t.Fatal("expected expired token validation to fail")
	}
}

func TestValidateToken_WrongIssuer(t *testing.T) {
	privateKey, publicKey := generateTestRSAKey(t)

	token, err := GenerateToken(
		testUserID,
		testRole,
		testGroup,
		privateKey,
		testIssuer,
		15*time.Minute,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateToken(token, publicKey, "wrong-issuer")

	if err == nil {
		t.Fatal("expected validation to fail for incorrect issuer")
	}
}

func TestValidateToken_WrongPublicKey(t *testing.T) {
	privateKey, _ := generateTestRSAKey(t)
	_, wrongPublicKey := generateTestRSAKey(t)

	token, err := GenerateToken(
		testUserID,
		testRole,
		testGroup,
		privateKey,
		testIssuer,
		15*time.Minute,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateToken(token, wrongPublicKey, testIssuer)

	if err == nil {
		t.Fatal("expected validation to fail with wrong public key")
	}
}

func TestValidateToken_InvalidToken(t *testing.T) {
	_, publicKey := generateTestRSAKey(t)

	_, err := ValidateToken(
		"invalid.token.value",
		publicKey,
		testIssuer,
	)

	if err == nil {
		t.Fatal("expected invalid token to fail")
	}
}

func TestValidateToken_EmptyToken(t *testing.T) {
	_, publicKey := generateTestRSAKey(t)

	_, err := ValidateToken("", publicKey, testIssuer)

	if err == nil {
		t.Fatal("expected empty token to fail")
	}
}

// --------------------------------------------------
// REFRESH TOKEN TESTS
// --------------------------------------------------

func setTestRefreshSecret(t *testing.T) {
	t.Helper()

	t.Setenv(
		"JWT_REFRESH_SECRET",
		"test-refresh-secret-which-is-at-least-32-bytes-long",
	)
}

func TestGenerateRefreshToken(t *testing.T) {
	setTestRefreshSecret(t)

	tokenID := "session-123"

	token, err := GenerateRefreshToken(
		tokenID,
		testUserID,
		testIssuer,
		7*24*time.Hour,
	)

	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	if token == "" {
		t.Fatal("expected refresh token, got empty string")
	}

	claims, err := ValidateRefreshToken(token, testIssuer)

	if err != nil {
		t.Fatalf("failed to validate refresh token: %v", err)
	}

	if claims.ID != tokenID {
		t.Errorf("expected token ID %s, got %s", tokenID, claims.ID)
	}

	if claims.Subject != testUserID {
		t.Errorf("expected subject %s, got %s", testUserID, claims.Subject)
	}

	if claims.TokenType != RefreshTokenType {
		t.Errorf("expected refresh token type, got %s", claims.TokenType)
	}
}

func TestGenerateRefreshToken_MissingSecret(t *testing.T) {
	t.Setenv("JWT_REFRESH_SECRET", "")

	_, err := GenerateRefreshToken(
		"session-123",
		testUserID,
		testIssuer,
		7*24*time.Hour,
	)

	if err == nil {
		t.Fatal("expected error when refresh secret is missing")
	}
}

func TestGenerateRefreshToken_ShortSecret(t *testing.T) {
	t.Setenv("JWT_REFRESH_SECRET", "short-secret")

	_, err := GenerateRefreshToken(
		"session-123",
		testUserID,
		testIssuer,
		7*24*time.Hour,
	)

	if err == nil {
		t.Fatal("expected error for short refresh secret")
	}
}

func TestValidateRefreshToken_Expired(t *testing.T) {
	setTestRefreshSecret(t)

	token, err := GenerateRefreshToken(
		"session-123",
		testUserID,
		testIssuer,
		-1*time.Minute,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateRefreshToken(token, testIssuer)

	if err == nil {
		t.Fatal("expected expired refresh token to fail")
	}
}

func TestValidateRefreshToken_WrongIssuer(t *testing.T) {
	setTestRefreshSecret(t)

	token, err := GenerateRefreshToken(
		"session-123",
		testUserID,
		testIssuer,
		7*24*time.Hour,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateRefreshToken(token, "wrong-issuer")

	if err == nil {
		t.Fatal("expected validation to fail for incorrect issuer")
	}
}

func TestValidateRefreshToken_InvalidToken(t *testing.T) {
	setTestRefreshSecret(t)

	_, err := ValidateRefreshToken(
		"invalid.token.value",
		testIssuer,
	)

	if err == nil {
		t.Fatal("expected invalid refresh token to fail")
	}
}

// --------------------------------------------------
// REFRESH TOKEN HASH TESTS
// --------------------------------------------------

func TestHashRefreshToken(t *testing.T) {
	token := "my-refresh-token"

	hash := HashRefreshToken(token)

	if len(hash) != sha256.Size {
		t.Fatalf("expected hash size %d, got %d", sha256.Size, len(hash))
	}

	expectedHash := sha256.Sum256([]byte(token))

	if base64.StdEncoding.EncodeToString(hash) !=
		base64.StdEncoding.EncodeToString(expectedHash[:]) {
		t.Fatal("refresh token hash does not match expected SHA256 hash")
	}
}

func TestVerifyRefreshTokenHash_Valid(t *testing.T) {
	token := "my-refresh-token"

	hash := HashRefreshToken(token)

	if !VerifyRefreshTokenHash(token, hash) {
		t.Fatal("expected refresh token hash verification to succeed")
	}
}

func TestVerifyRefreshTokenHash_Invalid(t *testing.T) {
	token := "my-refresh-token"
	wrongToken := "another-refresh-token"

	hash := HashRefreshToken(token)

	if VerifyRefreshTokenHash(wrongToken, hash) {
		t.Fatal("expected incorrect refresh token hash verification to fail")
	}
}

func TestVerifyRefreshTokenHash_InvalidLength(t *testing.T) {
	token := "my-refresh-token"

	if VerifyRefreshTokenHash(token, []byte("short")) {
		t.Fatal("expected invalid hash length verification to fail")
	}
}

// --------------------------------------------------
// EMAIL VERIFICATION TOKEN TESTS
// --------------------------------------------------

func TestGenerateVerificationToken(t *testing.T) {
	token, hash, err := GenerateVerificationToken()

	if err != nil {
		t.Fatalf("failed to generate verification token: %v", err)
	}

	if token == "" {
		t.Fatal("expected verification token, got empty string")
	}

	if len(hash) != sha256.Size {
		t.Fatalf("expected hash size %d, got %d", sha256.Size, len(hash))
	}

	decoded, err := base64.RawURLEncoding.DecodeString(token)

	if err != nil {
		t.Fatalf("verification token is not valid base64 URL encoding: %v", err)
	}

	if len(decoded) != 32 {
		t.Fatalf("expected 32 random bytes, got %d", len(decoded))
	}

	expectedHash := sha256.Sum256([]byte(token))

	if !strings.EqualFold(
		base64.StdEncoding.EncodeToString(hash),
		base64.StdEncoding.EncodeToString(expectedHash[:]),
	) {
		t.Fatal("verification token hash does not match")
	}
}

func TestGenerateVerificationToken_Unique(t *testing.T) {
	token1, _, err := GenerateVerificationToken()

	if err != nil {
		t.Fatal(err)
	}

	token2, _, err := GenerateVerificationToken()

	if err != nil {
		t.Fatal(err)
	}

	if token1 == token2 {
		t.Fatal("expected generated verification tokens to be unique")
	}
}

// --------------------------------------------------
// TOKEN TYPE SEPARATION TESTS
// --------------------------------------------------

func TestAccessTokenCannotBeUsedAsRefreshToken(t *testing.T) {
	privateKey, publicKey := generateTestRSAKey(t)
	setTestRefreshSecret(t)

	accessToken, err := GenerateToken(
		testUserID,
		testRole,
		testGroup,
		privateKey,
		testIssuer,
		15*time.Minute,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateRefreshToken(accessToken, testIssuer)

	if err == nil {
		t.Fatal("access token must not be accepted as refresh token")
	}

	_ = publicKey
}

func TestRefreshTokenCannotBeUsedAsAccessToken(t *testing.T) {
	setTestRefreshSecret(t)
	privateKey, publicKey := generateTestRSAKey(t)

	refreshToken, err := GenerateRefreshToken(
		"session-123",
		testUserID,
		testIssuer,
		7*24*time.Hour,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateToken(refreshToken, publicKey, testIssuer)

	if err == nil {
		t.Fatal("refresh token must not be accepted as access token")
	}

	_ = privateKey
}

// --------------------------------------------------
// SIGNING ALGORITHM TEST
// --------------------------------------------------

func TestValidateToken_RejectsHS256(t *testing.T) {
	_, publicKey := generateTestRSAKey(t)

	claims := TokenClaims{
		TokenType: AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    testIssuer,
			Subject:   testUserID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte("some-secret"))

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateToken(signedToken, publicKey, testIssuer)

	if err == nil {
		t.Fatal("expected HS256 token to be rejected")
	}
}

func TestValidateRefreshToken_RejectsRS256(t *testing.T) {
	setTestRefreshSecret(t)

	privateKey, _ := generateTestRSAKey(t)

	claims := TokenClaims{
		TokenType: RefreshTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    testIssuer,
			Subject:   testUserID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	signedToken, err := token.SignedString(privateKey)

	if err != nil {
		t.Fatal(err)
	}

	_, err = ValidateRefreshToken(signedToken, testIssuer)

	if err == nil {
		t.Fatal("expected RS256 token to be rejected")
	}
}
