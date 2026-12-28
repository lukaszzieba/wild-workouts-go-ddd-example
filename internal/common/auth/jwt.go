package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pkg/errors"
)

const tokenTTL = time.Hour * 24

type claims struct {
	jwt.RegisteredClaims

	Email string `json:"email"`
	Role  string `json:"role"`
	Name  string `json:"name"`
}

// JWT signs and verifies tokens with a secret shared by all services.
type JWT struct {
	secret []byte
}

func NewJWT(secret string) (JWT, error) {
	if secret == "" {
		return JWT{}, errors.New("empty JWT secret")
	}

	return JWT{secret: []byte(secret)}, nil
}

func (j JWT) Sign(user User) (string, error) {
	now := time.Now()

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.UUID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
		Email: user.Email,
		Role:  user.Role,
		Name:  user.DisplayName,
	}).SignedString(j.secret)
}

func (j JWT) Verify(token string) (User, error) {
	var c claims

	_, err := jwt.ParseWithClaims(
		token,
		&c,
		func(*jwt.Token) (interface{}, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return User{}, err
	}

	return User{
		UUID:        c.Subject,
		Email:       c.Email,
		Role:        c.Role,
		DisplayName: c.Name,
	}, nil
}
