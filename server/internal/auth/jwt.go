package auth

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"vehicle-repair-server/internal/models"
)

var SecretKey = []byte(os.Getenv("JWT_SECRET"))

func GenerateToken(user *models.User) (string, error) {
	if len(SecretKey) == 0 {
		SecretKey = []byte("supersecretkey") // Fallback
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"username": user.Username,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 24 hours
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(SecretKey)
}

func ValidateToken(tokenString string) (*jwt.Token, error) {
	if len(SecretKey) == 0 {
		SecretKey = []byte("supersecretkey")
	}

	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return SecretKey, nil
	})
}
