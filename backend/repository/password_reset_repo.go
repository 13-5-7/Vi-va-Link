package repository

import (
	"context"
	"errors"
	"time"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrTokenNotFound = errors.New("password reset token not found or expired")

type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Token     string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

type PasswordResetRepository struct {
	pool *pgxpool.Pool
}

func NewPasswordResetRepository(pool *pgxpool.Pool) *PasswordResetRepository {
	return &PasswordResetRepository{pool: pool}
}

// Create 新しいパスワードリセットトークンを作成する
func (r *PasswordResetRepository) Create(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	log.Println("-----repository/password_reset_repo.go Create called")

	_, err := r.pool.Exec(ctx,
		`UPDATE password_reset_tokens SET used_at = NOW()
		 WHERE user_id = $1 AND used_at IS NULL AND expires_at > NOW()`,
		userID,
	)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO password_reset_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)`,
		userID, token, expiresAt,
	)
	return err
}

// FindValidToken 有効なトークンを検索する（未使用・期限内）
func (r *PasswordResetRepository) FindValidToken(ctx context.Context, token string) (*PasswordResetToken, error) {
	log.Println("-----repository/password_reset_repo.go FindValidToken called")

	var t PasswordResetToken
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, token, expires_at, used_at
		 FROM password_reset_tokens
		 WHERE token = $1 AND used_at IS NULL AND expires_at > NOW()`,
		token,
	).Scan(&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.UsedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}
	return &t, nil
}

// MarkUsed トークンを使用済みにする
func (r *PasswordResetRepository) MarkUsed(ctx context.Context, token string) error {
	log.Println("-----handler/password_reset_repo.go MarkUsed called-----")

	result, err := r.pool.Exec(ctx,
		`UPDATE password_reset_tokens SET used_at = NOW()
		 WHERE token = $1 AND used_at IS NULL AND expires_at > NOW()`,
		token,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrTokenNotFound
	}
	return nil
}
