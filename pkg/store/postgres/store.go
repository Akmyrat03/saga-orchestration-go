package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

type StoreProps struct {
	Host     string
	Port     string
	User     string
	Password string
	DbName   string
}

type Store struct {
	conn *sql.DB
}

func NewStore(sp StoreProps) (*Store, error) {
	psqlURL := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		sp.Host, sp.Port, sp.User, sp.Password, sp.DbName)

	db, err := sql.Open("postgres", psqlURL)
	if err != nil {
		log.Fatalf("failed to connect to database %v", err)
		return nil, err
	}
	return &Store{conn: db}, nil
}

func (s *Store) Close() error {
	return s.conn.Close()
}

func (s *Store) Transact(ctx context.Context, f func(tx *sql.Tx) (interface{}, error)) (interface{}, error) {
	tx, e := s.conn.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}

	defer func() {
		_ = tx.Rollback()
	}()

	val, err := f(tx)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return val, nil
}
