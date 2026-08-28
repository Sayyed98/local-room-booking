package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/local-room-booking/user-service/internal/domain"
)

var ErrNotFound = errors.New("not found")

type RefreshToken struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type UserRepository interface {
	Create(context.Context, domain.Credentials, string, string) (*domain.User, error)
	FindByEmail(context.Context, string) (*domain.User, string, error)
	FindByID(context.Context, string) (*domain.User, error)
	StoreRefreshToken(context.Context, string, string, time.Time) error
	FindRefreshToken(context.Context, string) (*RefreshToken, error)
	RevokeRefreshToken(context.Context, string) error
}

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) Create(ctx context.Context, input domain.Credentials, passwordHash, role string) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin user transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	user := &domain.User{ID: uuid.NewString(), Email: input.Email, FirstName: input.FirstName, LastName: input.LastName, Phone: input.Phone, Roles: []string{role}}
	err = tx.QueryRow(ctx, `INSERT INTO users (id, email, password_hash, first_name, last_name, phone)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`, user.ID, user.Email, passwordHash, user.FirstName, user.LastName, user.Phone).Scan(&user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	_, err = tx.Exec(ctx, `INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2`, user.ID, role)
	if err != nil {
		return nil, fmt.Errorf("assign role: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit user transaction: %w", err)
	}

	return user, nil
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, string, error) {
	return r.findUser(ctx, `WHERE u.email = $1`, email)
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	user, _, err := r.findUser(ctx, `WHERE u.id = $1`, id)
	return user, err
}

func (r *PostgresUserRepository) findUser(ctx context.Context, where string, argument string) (*domain.User, string, error) {
	query := `SELECT u.id, u.email, u.password_hash, u.first_name, u.last_name, u.phone, u.created_at,
		COALESCE(array_agg(r.name) FILTER (WHERE r.name IS NOT NULL), '{}')
		FROM users u LEFT JOIN user_roles ur ON ur.user_id = u.id LEFT JOIN roles r ON r.id = ur.role_id ` + where +
		` GROUP BY u.id, u.email, u.password_hash, u.first_name, u.last_name, u.phone, u.created_at`
	user := &domain.User{}
	var passwordHash string
	err := r.pool.QueryRow(ctx, query, argument).Scan(&user.ID, &user.Email, &passwordHash, &user.FirstName, &user.LastName, &user.Phone, &user.CreatedAt, &user.Roles)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("find user: %w", err)
	}
	return user, passwordHash, nil
}

func (r *PostgresUserRepository) StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`, uuid.NewString(), userID, tokenHash, expiresAt)
	return err
}

func (r *PostgresUserRepository) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	token := &RefreshToken{}
	err := r.pool.QueryRow(ctx, `SELECT id, user_id, expires_at, revoked_at FROM refresh_tokens WHERE token_hash = $1`, tokenHash).Scan(&token.ID, &token.UserID, &token.ExpiresAt, &token.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return token, err
}

func (r *PostgresUserRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}
