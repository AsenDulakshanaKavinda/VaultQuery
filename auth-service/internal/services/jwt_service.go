package services



type JWTService interface {
    GenerateAccessToken(user *domain.User) (string, error)
    ValidateAccessToken(token string) (*domain.Claims, error)
}