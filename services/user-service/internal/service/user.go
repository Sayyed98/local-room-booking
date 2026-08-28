package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/local-room-booking/user-service/internal/auth"
	"github.com/local-room-booking/user-service/internal/domain"
	"github.com/local-room-booking/user-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken          = errors.New("email is already registered")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

type Tokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type UserService struct {
	repository repository.UserRepository
	auth       *auth.Manager
}

func NewUserService(repository repository.UserRepository, auth *auth.Manager) *UserService {
	return &UserService{repository: repository, auth: auth}
}

func (s *UserService) Register(ctx context.Context, input domain.Credentials) (*domain.User, error) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	role := input.RequestedRole
	if role == "" {
		role = "customer"
	}

	_, _, err := s.repository.FindByEmail(ctx, input.Email)
	if err == nil {
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check email: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	return s.repository.Create(ctx, input, string(passwordHash), role)
}

func (s *UserService) Login(ctx context.Context, email, password string) (*Tokens, error) {
	user, passwordHash, err := s.repository.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find login user: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	return s.createTokens(ctx, user)
}

func (s *UserService) Refresh(ctx context.Context, rawRefreshToken string) (*Tokens, error) {
	tokenHash := auth.HashToken(rawRefreshToken)
	refreshToken, err := s.repository.FindRefreshToken(ctx, tokenHash)
	if err != nil || refreshToken.RevokedAt != nil || !refreshToken.ExpiresAt.After(time.Now()) {
		return nil, ErrInvalidRefreshToken
	}

	if err := s.repository.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return nil, fmt.Errorf("revoke refresh token: %w", err)
	}
	user, err := s.repository.FindByID(ctx, refreshToken.UserID)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	return s.createTokens(ctx, user)
}

func (s *UserService) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return ErrInvalidRefreshToken
	}
	return s.repository.RevokeRefreshToken(ctx, auth.HashToken(rawRefreshToken))
}

func (s *UserService) Profile(ctx context.Context, userID string) (*domain.User, error) {
	return s.repository.FindByID(ctx, userID)
}

func (s *UserService) createTokens(ctx context.Context, user *domain.User) (*Tokens, error) {
	accessToken, err := s.auth.CreateAccessToken(user.ID, user.Email, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("create access token: %w", err)
	}
	refreshToken, expiresAt, err := auth.NewRefreshToken()
	if err != nil {
		return nil, err
	}
	if err := s.repository.StoreRefreshToken(ctx, user.ID, auth.HashToken(refreshToken), expiresAt); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &Tokens{AccessToken: accessToken, RefreshToken: refreshToken, ExpiresAt: expiresAt}, nil
}
