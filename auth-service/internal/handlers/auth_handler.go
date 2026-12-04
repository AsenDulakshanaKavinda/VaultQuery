package handlers

import "github.com/gin-gonic/gin"

type AuthHandler struct {
    authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
    return &AuthHandler{
        authService: authService,
    }
}

func (h *AuthHandler) Register(c *gin.Context) {}
func (h *AuthHandler) Login(c *gin.Context) {}
func (h *AuthHandler) RefreshToken(c *gin.Context) {}
func (h *AuthHandler) Logout(c *gin.Context) {}
func (h *AuthHandler) LogoutAll(c *gin.Context) {}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {}
func (h *AuthHandler) ResendVerificationEmail(c *gin.Context) {}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {}
func (h *AuthHandler) ResetPassword(c *gin.Context) {}
func (h *AuthHandler) ChangePassword(c *gin.Context) {}