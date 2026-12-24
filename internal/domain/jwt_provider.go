package domain

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

type jwtClaims struct {
	UserID    string `json:"uuid"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

type JwtProvider struct {
	secretKey  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJwtProvider() *JwtProvider {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "super-secret-dev-key-change-me"
	}
	return &JwtProvider{
		secretKey:  []byte(secret),
		accessTTL:  15 * time.Minute,
		refreshTTL: 7 * 24 * time.Hour,
	}
}

func (p *JwtProvider) GenerateAccessToken(user User) (string, error) {
	return p.GenerateToken(user.ID, tokenTypeAccess, p.accessTTL)
}

func (p *JwtProvider) GenerateRefreshToken(user User) (string, error) {
	return p.GenerateToken(user.ID, tokenTypeRefresh, p.refreshTTL)
}

func (p *JwtProvider) ValidateAccessToken(tokenStr string) (bool, error) {
	claims, err := p.parseClaims(tokenStr)
	if err != nil {
		return false, err
	}
	if claims.TokenType != tokenTypeAccess {
		return false, fmt.Errorf("%w: expected access token", ErrInvalidToken)
	}
	return true, nil
}

func (p *JwtProvider) ValidateRefreshToken(tokenStr string) (bool, error) {
	claims, err := p.parseClaims(tokenStr)
	if err != nil {
		return false, err
	}
	if claims.TokenType != tokenTypeRefresh {
		return false, fmt.Errorf("%w: expected refresh token", ErrInvalidToken)
	}
	return true, nil
}

func (p *JwtProvider) GetUUIDFromToken(tokenStr string) (string, error) {
	claims, err := p.parseClaims(tokenStr)
	if err != nil {
		return "", err
	}
	if claims.UserID == "" {
		return "", fmt.Errorf("$w: empty uuid in claims", ErrInvalidToken)
	}
	return claims.UserID, nil
}

func (p *JwtProvider) GenerateToken(userID, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwtClaims{
		UserID:    userID,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.secretKey)
}

func (p *JwtProvider) parseClaims(tokenStr string) (*jwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return p.secretKey, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	claims, ok := token.Claims.(*jwtClaims)
	if !ok {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
