package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"reservation/domain/valueobject"
	"reservation/pkg/errors"
)

const UserContextKey = "user"

type Claims struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func ExtractUserContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]

		user, err := extractUserFromToken(token)
		if err != nil {
			c.Next()
			return
		}

		c.Set(UserContextKey, user)
		c.Next()
	}
}

func extractUserFromToken(tokenString string) (valueobject.AuthenticatedUser, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-secret-key"
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return valueobject.AuthenticatedUser{}, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return valueobject.NewAuthenticatedUser(claims.UserID, claims.Name, claims.Email)
	}

	return valueobject.AuthenticatedUser{}, errors.Unauthorized.Err()
}

func GetUserFromContext(c *gin.Context) (valueobject.AuthenticatedUser, bool) {
	user, exists := c.Get(UserContextKey)
	if !exists {
		return valueobject.AuthenticatedUser{}, false
	}

	authenticatedUser, ok := user.(valueobject.AuthenticatedUser)
	return authenticatedUser, ok
}
