package shortener

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Gurrag09847/url_short/internal/pkg/generator"
	urlHelper "github.com/Gurrag09847/url_short/internal/pkg/url"
)

var (
	ErrURLNotFound = errors.New("no url found")
	ErrInvalidURL  = errors.New("invalid url")
)

const (
	dbTimeout       = time.Second * 3
	maxRetries      = 10 // Prevent infinite loop in CreateURL
	shortCodeLength = 8
)

type Service interface {
	CreateURL(url string) (*URL, error)
	ShortCodeExists(code string) (bool, error)
	GetURLByShortCode(code string) (*URL, error)
	UpdateURL(code, url string) (*URL, error)
	DeleteURL(code string) error
	GetURLStats(code string) (*URLStats, error)
}

type service struct {
	db *sql.DB
}

func NewService(db *sql.DB) Service {
	return &service{
		db: db,
	}
}

func (s *service) CreateURL(url string) (*URL, error) {
	if !urlHelper.IsUrl(url) {
		return nil, ErrInvalidURL
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	for attempt := 0; attempt < maxRetries; attempt++ {
		shortCode, err := generator.GenerateID(shortCodeLength)

		if err != nil {
			return nil, fmt.Errorf("failed to generate short code: %w", err)
		}

		u, err := s.insertURL(ctx, url, shortCode)

		if err != nil {
			// If duplicate, try again
			if isDuplicateError(err) {
				continue
			}
			return nil, fmt.Errorf("failed to insert URL: %w", err)
		}

		return u, nil
	}

	return nil, errors.New("failed to generate unique short code after multiple attempts")
}

func (s *service) GetURLByShortCode(code string) (*URL, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `
	SELECT id, url, short_code, created_at, updated_at 
	FROM urls 
	WHERE short_code = ?
	`

	var u URL
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&u.ID,
		&u.URL,
		&u.ShortCode,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}
		return nil, fmt.Errorf("failed to query URL: %w", err)
	}

	go func() {
		bgCtx, bgCancel := context.WithTimeout(context.Background(), dbTimeout)
		defer bgCancel()

		_ = s.updateAccessCount(bgCtx, code)
	}()

	return &u, nil
}

func (s *service) UpdateURL(code, url string) (*URL, error) {
	if !urlHelper.IsUrl(url) {
		return nil, ErrInvalidURL
	}

	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `
	UPDATE urls SET url = ? 
	WHERE short_code = ? 
	RETURNING id, url, short_code, created_at, updated_at`

	var u URL
	err := s.db.QueryRowContext(ctx, query, url, code).Scan(
		&u.ID,
		&u.URL,
		&u.ShortCode,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	return &u, nil
}

func (s *service) DeleteURL(code string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `DELETE FROM urls WHERE short_code = ?`

	result, err := s.db.ExecContext(ctx, query, code)

	if err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrURLNotFound
	}

	return nil
}

func (s *service) GetURLStats(code string) (*URLStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	query := `SELECT * 
	FROM urls 
	WHERE short_code = ?
	`

	var stats URLStats
	err := s.db.QueryRowContext(ctx, query, code).Scan(
		&stats.ID,
		&stats.URL,
		&stats.ShortCode,
		&stats.AccessCount,
		&stats.CreatedAt,
		&stats.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrURLNotFound
		}

		return nil, fmt.Errorf("failed to get URL stats: %w", err)
	}

	return &stats, nil
}

func (s *service) updateAccessCount(ctx context.Context, code string) error {
	query := `
		UPDATE urls
		SET access_count = access_count + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE short_code = ?
	`
	_, err := s.db.ExecContext(ctx, query, code)

	return err
}

func (s *service) insertURL(ctx context.Context, url, shortCode string) (*URL, error) {
	const query = `
		INSERT INTO urls (url, short_code) 
		VALUES (?, ?) 
		RETURNING id, url, short_code, created_at, updated_at
	`

	var u URL
	err := s.db.QueryRowContext(ctx, query, url, shortCode).Scan(
		&u.ID,
		&u.URL,
		&u.ShortCode,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	return &u, err
}

func isDuplicateError(err error) bool {
	// Check for SQLite duplicate error
	// You may need to adjust this based on your database
	return err != nil && (err.Error() == "UNIQUE constraint failed: urls.short_code" ||
		errors.Is(err, sql.ErrNoRows))
}
