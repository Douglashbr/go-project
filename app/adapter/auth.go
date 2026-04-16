package adapter

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenResponse struct {
	Token      string
	Expiration time.Time
}

type Claims struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func Roles() []string {
	return []string{"ADMIN", "USER"}
}

var mySigningKey = []byte("AllYourBase")

func CreateToken(id string, role string) (*jwt.Token, error) {
	// Create claims with multiple fields populated
	claims := Claims{
		id,
		role,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "test",
			Subject:   "somebody",
			ID:        id,
			Audience:  []string{"somebody_else"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token, nil
}

func CreateHash(token *jwt.Token) (string, error) {
	ss, err := token.SignedString(mySigningKey)
	if err != nil {
		return ss, err
	}

	return ss, nil
}

func GetClaimFromToken(token *jwt.Token) Claims {
	claims, ok := token.Claims.(*Claims)
	if ok && token.Valid {
		return *claims
	}

	return Claims{}
}

func IsValidToken(hash string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(hash, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return mySigningKey, nil
	})
	if err != nil {
		return token, err
	}

	return token, nil
}
