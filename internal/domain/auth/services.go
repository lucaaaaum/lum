package auth

type TokenService interface {
	GenerateToken(userId string) (string, error)
	GetUserIdFromToken(token string) (string, error)
}
