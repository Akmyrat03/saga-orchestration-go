package postgres

import (
	"context"
	"database/sql"

	"github.com/Akmyrat03/hotel_reservation/hotel/pkg/model"
)

type Repository struct {
}

func New() *Repository {
	return &Repository{}
}

func (r Repository) IsRoomAvailable(ctx context.Context, tx *sql.Tx, roomID model.RoomID) (bool, error) {
	var available bool

	query := `SELECT available FROM room WHERE id = $1`

	err := tx.QueryRowContext(ctx, query, roomID).Scan(&available)
	if err != nil {
		return false, err
	}

	return available, nil
}

func (r Repository) BookRoom(ctx context.Context, tx *sql.Tx, roomID model.RoomID) error {
	query := `UPDATE room SET available = false WHERE id = $1`

	_, err := tx.ExecContext(ctx, query, roomID)
	if err != nil {
		return err
	}

	return nil
}

func (r Repository) ReleaseRoom(ctx context.Context, tx *sql.Tx, roomID model.RoomID) error {
	_, err := tx.ExecContext(ctx, `UPDATE room SET available = true WHERE id = $1`, roomID)
	if err != nil {
		return err
	}

	return nil
}
