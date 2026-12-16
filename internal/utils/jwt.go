package utils

import (
	"time"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/auth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

func GenerateToken(user *models.User) (string, error) {

	claims := auth.JWTClaims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   user.Role,

		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(viper.GetString("JWT_SECRET")))
}