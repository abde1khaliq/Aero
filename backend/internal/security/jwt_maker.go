package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/abde1khaliq/aero/internal/types"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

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

func (m *Maker) Create(userID string, email string, ttl time.Duration) (string, *types.UserClaims, error) {
	now := time.Now()
	claims := &types.UserClaims{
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

func (m *Maker) Verify(tokenStr string) (*types.UserClaims, error) {
	claims := &types.UserClaims{}

	_, err := jwt.ParseWithClaims(
		tokenStr, claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("expired token")
		}
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
