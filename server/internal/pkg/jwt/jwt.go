package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenType    = errors.New("invalid token type")
)

type Claims struct {
	UserID       string `json:"userId"`
	Role         string `json:"role"`
	Type         string `json:"type"`
	TokenVersion uint   `json:"tokenVersion"`
	jwtv5.RegisteredClaims
}

type Manager struct {
	secret        []byte
	expire        time.Duration
	refreshExpire time.Duration
}

func NewManager(secret string, expire, refreshExpire time.Duration) *Manager {
	return &Manager{secret: []byte(secret), expire: expire, refreshExpire: refreshExpire}
}

func (m *Manager) Generate(userID, role string, tokenVersion uint) (string, error) {
	return m.generate(userID, role, tokenVersion, "access", m.expire)
}

func (m *Manager) GenerateRefresh(userID, role string, tokenVersion uint) (string, error) {
	return m.generate(userID, role, tokenVersion, "refresh", m.refreshExpire)
}

func (m *Manager) generate(userID, role string, tokenVersion uint, tokenType string, expire time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:       userID,
		Role:         role,
		Type:         tokenType,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    "ai-chat-server",
			Subject:   userID,
			IssuedAt:  jwtv5.NewNumericDate(now),
			NotBefore: jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(expire)),
		},
	}
	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

func (m *Manager) ParseAccess(tokenString string) (*Claims, error) {
	claims, err := m.parse(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Type != "access" {
		return nil, ErrTokenType
	}
	return claims, nil
}

func (m *Manager) parse(tokenString string) (*Claims, error) {
	var claims Claims
	token, err := jwtv5.ParseWithClaims(tokenString, &claims, func(token *jwtv5.Token) (any, error) {
		if token.Method != jwtv5.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return m.secret, nil
	}, jwtv5.WithIssuer("ai-chat-server"), jwtv5.WithValidMethods([]string{jwtv5.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid || claims.UserID == "" {
		return nil, ErrInvalidToken
	}
	return &claims, nil
}
