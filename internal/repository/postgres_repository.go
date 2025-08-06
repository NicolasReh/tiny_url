package repository

import (
	"tiny_url/internal/database"
	"tiny_url/internal/models"
)

type postgresRepository struct {
	db *database.PostgresDB
}

func NewPostgresRepository(db *database.PostgresDB) URLRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Save(url *models.URL) error {
	return r.db.SaveURL(url)
}

func (r *postgresRepository) GetByShortCode(shortCode string) (*models.URL, error) {
	return r.db.GetURLByShortCode(shortCode)
}

func (r *postgresRepository) IncrementClicks(shortCode string) error {
	return r.db.IncrementClicks(shortCode)
}

func (r *postgresRepository) SoftDelete(shortCode string) error {
	return r.db.SoftDeleteURL(shortCode)
}
