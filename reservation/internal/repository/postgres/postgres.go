package postgres

import (
	"context"
	"database/sql"

	"github.com/Akmyrat03/hotel_reservation/reservation/pkg/model"
)

type Repository struct{}

func New() *Repository {
	return &Repository{}
}

func (rp *Repository) Add(ctx context.Context, tx *sql.Tx, r *model.Reservation) error {
	qr := `INSERT INTO reservation (id, hotel_id, room_id, start_date, end_date, guest_id, payment_due, credit_card_no, status)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := tx.ExecContext(ctx, qr, r.ID, r.HotelID, r.RoomID, r.StartDate, r.EndDate, r.GuestID, r.PaymentDue, r.CreditCardNo, r.Status)
	if err != nil {
		return err
	}

	return nil
}

func (rp *Repository) UpdateStatus(ctx context.Context, tx *sql.Tx, ID string, status model.ReservationStatus) error {
	_, err := tx.ExecContext(ctx, `UPDATE reservation SET status = $1 WHERE id = $2`, status, ID)
	if err != nil {
		return err
	}

	return nil
}
