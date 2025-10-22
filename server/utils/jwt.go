package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type claim struct {
	UserName string
	Id       string
	jwt.RegisteredClaims
}

func GenerateToken(Id string, username string) (string, error) {
	expirationTime := time.Now().Add(time.Hour * 24)
	jwtKey := os.Getenv("JWT_KEY")
	fmt.Println("JWT-KEY: ", jwtKey)

	claims := &claim{
		UserName: username,
		Id:       Id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
