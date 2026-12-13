package handlers

import (
	"log"
	"net/http"
	"strconv"

	"auth_service/internal/models"
	"auth_service/internal/repositories"
	"auth_service/internal/requests"
	"auth_service/internal/responses"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	userRepo *repositories.UserRepository
}

func NewUserHandler(
	userRepo *repositories.UserRepository,
) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
	}
}

// GetMe retrieves the currently authenticated user.
func (h *UserHandler) GetMe(c *gin.Context) {
	userID := c.GetString("user_id")

	if userID == "" {
		responses.Error(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	user, err := h.userRepo.FindByID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		responses.Error(c, http.StatusNotFound, "User not found", err)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"User retrieved successfully",
		userResponse(user),
	)
}

// UpdateMe updates the current user's profile.
func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID := c.GetString("user_id")

	if userID == "" {
		responses.Error(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req requests.UpdateProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	user, err := h.userRepo.FindByID(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		responses.Error(c, http.StatusNotFound, "User not found", err)
		return
	}

	// Update only permitted profile fields.
	applyProfileUpdate(user, req)

	user, err = h.userRepo.Update(
		c.Request.Context(),
		user,
	)

	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to update profile",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"Profile updated successfully",
		userResponse(user),
	)
}

// DeleteMe deletes the current user's account.
func (h *UserHandler) DeleteMe(c *gin.Context) {
	userID := c.GetString("user_id")

	if userID == "" {
		responses.Error(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	err := h.userRepo.Delete(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to delete account",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"Account deleted successfully",
		nil,
	)
}

// GetUserByID retrieves a user by UUID.
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	user, err := h.userRepo.FindByID(
		c.Request.Context(),
		id,
	)
	if err != nil {
		responses.Error(c, http.StatusNotFound, "User not found", err)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"User retrieved successfully",
		userResponse(user),
	)
}

// ListUsers retrieves users with pagination.
func (h *UserHandler) ListUsers(c *gin.Context) {
	limit := 20
	offset := 0

	var err error

	if value := c.Query("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			responses.Error(c, http.StatusBadRequest, "Invalid limit", err)
			return
		}
	}

	if value := c.Query("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			responses.Error(c, http.StatusBadRequest, "Invalid offset", err)
			return
		}
	}

	users, err := h.userRepo.ListUsers(
		c.Request.Context(),
		limit,
		offset,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to retrieve users",
			err,
		)
		return
	}

	result := make([]gin.H, 0, len(users))

	for _, user := range users {
		result = append(result, userResponse(user))
	}

	responses.Success(
		c,
		http.StatusOK,
		"Users retrieved successfully",
		gin.H{
			"users":  result,
			"limit":  limit,
			"offset": offset,
		},
	)
}

// UpdateUser updates another user's profile.
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req requests.UpdateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	user, err := h.userRepo.FindByID(
		c.Request.Context(),
		id,
	)
	if err != nil {
		responses.Error(c, http.StatusNotFound, "User not found", err)
		return
	}

	applyProfileUpdate(
		user,
		requests.UpdateProfileRequest{
			Name:         req.Name,
			Organization: req.Organization,
			Title:        req.Title,
			Location:     req.Location,
		},
	)

	if req.Role != nil {
		user.Role = *req.Role
	}

	user, err = h.userRepo.Update(
		c.Request.Context(),
		user,
	)

	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to update profile",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"User updated successfully",
		userResponse(user),
	)
}

// UpdateUserStatus activates, disables, or changes pending status.
func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req requests.UpdateUserStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid status", err)
		return
	}

	err := h.userRepo.UpdateStatus(
		c.Request.Context(),
		id,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to update user status",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"User status updated successfully",
		gin.H{
			"user_id": id,
			"status":  req.Status,
		},
	)
}

// DeleteUser deletes another user's account.
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if _, err := uuid.Parse(id); err != nil {
		responses.Error(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	err := h.userRepo.Delete(
		c.Request.Context(),
		id,
	)
	if err != nil {
		responses.Error(
			c,
			http.StatusInternalServerError,
			"Failed to delete user",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"User deleted successfully",
		nil,
	)
}

// applyProfileUpdate updates only fields provided by the client.
func applyProfileUpdate(
	user *models.User,
	req requests.UpdateProfileRequest,
) {
	if req.Name != nil {
		user.Name = *req.Name
	}

	if req.Organization != nil {
		user.Organization = *req.Organization
	}

	if req.Title != nil {
		user.Title = req.Title
	}

	if req.Location != nil {
		user.Location = req.Location
	}
}

func (h *UserHandler) ValidateUser(c *gin.Context) {
	ctx := c.Request.Context()

	// 1. find the user id
	id := c.Query("id")

	// 2. fined user record from the db
	_, err := h.userRepo.FindByID(
		c.Request.Context(),
		id,
	)
	if err != nil {
		log.Printf(err.Error())
		responses.Error(c, http.StatusNotFound, "User not found", err)
		return
	}

	err = h.userRepo.UpdateEmailVerified(ctx, id)
	if err != nil {
		log.Printf(err.Error())
		responses.Error(
			c,
			http.StatusInternalServerError,
			"failed to update user validation",
			err,
		)
		return
	}

	responses.Success(
		c,
		http.StatusOK,
		"user validation is completed",
		nil,
	)
}

// userResponse prevents sensitive database fields from being returned.
func userResponse(user *models.User) gin.H {
	return gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"name":         user.Name,
		"status":       user.Status,
		"role":         user.Role,
		"organization": user.Organization,
		"title":        user.Title,
		"location":     user.Location,
		"created_at":   user.CreatedAt,
		"updated_at":   user.UpdatedAt,
	}
}
