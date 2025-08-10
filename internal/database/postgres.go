package database

import (
	"database/sql"
	"fmt"
	"tiny_url/internal/apperrors"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	_ "github.com/lib/pq"
)

type PostgresDBInterface interface {
	SaveURL(url *models.URL) error
	GetURLByShortCode(shortCode string) (*models.URL, error)
	SoftDeleteURL(shortCode string) error
	Close() error
}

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
	query := `SELECT id, short_code, original_url, created_at, deleted_at FROM urls WHERE short_code = $1 AND deleted_at IS NULL`
	err := p.db.QueryRow(query, shortCode).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.CreatedAt, &url.DeletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperrors.ErrURLNotFound
		}
		return nil, err
	}
	return url, nil
}

func (p *PostgresDB) SoftDeleteURL(shortCode string) error {
	query := `UPDATE urls SET deleted_at = CURRENT_TIMESTAMP WHERE short_code = $1 AND deleted_at IS NULL`
	result, err := p.db.Exec(query, shortCode)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperrors.ErrURLNotFound
	}

	return nil
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}

func (p *PostgresDB) SetDB(db *sql.DB) {
	p.db = db
}
