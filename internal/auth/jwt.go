package auth

import (
	"fmt"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims	
}

func GenerateAccessToken(userID string, username string, secret string, expiry time.Duration) (string, error) {
	claims := &Claims{
		UserID: userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(token string, secret string) (*Claims, error) {
	claims := &Claims{}
	tokenClaims, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"]) 
		}

		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !tokenClaims.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil 
}