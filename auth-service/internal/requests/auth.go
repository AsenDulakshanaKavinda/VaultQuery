package requests

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type RefreshTokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
