package data

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vcokltfre/social-tree/src/data/database"
)

type DB struct {
	*database.Queries

	Conn *pgxpool.Pool
}

func Connect(uri string) (*DB, error) {
	conf, err := pgxpool.ParseConfig(uri)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(context.TODO(), conf)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, err
	}

	return &DB{
		Queries: database.New(pool),
		Conn:    pool,
	}, nil
}
