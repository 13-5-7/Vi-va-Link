package repository

import (
	"context"
	"log"

	"github.com/bus-logistics/backend/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TrackingRepository struct {
	pool *pgxpool.Pool
}

func NewTrackingRepository(pool *pgxpool.Pool) *TrackingRepository {
	return &TrackingRepository{pool: pool}
}

// InsertStatusLog ステータス変更ログを booking_status_logs に挿入する
func (r *TrackingRepository) InsertStatusLog(ctx context.Context, tx pgx.Tx, bookingID uuid.UUID, oldStatus, newStatus model.BookingStatus, changedBy uuid.UUID) error {
	log.Println("----service/tracking_repo.go InsertStatusLog called-----")

	_, err := tx.Exec(ctx,
		`INSERT INTO booking_status_logs (booking_id, old_status, new_status, changed_by)
		VALUES ($1, $2, $3, $4)`,
		bookingID, oldStatus, newStatus, changedBy,
	)
	return err
}
