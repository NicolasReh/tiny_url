package database

import (
	"database/sql"
	"fmt"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	_ "github.com/lib/pq"
)

type PostgresDB struct {
	db *sql.DB
}

func NewPostgres(cfg *config.Config) (*PostgresDB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.PostgresHost, cfg.PostgresPort, cfg.PostgresUser, cfg.PostgresPass, cfg.PostgresDB)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &PostgresDB{db: db}, nil
}

func (p *PostgresDB) SaveURL(url *models.URL) error {
	query := `INSERT INTO urls (short_code, original_url) VALUES ($1, $2) RETURNING id, created_at`
	return p.db.QueryRow(query, url.ShortCode, url.OriginalURL).Scan(&url.ID, &url.CreatedAt)
}

func (p *PostgresDB) GetURLByShortCode(shortCode string) (*models.URL, error) {
	url := &models.URL{}
	query := `SELECT id, short_code, original_url, created_at, clicks FROM urls WHERE short_code = $1`
	err := p.db.QueryRow(query, shortCode).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.CreatedAt, &url.Clicks)
	if err != nil {
		return nil, err
	}
	return url, nil
}

func (p *PostgresDB) IncrementClicks(shortCode string) error {
	query := `UPDATE urls SET clicks = clicks + 1 WHERE short_code = $1`
	_, err := p.db.Exec(query, shortCode)
	return err
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}
