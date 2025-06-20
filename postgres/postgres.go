package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a device does not have stored state.
var ErrNotFound = errors.New("device state not found")

// State defines a device's state.
type State struct {
	// The stored measurements.
	Metrics map[string][]Measurement `json:"metrics"`

	// The number of updates to the state.
	UpdateCount int `json:"update_count"`

	// Last time the state was updated.
	LastUpdateTime time.Time `json:"last_update_time"`
}

type Measurement struct {
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

// Store is a store of device states.
type Store interface {
	// Get returns the device's state. If the device does not yet have a state, it returns ErrNotFound.
	Get(deviceID string) (State, error)

	// Store stores the state for the device.
	Store(deviceID string, state State) error
}

// PostgresStore is a postgres implementation of Store.
type PostgresStore struct {
	db *pgxpool.Pool
}

// New creates a new PostgresStore with the given connection pool.
func New(db *pgxpool.Pool) Store {
	return &PostgresStore{db: db}
}

// Get fetches the state from the database.
func (p *PostgresStore) Get(deviceID string) (State, error) {
	q := fmt.Sprintf("select data from state where device_id = '%s'", deviceID)
	var state State

	if err := p.db.QueryRow(context.Background(), q).Scan(&state); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return State{}, ErrNotFound
		}

		return state, fmt.Errorf("query row: %w", err)
	}

	return state, nil
}

// Store stores the state for the given device.
func (p *PostgresStore) Store(deviceID string, state State) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}

	q := fmt.Sprintf("insert into state (device_id, data) values ('%s', '%s') "+
		"on conflict (device_id) do update set data = excluded.data", deviceID, data)

	if _, err := p.db.Exec(context.Background(), q); err != nil {
		return fmt.Errorf("update state: %w", err)
	}

	return nil
}
