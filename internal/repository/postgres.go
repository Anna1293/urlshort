package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Anna1293/urlshort/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("link not found")

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) Migrate(ctx context.Context, sql string) error {
	_, err := p.pool.Exec(ctx, sql)
	return err
}

func (p *Postgres) Create(ctx context.Context, code, originalURL string) (*model.Link, error) {
	const q = `
		INSERT INTO links (code, original_url)
		VALUES ($1, $2)
		RETURNING code, original_url, clicks, created_at`

	row := p.pool.QueryRow(ctx, q, code, originalURL)
	var link model.Link
	if err := row.Scan(&link.Code, &link.OriginalURL, &link.Clicks, &link.CreatedAt); err != nil {
		return nil, err
	}
	return &link, nil
}

func (p *Postgres) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	const q = `
		SELECT code, original_url, clicks, created_at
		FROM links WHERE code = $1`

	row := p.pool.QueryRow(ctx, q, code)
	var link model.Link
	if err := row.Scan(&link.Code, &link.OriginalURL, &link.Clicks, &link.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &link, nil
}

func (p *Postgres) IncrementClicks(ctx context.Context, code string) error {
	const q = `UPDATE links SET clicks = clicks + 1 WHERE code = $1`
	tag, err := p.pool.Exec(ctx, q, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *Postgres) ExistsCode(ctx context.Context, code string) (bool, error) {
	const q = `SELECT 1 FROM links WHERE code = $1`
	var one int
	err := p.pool.QueryRow(ctx, q, code).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// StatsForDemo — опционально, не используется в MVP.
func (p *Postgres) CreatedSince(ctx context.Context, since time.Time) (int64, error) {
	const q = `SELECT COUNT(*) FROM links WHERE created_at >= $1`
	var n int64
	err := p.pool.QueryRow(ctx, q, since).Scan(&n)
	return n, err
}
