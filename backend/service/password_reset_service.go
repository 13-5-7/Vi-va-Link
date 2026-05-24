package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"time"

	"github.com/bus-logistics/backend/repository"
	"github.com/bus-logistics/backend/utils"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrResetTokenInvalid = errors.New("invalid or expired reset token")
	ErrUserNotFound      = errors.New("user not found")
)

type PasswordResetService struct {
	userRepo      *repository.UserRepository
	resetRepo     *repository.PasswordResetRepository
	tokenExpiry   time.Duration
}

func NewPasswordResetService(
	userRepo *repository.UserRepository,
	resetRepo *repository.PasswordResetRepository,
) *PasswordResetService {
	return &PasswordResetService{
		userRepo:    userRepo,
		resetRepo:   resetRepo,
		tokenExpiry: 1 * time.Hour, // トークン有効期限: 1時間
	}
}

// RequestReset パスワードリセットトークンを発行する
// セキュリティ上、ユーザーが存在しない場合も同じレスポンスを返す（ユーザー存在確認攻撃を防ぐ）
func (s *PasswordResetService) RequestReset(ctx context.Context, email string) error {
	log.Println("-----handler/password_reset_service.go RequestReset called-----")

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if utils.IsEmpty(user) {
		log.Printf("[PASSWORD_RESET] reset requested for non-existant email: %s", email)
	}

	token, err := generateSecureToken(32)
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(s.tokenExpiry)
	if err := s.resetRepo.Create(ctx, user.ID, token, expiresAt); err != nil {
		return err
	}

	log.Printf("[PASSWORD_RESET] reset token for %s: %s (expires: %s)",
		email, token, expiresAt.Format(time.RFC3339))
	log.Printf("[PASSWORD_RESET] reset URL: http://localhost:5173/reset-password?token=%s", token)

	return nil
}

// ResetPassword トークンを検証してパスワードを更新する
func (s *PasswordResetService) ResetPassword(ctx context.Context, token, newPassword string) error {
	log.Println("-----handler/password_reset_service.go ResetPassword called-----")

	if len(newPassword) < 8 {
		return ErrInvalidCredentials
	}

	resetToken, err := s.resetRepo.FindValidToken(ctx, token)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return ErrResetTokenInvalid
		}
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePassword(ctx, resetToken.UserID, string(hash)); err != nil {
		return err
	}

	if err := s.resetRepo.MarkUsed(ctx, token); err != nil {
		return err
	}

	return nil
}

// generateSecureToken 暗号学的に安全なランダムトークンを生成する
func generateSecureToken(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
