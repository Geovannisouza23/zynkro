package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"zynkro-backend/internal/application/services"
)

type JWTTokenManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

func NewJWTTokenManager(secret, issuer string, ttl time.Duration) *JWTTokenManager {
	return &JWTTokenManager{secret: []byte(secret), issuer: issuer, ttl: ttl}
}

func (m *JWTTokenManager) GenerateToken(userID, email, name, company string) (string, error) {
	claims := jwt.MapClaims{
		"sub":     userID,
		"email":   email,
		"name":    name,
		"company": company,
		"iss":     m.issuer,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(m.ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTTokenManager) ParseToken(tokenString string) (*services.AuthClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	get := func(key string) (string, error) {
		value, exists := claims[key]
		if !exists {
			return "", fmt.Errorf("missing claim: %s", key)
		}
		asString, ok := value.(string)
		if !ok {
			return "", fmt.Errorf("invalid claim type: %s", key)
		}
		return asString, nil
	}

	userID, err := get("sub")
	if err != nil {
		return nil, err
	}
	email, err := get("email")
	if err != nil {
		return nil, err
	}
	name, err := get("name")
	if err != nil {
		return nil, err
	}
	company, err := get("company")
	if err != nil {
		return nil, err
	}

	return &services.AuthClaims{UserID: userID, Email: email, Name: name, Company: company}, nil
}
