package handler

import (
	"context"
	"errors"
	"net/http"
	"log"

	"github.com/bus-logistics/backend/repository"
	"github.com/bus-logistics/backend/service"
	"github.com/bus-logistics/backend/utils"
	"github.com/labstack/echo/v4"
)

// PasswordResetServiceInterface はPasswordResetHandlerが依存するサービスのインターフェース
type PasswordResetServiceInterface interface {
	RequestReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
}

type PasswordResetHandler struct {
	resetService PasswordResetServiceInterface
}

func NewPasswordResetHandler(resetService PasswordResetServiceInterface) *PasswordResetHandler {
	return &PasswordResetHandler{resetService: resetService}
}

// RequestReset POST /api/v1/auth/password-reset/request
// パスワードリセットトークンを発行する（メール送信は現在ログ出力）
// セキュリティ配慮（ユーザー列挙対策）：入力されたメールアドレスが未登録であっても、エラーにはせず一律で成功レスポンスを返す
func (h *PasswordResetHandler) RequestReset(c echo.Context) error {
	log.Println("-----handler/auth_reset.go RequestReset called-----")

	var req struct {
		Email string `json:"email"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "invalid request body") 
	}
	if utils.IsEmpty(req.Email) {
		return utils.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "email is required") 
	}
	if !emailRegex.MatchString(req.Email) {
		return utils.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "invalid email format") 
	}

	if err := h.resetService.RequestReset(c.Request().Context(), req.Email); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "パスワードリセットの手順をメールで送信しました（登録済みの場合）",
	})
}

// ResetPassword POST /api/v1/auth/password-reset/confirm
// トークンを検証してパスワードを更新する
func (h *PasswordResetHandler) ResetPassword(c echo.Context) error {
	log.Println("-----handler/auth_reset.go ResetPassword called-----")

	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}
	if utils.IsEmpty(req.Token) || utils.IsEmpty(req.NewPassword) {
		return utils.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "token and new_password are required")
	}
	if len(req.NewPassword) < 8 {
		return utils.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "password must be at least 8 characters")
	}

	if err := h.resetService.ResetPassword(c.Request().Context(), req.Token, req.NewPassword); err != nil {
		if errors.Is(err, service.ErrResetTokenInvalid) || errors.Is(err, repository.ErrTokenNotFound) {
			return utils.NewAppError(http.StatusBadRequest, "INVALID_RESET_TOKEN", "リセットトークンが無効または期限切れです")
		}
		return utils.NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "パスワードを更新しました",
	})
}
