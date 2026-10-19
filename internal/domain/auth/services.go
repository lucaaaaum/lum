package auth

type TokenService interface {
	GenerateToken(userID string) (string, error)
	GetUserIDFromToken(token string) (string, error)
}
