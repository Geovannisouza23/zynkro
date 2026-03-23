package services

type TokenManager interface {
	GenerateToken(userID, email, name, company string) (string, error)
	ParseToken(tokenString string) (*AuthClaims, error)
}

type AuthClaims struct {
	UserID  string
	Email   string
	Name    string
	Company string
}
