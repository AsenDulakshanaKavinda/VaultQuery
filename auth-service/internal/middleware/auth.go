package middleware

import (
	"auth_service/internal/models"
	"crypto/rsa"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "user_role"
)

type AuthMiddleware struct {
	publicKey *rsa.PublicKey
	issuer    string
}

func NewAuthMiddleware(
	publicKey *rsa.PublicKey,
	issuer string,
) *AuthMiddleware {
	return &AuthMiddleware{
		publicKey: publicKey,
		issuer:    issuer,
	}
}

func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. read authorization header
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			return
		}

		// 2.extract bearer token
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header",
			})
			return
		}

		tokenString := parts[1]

		// 3.parse and validate jwt
		claims := &models.AccessTokenClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (any, error) {
				if token.Method.Alg() != jwt.SigningMethodRS256.Alg() {
					return nil, jwt.ErrSignatureInvalid
				}
				return m.publicKey, nil
			},
			jwt.WithValidMethods([]string{
				jwt.SigningMethodRS256.Alg(),
			}),
			jwt.WithIssuer(m.issuer),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		)

		if err != nil || token == nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired access token",
			})
			return
		}

		// 4. Ensure this is an access token.
		if claims.TokenType != "access" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token type",
			})
			return
		}

		// 5. Validate user ID.
		userID, err := uuid.Parse(claims.Subject)

		if err != nil || userID == uuid.Nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid user identity",
			})
			return
		}

		// 6. Validate role.
		if claims.Role != "admin" && claims.Role != "employee" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Invalid user role",
			})
			return
		}

		// 7. Store authenticated identity in Gin context.
		c.Set(ContextUserID, userID.String())
		c.Set(ContextRole, claims.Role)

		// Continue to the next middleware/handler.
		c.Next()

	}
}
