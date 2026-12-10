package database_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewRepositoryMock(t *testing.T) (*database.CampaignRepository, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()

		assert.NoError(t, sqlDB.Close())
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	db, err := gorm.Open(
		postgres.New(postgres.Config{Conn: sqlDB}),
		&gorm.Config{},
	)
	require.NoError(t, err)

	return &database.CampaignRepository{DB: db}, mock
}