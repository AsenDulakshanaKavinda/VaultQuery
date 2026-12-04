package handlers

import "github.com/gin-gonic/gin"

type UserHandler struct {
    userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}

func (h *UserHandler) GetMe(c *gin.Context) {}
func (h *UserHandler) UpdateMe(c *gin.Context) {}
func (h *UserHandler) DeleteMe(c *gin.Context) {}

func (h *UserHandler) GetUserByID(c *gin.Context) {}
func (h *UserHandler) ListUsers(c *gin.Context) {}
func (h *UserHandler) UpdateUser(c *gin.Context) {}
func (h *UserHandler) UpdateUserStatus(c *gin.Context) {}
func (h *UserHandler) DeleteUser(c *gin.Context) {}