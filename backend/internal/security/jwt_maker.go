package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type UserClaims struct {
	UserID string
	Email  string
	jwt.RegisteredClaims
}

type Maker struct {
	secret []byte
	issuer string
}

func NewJWTMaker(secret []byte, issuer string) (*Maker, error) {
	if len(secret) <= 32 {
		return nil, fmt.Errorf("secret must be atleast 32 bytes")
	}
	return &Maker{secret: secret, issuer: issuer}, nil
}

func (m *Maker) Create(userID string, email string, ttl time.Duration) (string, *UserClaims, error) {
	now := time.Now()
	claims := &UserClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	return signed, claims, err
}
