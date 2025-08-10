package database

import (
	"database/sql"
	"fmt"
	"time"
	"tiny_url/internal/config"
	"tiny_url/internal/metrics"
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
	start := time.Now()
	defer metrics.ObservePostgres("save", start)
	query := `INSERT INTO urls (short_code, original_url) VALUES ($1, $2) RETURNING id, created_at`
	err := p.db.QueryRow(query, url.ShortCode, url.OriginalURL).Scan(&url.ID, &url.CreatedAt)
	if err != nil {
		metrics.IncPostgresError("save", err)
	}
	return err
}

func (p *PostgresDB) GetURLByShortCode(shortCode string) (*models.URL, error) {
	start := time.Now()
	defer metrics.ObservePostgres("get", start)
	url := &models.URL{}
	query := `SELECT id, short_code, original_url, created_at, deleted_at FROM urls WHERE short_code = $1 AND deleted_at IS NULL`
	err := p.db.QueryRow(query, shortCode).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.CreatedAt, &url.DeletedAt)
	if err != nil {
		metrics.IncPostgresError("get", err)
		return nil, err
	}
	return url, nil
}

func (p *PostgresDB) SoftDeleteURL(shortCode string) error {
	start := time.Now()
	defer metrics.ObservePostgres("delete", start)
	query := `UPDATE urls SET deleted_at = CURRENT_TIMESTAMP WHERE short_code = $1 AND deleted_at IS NULL`
	result, err := p.db.Exec(query, shortCode)
	if err != nil {
		metrics.IncPostgresError("delete", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		err = fmt.Errorf("URL not found or already deleted")
		metrics.IncPostgresError("delete", err)
		return err
	}

	return nil
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}
