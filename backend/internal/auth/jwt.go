package auth

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
	"fmt"
)

type Claims struct {
    jwt.RegisteredClaims
}

// issue new token
func GenerateToken(secret string, ttlHours int) (string, error) {
	time_now := time.Now()
    claims := Claims{
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time_now.Add(time.Duration(ttlHours) * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time_now),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func ParseToken(tokenString, secret string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(
        tokenString,
        &Claims{},
        func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
            }
            return []byte(secret), nil
        },
    )
    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok {
        return nil, fmt.Errorf("unexpected claims type: %T", token.Claims)
    }
    return claims, nil
}