package flag

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (p *PostgresRepository) Create(ctx context.Context, flag Flag) error {
	_, err := p.pool.Exec(ctx, "INSERT into feature_flags (key, description, enabled) values ($1, $2, $3)", flag.Key, flag.Description, flag.Enabled)
	return translateError(err)
}

func (p *PostgresRepository) Get(ctx context.Context, key string) (Flag, error) {
	var flag Flag
	err := p.pool.QueryRow(ctx, "SELECT key, description, enabled from feature_flags where key = $1", key).Scan(&flag.Key, &flag.Description, &flag.Enabled)
	if err != nil {
		return Flag{}, translateError(err)
	}
	return flag, nil
}

func (p *PostgresRepository) List(ctx context.Context) ([]Flag, error) {
	flags := make([]Flag, 0)
	rows, err := p.pool.Query(ctx, "SELECT key, description, enabled from feature_flags")
	if err != nil {
		return nil, translateError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var flag Flag
		err := rows.Scan(&flag.Key, &flag.Description, &flag.Enabled)
		if err != nil {
			return nil, translateError(err)
		}
		flags = append(flags, flag)
	}
	return flags, translateError(rows.Err())
}

func translateError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrFlagNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrDuplicateFlag
	}
	return err
}
