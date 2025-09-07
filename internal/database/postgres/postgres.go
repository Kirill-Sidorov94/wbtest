package postgres

import (
	"context"
	"log"
	"time"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultTimeout = 5

type Options struct {
	DSN     string
	Timeout int
}

type DB struct {
	conn *pgxpool.Pool
}

func New(o *Options) (*DB, error) {
	log.Println("postgres.New(): open connect to db...")
	config, err := parseConfig(o)
	if err != nil {
		return nil, fmt.Errorf("postgres.New(): %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("postgres.New() connection error: %w", err)
	}

	db := &DB{conn: pool}

	ctx, cancel := context.WithTimeout(context.Background(), config.ConnConfig.ConnectTimeout)
	defer cancel()

	if err := db.Ping(ctx); err != nil {
		return nil, fmt.Errorf("postgres.New(): %w", err)
	}

	log.Println("postgres.New(): open connect to db successful")
	return db, nil
}

func parseConfig(options *Options) (*pgxpool.Config, error) {
	config, err := pgxpool.ParseConfig(options.DSN)
	if err != nil {
		return nil, err
	}

	timeout := options.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	config.ConnConfig.ConnectTimeout = time.Duration(timeout) * time.Second

	return config, nil
}

func (db *DB) Ping(pctx context.Context) error {
	if err := db.conn.Ping(pctx); err != nil {
		return fmt.Errorf("postgres.Ping(): %w", err)
	}

	return nil
}

func (db *DB) Close() {
	db.conn.Close()

	log.Println("postgres.Close(): connect close successful successful")
}

func (db *DB) Conn() *pgxpool.Pool {
	return db.conn
}
