package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func jwtRegisteredClaimsForTest(tm *TokenManager) jwt.RegisteredClaims {
	now := tm.now().UTC()
	return jwt.RegisteredClaims{
		Subject:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Issuer:    tm.issuer,
		Audience:  jwt.ClaimStrings{tm.audience},
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}
}
