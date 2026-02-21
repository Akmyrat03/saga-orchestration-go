package postgres

import (
	"context"
	"database/sql"

	"github.com/Akmyrat03/hotel_reservation/payment/pkg/model"
)

type Repository struct{}

func New() *Repository {
	return &Repository{}
}

func (r Repository) Add(ctx context.Context, tx *sql.Tx, p model.Payment) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO payment (reservation_id, guest_id, payment_due, credit_card_no, type) 
		VALUES ($1, $2, $3, $4, $5)`, p.ID, p.GuestID, p.PaymentDue, p.CreditCardNO, p.Type); err != nil {
		return err
	}

	return nil
}
