package auth

import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct { Roles []string `json:"roles"`; jwt.RegisteredClaims }
type Manager struct { secret []byte }
func NewManager(secret string) *Manager { return &Manager{secret: []byte(secret)} }
func (m *Manager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok { return nil, fmt.Errorf("unexpected signing method") }
		return m.secret, nil
	})
	if err != nil || !token.Valid { return nil, fmt.Errorf("invalid access token") }
	return claims, nil
}
