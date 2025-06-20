package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	IncrementHello(hello string) (count uint8, err error)
}

type PostgresStorage struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) Storage {
	return &PostgresStorage{db: db}
}

func (p *PostgresStorage) IncrementHello(hello string) (uint8, error) {
	q := fmt.Sprintf("select count from hellos where hello = '%s'", hello)
	var count uint8
	if err := p.db.QueryRow(context.Background(), q).Scan(&count); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("query hello count: %w", err)
	}

	count++

	q = fmt.Sprintf("insert into hellos (hello, count) values ('%s', %d) "+
		"on conflict (hello) do update set count = %d", hello, count, count)

	if _, err := p.db.Exec(context.Background(), q); err != nil {
		return 0, fmt.Errorf("update hello count: %w", err)
	}

	return count, nil
}
