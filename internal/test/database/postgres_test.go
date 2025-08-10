package database_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"
	"tiny_url/internal/apperrors"
	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNewPostgres(t *testing.T) {
	cfg := &config.Config{
		PostgresHost: "localhost",
		PostgresPort: "5432",
		PostgresUser: "test",
		PostgresPass: "test",
		PostgresDB:   "test",
	}

	db, err := database.NewPostgres(cfg)
	if err == nil && db != nil {
		db.Close()
	}
}

func TestNewPostgresConnectionError(t *testing.T) {
	cfg := &config.Config{
		PostgresHost: "invalid-host",
		PostgresPort: "5432",
		PostgresUser: "test",
		PostgresPass: "test",
		PostgresDB:   "test",
	}

	_, err := database.NewPostgres(cfg)
	if err == nil {
		t.Error("Expected connection error for invalid host")
	}
}

func TestPostgresDB_SaveURL(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	url := &models.URL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "created_at"}).
		AddRow(1, now)

	mock.ExpectQuery("INSERT INTO urls").
		WithArgs("abc123", "https://example.com").
		WillReturnRows(rows)

	err = postgresDB.SaveURL(url)
	if err != nil {
		t.Errorf("SaveURL() error = %v", err)
	}

	if url.ID != 1 {
		t.Errorf("URL.ID = %v, want %v", url.ID, 1)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_SaveURL_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	url := &models.URL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	mock.ExpectQuery("INSERT INTO urls").
		WithArgs("abc123", "https://example.com").
		WillReturnError(errors.New("database error"))

	err = postgresDB.SaveURL(url)
	if err == nil {
		t.Error("Expected error from SaveURL")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_GetURLByShortCode(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "short_code", "original_url", "created_at", "deleted_at"}).
		AddRow(1, "abc123", "https://example.com", now, nil)

	mock.ExpectQuery("SELECT id, short_code, original_url, created_at, deleted_at FROM urls").
		WithArgs("abc123").
		WillReturnRows(rows)

	url, err := postgresDB.GetURLByShortCode("abc123")
	if err != nil {
		t.Errorf("GetURLByShortCode() error = %v", err)
	}

	if url.ID != 1 {
		t.Errorf("URL.ID = %v, want %v", url.ID, 1)
	}

	if url.ShortCode != "abc123" {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, "abc123")
	}

	if url.OriginalURL != "https://example.com" {
		t.Errorf("URL.OriginalURL = %v, want %v", url.OriginalURL, "https://example.com")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_GetURLByShortCode_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	mock.ExpectQuery("SELECT id, short_code, original_url, created_at, deleted_at FROM urls").
		WithArgs("notfound").
		WillReturnError(sql.ErrNoRows)

	url, err := postgresDB.GetURLByShortCode("notfound")
	if url != nil {
		t.Error("Expected nil URL for not found")
	}

	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_GetURLByShortCode_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	mock.ExpectQuery("SELECT id, short_code, original_url, created_at, deleted_at FROM urls").
		WithArgs("abc123").
		WillReturnError(errors.New("database error"))

	url, err := postgresDB.GetURLByShortCode("abc123")
	if url != nil {
		t.Error("Expected nil URL on error")
	}

	if err == nil {
		t.Error("Expected error from GetURLByShortCode")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_SoftDeleteURL(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	mock.ExpectExec("UPDATE urls SET deleted_at").
		WithArgs("abc123").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = postgresDB.SoftDeleteURL("abc123")
	if err != nil {
		t.Errorf("SoftDeleteURL() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_SoftDeleteURL_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	mock.ExpectExec("UPDATE urls SET deleted_at").
		WithArgs("notfound").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = postgresDB.SoftDeleteURL("notfound")
	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_SoftDeleteURL_ExecError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	mock.ExpectExec("UPDATE urls SET deleted_at").
		WithArgs("abc123").
		WillReturnError(errors.New("database error"))

	err = postgresDB.SoftDeleteURL("abc123")
	if err == nil {
		t.Error("Expected error from SoftDeleteURL")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}

func TestPostgresDB_SoftDeleteURL_RowsAffectedError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	postgresDB := &database.PostgresDB{}
	postgresDB.SetDB(db)

	result := sqlmock.NewErrorResult(errors.New("rows affected error"))
	mock.ExpectExec("UPDATE urls SET deleted_at").
		WithArgs("abc123").
		WillReturnResult(result)

	err = postgresDB.SoftDeleteURL("abc123")
	if err == nil {
		t.Error("Expected error from SoftDeleteURL")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled expectations: %v", err)
	}
}
