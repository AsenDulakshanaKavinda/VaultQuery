package handlers

import (
	"auth_service/internal/exceptions"
	"auth_service/internal/models"
	"auth_service/internal/repositories"
	"auth_service/internal/requests"
	"auth_service/internal/responses"
	"auth_service/internal/services"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"auth_service/internal/validators"
	"net/http"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userRepo              *repositories.UserRepository
	sessionRepo           *repositories.SessionRepository
	emailVerificationRepo *repositories.VerificationRepository
	emailService          *services.EmailService
	privateKey            *rsa.PrivateKey
	issuer                string
	accessExpiry          time.Duration
	refreshExpiry         time.Duration
}

func NewAuthHandler(
	userRepo *repositories.UserRepository,
	sessionRepo *repositories.SessionRepository,
	emailVerificationRepo *repositories.VerificationRepository,
	emailService *services.EmailService,
	privateKey *rsa.PrivateKey,
	issuer string,
	accessExpiry time.Duration,
	refreshExpiry time.Duration,

) *AuthHandler {
	return &AuthHandler{
		userRepo:              userRepo,
		sessionRepo:           sessionRepo,
		emailVerificationRepo: emailVerificationRepo,
		emailService:          emailService,
		privateKey:            privateKey,
		issuer:                issuer,
		accessExpiry:          accessExpiry,
		refreshExpiry:         refreshExpiry,
	}
}

// Register handles user registration requests
// It validates the input, hashes the password, creates a new user record,
// and sends a verification email.
func (h *AuthHandler) Register(c *gin.Context) {
	var req requests.RegisterRequest

	// 1. bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Invalid registration details",
			err,
		)
		return
	}

	// 2. normalize user input
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Name == "" {
		log.Printf("Name can not be empty")
		responses.Error(
			c,
			http.StatusBadRequest,
			"Name is required",
			nil,
		)
	}

	if len([]byte(req.Password)) > 72 {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Password must not exceed 72 bytes",
			nil,
		)
		return
	}

	// 3. hash password
	hashedPassword, err := validators.HashPassword(req.Password)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to process password",
			err,
		)
		return
	}

	// 4. create user model
	userID := uuid.New()
	newUser := &models.User{
		ID:              userID,
		Email:           req.Email,
		Name:            req.Name,
		PasswordHash:    hashedPassword,
		EmailVerifiedAt: nil,
		Status:          "pending",
		Role:            "employee",
		Groups:          "pending",
		Organization:    "pending",
		Title:           nil,
		Location:        nil,
	}

	// 5. save user
	if err := h.userRepo.Create(c, newUser); err != nil {
		// duplicate email
		if errors.Is(err, exceptions.ErrEmailAlreadyExists) {
			log.Printf("An account with this email already exists: %v", err)
			responses.Error(
				c,
				http.StatusConflict,
				"An account with this email already exists",
				err,
			)
			return
		}

		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete registration",
			err,
		)
		return
	}

	// create verification token
	validateToken, validateTokenHash, err := validators.GenerateVerificationToken() 
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to create the verification token",
			err,
		)
		return
	}

	

	err = h.emailVerificationRepo.Create(
		c.Request.Context(),
		userID,
		validateTokenHash,
		time.Now().UTC().Add(15 * time.Minute),
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to store the verification token",
			err,
		)
		return
	}



	// 7. Send email with
	payload := services.SendEmailRequest{
		Receiver: req.Email,
		Subject:  "Validating email",
		Body:     fmt.Sprintf("this is the verification link \n http://localhost:8070/api/v1/auth/email/email-verify?token=%s", validateToken),
	}

	if err = h.emailService.SendEmail(c.Request.Context(), payload); err != nil {
		log.Printf("failed to send validation email: %v", err)
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to send validation email",
			err,
		)
		return
	}

	// 6. Return success
	log.Printf("Registration successful the user")
	responses.Success(
		c,
		http.StatusCreated,
		"Registration successful",
		gin.H{
			"user_id": newUser.ID,
			"email":   newUser.Email,
			"status":  newUser.Status,
		},
	)
}


// Login handles user login requests. It validates the input, checks the user's credentials,
// generates access and refresh tokens, creates a new session, and returns the tokens to the client.
// It also checks the user's account status and returns appropriate error messages for invalid credentials or inactive accounts.
func (h *AuthHandler) Login(c *gin.Context) {
	var req requests.LoginRequest
	now := time.Now().UTC()

	// 1. bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusBadRequest,
			"Invalid login details",
			err,
		)
		return
	}

	// 2. normalize user input
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// 3. find user by email
	user, err := h.userRepo.FindByEmail(c, req.Email)
	if err != nil {
		log.Printf(err.Error())
		if errors.Is(err, exceptions.ErrUserNotFound) {
			responses.Error(
				c,
				http.StatusUnauthorized,
				"Invalid email or password",
				err,
			)
			return
		}
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete login",
			err,
		)
		return
	}

	// 4. validate password
	isValid := validators.CheckPasswordHash(req.Password, user.PasswordHash)
	if !isValid {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid email or password",
			err,
		)
		return
	}

	// 5. check account status
	if user.Status != "active" {
		responses.Error(
			c,
			http.StatusForbidden,
			"Your account is not active",
			err,
		)
		return
	}

	// 6. generate access token
	accessToken, err := validators.GenerateToken(
		user.ID.String(),
		user.Role,
		user.Groups,
		h.privateKey,
		h.issuer,
		h.accessExpiry,
	)
	if err != nil {
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete login",
			err,
		)
		return
	}

	// 7. generate refresh token
	sessionID := uuid.New()

	refreshToken, err := validators.GenerateRefreshToken(
		sessionID.String(),
		user.ID.String(),
		h.issuer,
		h.refreshExpiry,
	)
	if err != nil {
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete login",
			err,
		)
		return
	}

	var userAgent *string
	if ua := strings.TrimSpace(c.GetHeader("User-Agent")); ua != "" {
		userAgent = &ua
	}

	var ipAddress *net.IP
	if parsedIP := net.ParseIP(c.ClientIP()); parsedIP != nil {
		ipAddress = &parsedIP
	}

	newSession := &models.RefreshToken{
		ID:        sessionID,
		UserID:    user.ID,
		FamilyID:  uuid.New(),
		TokenHash: validators.HashRefreshToken(refreshToken),
		ExpiresAt: now.Add(h.refreshExpiry),
		RevokedAt: nil,
		UserAgent: userAgent,
		IPAddress: ipAddress,
		CreatedAt: now,
	}

	if err := h.sessionRepo.Create(c.Request.Context(), newSession); err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to create session",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusCreated,
		"Login successful",
		gin.H{
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
				"role":  user.Role,
			},
			"tokens": gin.H{
				"access_token":  accessToken,
				"refresh_token": refreshToken,
				"token_type":    "Bearer",
				"expires_in":    int(h.accessExpiry.Seconds()),
			},
		},
	)
}

// RefreshToken handles the refresh token rotation process. 
// It validates the provided refresh token, checks its status, 
// generates a new refresh token and access token, and returns them to the client. 
// It also revokes the old refresh token session to ensure security.
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	ctx := c.Request.Context()
	var req requests.RefreshTokenRequest
	now := time.Now().UTC()
	fmt.Println(len(req.RefreshToken))

	// 1. bind json
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Refresh token is required",
			err,
		)
		return
	}

	// 2.validate refresh token
	claims, err := validators.ValidateRefreshToken(
		req.RefreshToken,
		h.issuer,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid or expired refresh token",
			err,
		)
		return
	}

	// 3. find refresh token session
	session, err := h.sessionRepo.FindByID(
		ctx,
		claims.ID,
	)
	if err != nil {
		fmt.Printf("claims: id: %v", claims.ID)
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			err,
		)
		return
	}

	// 4. verify refresh token hash
	if !validators.VerifyRefreshTokenHash(
		req.RefreshToken,
		session.TokenHash,
	) {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			nil,
		)
		return
	}

	// 5. check session status
	if session.RevokedAt != nil || time.Now().After(session.ExpiresAt) {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Refresh token has expired or been revoked",
			nil,
		)
		return
	}

	// 6. find userRepo
	user, err := h.userRepo.FindByID(
		c.Request.Context(),
		session.UserID.String(),
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			err,
		)
		return
	}

	// 7. check account status
	if user.Status != "active" {
		responses.Error(
			c,
			http.StatusForbidden,
			"Account is not active",
			nil,
		)
		return
	}

	// 8. generate new session id
	newSessionID := uuid.New()

	// 9. Generate new refresh token
	newRefreshToken, err := validators.GenerateRefreshToken(
		newSessionID.String(),
		user.ID.String(),
		h.issuer,
		h.accessExpiry,
	)
	if err != nil {
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to refresh token",
			err,
		)
		return
	}

	// 10. Hash new refresh token
	newTokenHash := validators.HashRefreshToken(
		newRefreshToken,
	)

	// 11. build rotated session record
	newSession := &models.RefreshToken{
		ID:        newSessionID,
		UserID:    session.UserID,
		FamilyID:  session.FamilyID, // Important!
		TokenHash: newTokenHash,
		ExpiresAt: now.Add(h.refreshExpiry),
		UserAgent: session.UserAgent,
		IPAddress: session.IPAddress,
		CreatedAt: now,
	}

	// 12. automatically rotate old session
	err = h.sessionRepo.Rotate(
		ctx,
		session.ID.String(),
		newSession,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Refresh token rotation failed",
			err,
		)
		return
	}

	accessToken, err := validators.GenerateToken(
		user.ID.String(),
		user.Role,
		user.Groups,
		h.privateKey,
		h.issuer,
		h.accessExpiry,
	)
	if err != nil {
		// Rotation has already committed.
		// Do not attempt to reuse the old refresh token.
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Session refreshed, but access token generation failed",
			err,
		)
		return
	}

	// 14. Return new tokens
	responses.Success(
		c,
		http.StatusOK,
		"Successfully refreshed",
		gin.H{
			"access_token":  accessToken,
			"refresh_token": newRefreshToken,
			"token_type":    "Bearer",
		},
	)
}


// Logout handles user logout requests. 
// It validates the provided refresh token, verifies its ownership, and revokes the associated session to log the user out.
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx := c.Request.Context()

	var req requests.LogoutRequest

	// 1. bind request
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Refresh token is required",
			err,
		)
		return
	}

	// 2. Validate refresh JWT
	claims, err := validators.ValidateRefreshToken(
		req.RefreshToken,
		h.issuer,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			err,
		)
		return
	}

	// 3. Find session
	session, err := h.sessionRepo.FindByID(
		ctx,
		claims.ID,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			err,
		)
		return
	}

	// 4. Verify token hash
	if !validators.VerifyRefreshTokenHash(
		req.RefreshToken,
		session.TokenHash,
	) {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			nil,
		)
		return
	}

	// 5. verify session ownership
	if claims.Subject != session.UserID.String() {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Invalid refresh token",
			nil,
		)
		return
	}

	// 6. Revoke session
	err = h.sessionRepo.Revoke(
		ctx,
		session.ID.String(),
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to logout",
			err,
		)
		return
	}

	// 7. Return response
	responses.Success(
		c,
		http.StatusOK,
		"Successfully logged out",
		nil,
	)
}

// LogoutAll handles requests to log out from all devices.
func (h *AuthHandler) LogoutAll(c *gin.Context) {
	// Get authenticated user ID from your access-token middleware.
	userID := c.GetString("user_id")

	if userID == "" {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)
		return
	}

	err := h.sessionRepo.RevokeAllByUserID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to logout from all devices",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"Successfully logged out from all devices",
		nil,
	)
}

// VerifyEmail handles email verification requests.
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	/*
	var req requests.VerifyEmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Verification token is required",
			err,
		)
		return
	}
	*/

	t := c.Query("token")
	token := strings.TrimSpace(t)
	if token == "" || len(token) > 256 {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Invalid verification token",
			nil,
		)
		return
	}

	// Hash the submitted token.
	tokenHash := sha256.Sum256([]byte(token))

	//
	err := h.emailVerificationRepo.ConsumeAndVerify(
		c.Request.Context(),
		tokenHash[:],
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			responses.Error(
				c,
				http.StatusBadRequest,
				"Verification token is invalid, expired, or already used",
				err,
			)
			return
		}
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to verify email",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"Email verified successfully",
		nil,
	)

}

// ResendVerificationEmail handles requests to resend email verification emails.
func (h *AuthHandler) ResendVerificationEmail(c *gin.Context) {
	var req requests.ResendVerificationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"A valid email address is required",
			err,
		)
		return
	}

	ctx := c.Request.Context()

	//
	user, err := h.userRepo.FindByEmail(ctx, req.Email)

	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"error while resending validation email",
			err,
		)
		return
	}

	if user.EmailVerified {
		responses.Error(
			c,
			http.StatusForbidden,
			"email already verified",
			nil,
		)
	}

	_, tokenHash, err := validators.GenerateVerificationToken()
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to generate verification token",
			err,
		)
		return
	}

	// Token expires after 15 minutes.
	expiresAt := time.Now().UTC().Add(15 * time.Minute)

	err = h.emailVerificationRepo.Create(
		ctx,
		user.ID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to create verification request",
			err,
		)
		return
	}

	payload := services.SendEmailRequest{
		Receiver: "",
		Subject:  "",
		Body:     "",
	}

	err = h.emailService.SendEmail(ctx, payload)
	if err != nil {
		_ = h.emailVerificationRepo.DeleteByTokenHash(
			ctx,
			tokenHash,
		)
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to resend email verification",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"verification email will be sent again",
		nil,
	)

}

// ForgotPassword handles requests to initiate the password reset process.
// TODO - implement it
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req requests.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	// 1. Find user by email.
	// 2. Generate reset token.
	// 3. Hash token.
	// 4. Save token hash and expiry in database.
	// 5. Send reset link through email.

	responses.Success(
		c,
		http.StatusOK,
		"If the account exists, a password reset link will be sent.",
		nil,
	)
}

// ResetPassword handles requests to reset a user's password using a valid reset token.
// TODO - implement it
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req requests.ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	// 1. Hash the reset token.
	// 2. Find the token record.
	// 3. Validate expiry and usage.
	// 4. Hash the new password using bcrypt.
	// 5. Update user's password.
	// 6. Mark reset token as used.
	// 7. Revoke all user's refresh sessions.

	responses.Success(
		c,
		http.StatusOK,
		"Password has been reset successfully",
		nil,
	)
}

// ChangePassword handles requests to change a user's password while they are logged in.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req requests.ChangePasswordRequest
	ctx := c.Request.Context()

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	userID := c.GetString("user_id")

	if userID == "" {
		responses.Error(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// 1. Find user by ID.
	user, err := h.userRepo.FindByID(ctx, userID)
	if err != nil {
		responses.Error(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// 2. Compare current password with stored hash.
	valid := validators.CheckPasswordHash(req.CurrentPassword, user.PasswordHash)
	if !valid {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"current password is invalid",
			nil,
		)
		return
	}

	// 3. Hash new password.
	newHashedPassword, err := validators.HashPassword(req.NewPassword)
	if err != nil {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"unable to process the new password",
			err,
		)
		return
	}

	// 4. Update password in database.
	err = h.userRepo.UpdatePassword(ctx, user.ID.String(), newHashedPassword)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to change the password",
			err,
		)
		return
	}

	// 5. Revoke refresh-token sessions.

	// 6. send success responses
	responses.Success(
		c,
		http.StatusOK,
		"Password changed successfully",
		nil,
	)
}

// ApproveUser handles requests to approve a user's account.
// It updates the user's status and other details in the database.
// This method is used by administrators to approve a user's account and set their associated details.
func (h *AuthHandler) ApproveUser(c *gin.Context) {
	var req requests.ApproveUserRequest
	ctx := c.Request.Context()

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	email := req.Email

	if email == "" {
		responses.Error(c, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	// 1. Find user by ID.
	_, err := h.userRepo.FindByEmail(ctx, email)
	if err != nil {
		responses.Error(c, http.StatusNotFound, "No user with give email.", err)
		return
	}

	// 2. update the user
	err = h.userRepo.ApproveUser(
		c.Request.Context(),
		req.Email, req.Status, req.Groups, req.Organization, req.Title, req.Location,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusNotFound,
			"failed to approve user",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"user approval successful",
		nil,
	)
}
