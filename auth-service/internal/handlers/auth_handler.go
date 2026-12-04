package handlers

import (
	"auth_service/internal/exceptions"
	"auth_service/internal/models"
	"auth_service/internal/repositories"
	"auth_service/internal/requests"
	"auth_service/internal/responses"
	"errors"
	"strings"

	"auth_service/internal/validators"
	"net/http"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userRepo *repositories.UserRepository
}

func NewAuthHandler(userRepo *repositories.UserRepository) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req requests.RegisterRequest

	// 1. bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Invalid registration details",
		)
		return
	}

	// 2. normalize user input
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Name == "" {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Name is required",
		)
	}

	if len([]byte(req.Password)) > 72 {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Password must not exceed 72 bytes",
		)
		return
	}

	// 3. hash password
	hashedPassword, err := validators.HashPassword(req.Password)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to process registration",
		)
		return
	}

	// 4. create user model
	newUser := &models.User{
		ID:              uuid.New(),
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
			responses.Error(
				c,
				http.StatusConflict,
				"An account with this email already exists",
			)
			return
		}

		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete registration",
		)
		return
	}

	// 6. Return success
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

func (h *AuthHandler) Login(c *gin.Context) {
	var req requests.LoginRequest

	// 1. bind and validate JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Invalid login details",
		)
		return
	}

	// 2. normalize user input
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if len([]byte(req.Password)) > 72 {
		responses.Error(
			c,
			http.StatusBadRequest,
			"Password must not exceed 72 bytes",
		)
		return
	}

	// 3. validate password
	user, err := h.userRepo.FindByEmail(c, req.Email)
	if err != nil {
		if errors.Is(err, exceptions.ErrUserNotFound) {
			responses.Error(
				c,
				http.StatusNotFound,
				"User not found",
			)
		}
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Unable to complete login",
		)
		return
	}

	isValid := validators.CheckPasswordHash(req.Password, user.PasswordHash)
	if !isValid {
		responses.Error(
			c,
			http.StatusUnauthorized,
			"Unable to login, check email and password",
		)
		return
	}

	responses.Success(
		c,
		http.StatusCreated,
		"Login successful",
		gin.H{
			"user_id": user.ID,
		},
	)

}
func (h *AuthHandler) RefreshToken(c *gin.Context) {}
func (h *AuthHandler) Logout(c *gin.Context)       {}
func (h *AuthHandler) LogoutAll(c *gin.Context)    {}

func (h *AuthHandler) VerifyEmail(c *gin.Context)             {}
func (h *AuthHandler) ResendVerificationEmail(c *gin.Context) {}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {}
func (h *AuthHandler) ResetPassword(c *gin.Context)  {}
func (h *AuthHandler) ChangePassword(c *gin.Context) {}
