package database_test

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCampaignRepositorySave(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	c := &campaign.Campaign{
		ID:        "campaign-123",
		Name:      "Campanha de teste",
		Content:   "Conteúdo da campanha de teste",
		Status:    campaign.StatusPending,
		CreatedAt: createdAt,
	}

	mock.ExpectBegin()

	mock.ExpectExec(`INSERT INTO "campaigns"`).
		WithArgs(
			c.ID,
			c.Name,
			c.Content,
			string(c.Status),
			c.CreatedAt,
			c.CreatedBy,
			sqlmock.AnyArg(),
			c.UpdatedBy,
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	err := repository.Save(c)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCampaignRepositorySaveReturnsDatabaseError(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	c := &campaign.Campaign{
		ID:        "campaign-123",
		Name:      "Campanha de teste",
		Content:   "Conteúdo da campanha de teste",
		Status:    campaign.StatusPending,
		CreatedAt: createdAt,
	}
	databaseErr := errors.New("erro inesperado no banco")

	mock.ExpectBegin()

	mock.ExpectExec(`INSERT INTO "campaigns"`).
		WithArgs(
			c.ID,
			c.Name,
			c.Content,
			string(c.Status),
			c.CreatedAt,
			c.CreatedBy,
			sqlmock.AnyArg(),
			c.UpdatedBy,
		).
		WillReturnError(databaseErr)

	mock.ExpectRollback()

	err := repository.Save(c)

	require.ErrorIs(t, err, databaseErr)
}

func TestCampaignRepositoryList(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	rows := sqlmock.NewRows([]string{
		"id", "name", "content", "status", "created_at",
	}).
		AddRow("id-1", "Campanha 1", "Conteúdo 1", "pending", createdAt).
		AddRow("id-2", "Campanha 2", "Conteúdo 2", "started", createdAt)

	mock.ExpectQuery(`SELECT \* FROM "campaigns"`).
		WillReturnRows(rows)
	mock.ExpectQuery(`SELECT \* FROM "contacts" WHERE "contacts"\."campaign_id" IN \(\$1,\$2\)`).
		WithArgs("id-1", "id-2").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "campaign_id"}).
			AddRow("contact-1", "ana@example.com", "id-1").
			AddRow("contact-2", "bia@example.com", "id-2"))

	campaigns, err := repository.List()

	require.NoError(t, err)
	require.Len(t, campaigns, 2)
	assert.Equal(t, "id-1", campaigns[0].ID)
	assert.Equal(t, "Campanha 1", campaigns[0].Name)
	assert.Equal(t, campaign.StatusStarted, campaigns[1].Status)
	require.Len(t, campaigns[0].Contacts, 1)
	assert.Equal(t, "ana@example.com", campaigns[0].Contacts[0].Email)
	require.Len(t, campaigns[1].Contacts, 1)
	assert.Equal(t, "bia@example.com", campaigns[1].Contacts[0].Email)
}

func TestCampaignRepositoryListReturnsDatabaseError(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	databaseErr := errors.New("erro inesperado no banco")

	mock.ExpectQuery(`SELECT \* FROM "campaigns"`).
		WillReturnError(databaseErr)

	campaigns, err := repository.List()

	require.ErrorIs(t, err, databaseErr)
	assert.Nil(t, campaigns)
}

func TestCampaignRepositoryListEmpty(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	rows := sqlmock.NewRows([]string{
		"id", "name", "content", "status", "created_at",
	})

	mock.ExpectQuery(`SELECT \* FROM "campaigns"`).
		WillReturnRows(rows)

	campaigns, err := repository.List()

	require.NoError(t, err)
	assert.Empty(t, campaigns)
}

func TestCampaignRepositoryFindById(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := "campaign-123"
	createdAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	rows := sqlmock.NewRows([]string{
		"id", "name", "content", "status", "created_at",
	}).AddRow(
		id,
		"Campanha de teste",
		"Conteúdo da campanha",
		"pending",
		createdAt,
	)

	mock.ExpectQuery(`SELECT \* FROM "campaigns" WHERE id = \$1`).
		WithArgs(id, 1).
		WillReturnRows(rows)
	mock.ExpectQuery(`SELECT \* FROM "contacts" WHERE "contacts"\."campaign_id" = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "campaign_id"}).
			AddRow("contact-1", "ana@example.com", id))

	result, err := repository.FindById(id)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, id, result.ID)
	assert.Equal(t, "Campanha de teste", result.Name)
	assert.Equal(t, campaign.StatusPending, result.Status)
	require.Len(t, result.Contacts, 1)
	assert.Equal(t, "ana@example.com", result.Contacts[0].Email)
}

func TestCampaignRepositoryFindByIdReturnNotFound(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := "campaign-inexistente"

	rows := sqlmock.NewRows([]string{
		"id", "name", "content", "status", "created_at",
	})

	mock.ExpectQuery(`SELECT \* FROM "campaigns" WHERE id = \$1`).
		WithArgs(id, 1).
		WillReturnRows(rows)

	result, err := repository.FindById(id)

	require.ErrorIs(t, err, campaign.ErrNotFound)
	assert.Nil(t, result)
}

func TestCampaignRepositoryFindByIdReturnsDatabaseError(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := "campaign-123"
	databaseErr := errors.New("erro inesperado no banco")

	mock.ExpectQuery(`SELECT \* FROM "campaigns" WHERE id = \$1`).
		WithArgs(id, 1).
		WillReturnError(databaseErr)

	result, err := repository.FindById(id)

	require.ErrorIs(t, err, databaseErr)
	assert.Nil(t, result)
}

func TestCampaignRepositoryDelete(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := uuid.NewString()

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "campaigns" WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repository.Delete(id)
	require.NoError(t, err)
}

func TestCampaignRepositoryDeleteReturnNotFound(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := uuid.NewString()

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "campaigns" WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	err := repository.Delete(id)
	require.ErrorIs(t, err, campaign.ErrNotFound)
}

func TestCampaignRepositoryDeleteReturnDatabaseError(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := uuid.NewString()
	databaseErr := errors.New("erro inesperado no banco")

	mock.ExpectBegin()

	mock.ExpectExec(`DELETE FROM "campaigns" WHERE id = \$1`).
		WithArgs(id).
		WillReturnError(databaseErr)

	mock.ExpectRollback()

	err := repository.Delete(id)
	require.ErrorIs(t, err, databaseErr)
}

func TestCampaignRepositoryUpdate(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := "campaign-123"
	changes := &campaign.Campaign{
		Name:    "Nome atualizado",
		Content: "Conteúdo atualizado",
	}

	mock.ExpectBegin()

	mock.ExpectExec(`UPDATE "campaigns" SET`).
		WithArgs(changes.Name, changes.Content, sqlmock.AnyArg(), id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	err := repository.Update(id, changes)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCampaignRepositoryUpdateReturnNotFound(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := "campaign-inexistente"
	changes := &campaign.Campaign{
		Name:    "Nome atualizado",
		Content: "Conteúdo atualizado",
	}

	mock.ExpectBegin()

	mock.ExpectExec(`UPDATE "campaigns" SET`).
		WithArgs(changes.Name, changes.Content, sqlmock.AnyArg(), id).
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectCommit()

	err := repository.Update(id, changes)

	require.ErrorIs(t, err, campaign.ErrNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCampaignRepositoryUpdateReturnsDatabaseError(t *testing.T) {
	repository, mock := NewRepositoryMock(t)

	id := uuid.NewString()
	databaseErr := errors.New("erro inesperado no banco")

	changes := &campaign.Campaign{
		Name:    "Nome atualizado",
		Content: "Conteúdo atualizado",
	}

	mock.ExpectBegin()

	mock.ExpectExec(`UPDATE "campaigns" SET`).
		WithArgs(changes.Name, changes.Content, sqlmock.AnyArg(), id).
		WillReturnError(databaseErr)

	mock.ExpectRollback()

	err := repository.Update(id, changes)

	require.ErrorIs(t, err, databaseErr)
}

func TestCampaignRepositoryFetchCampaignsToBeSent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repository, mock := NewRepositoryMock(t)
		mock.ExpectQuery(`SELECT \* FROM "campaigns" WHERE status=\$1`).WithArgs("started").WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).AddRow("id-1", "started"))
		mock.ExpectQuery(`SELECT \* FROM "contacts" WHERE "contacts"\."campaign_id" = \$1`).WithArgs("id-1").WillReturnRows(sqlmock.NewRows([]string{"id", "email", "campaign_id"}).AddRow("contact-1", "test@example.com", "id-1"))
		got, err := repository.FetchCampaignsToBeSent()
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, campaign.StatusStarted, got[0].Status)
		require.Len(t, got[0].Contacts, 1)
		assert.Equal(t, "test@example.com", got[0].Contacts[0].Email)
	})
	t.Run("database error", func(t *testing.T) {
		repository, mock := NewRepositoryMock(t)
		expectedErr := errors.New("database error")
		mock.ExpectQuery(`SELECT \* FROM "campaigns" WHERE status=\$1`).WithArgs("started").WillReturnError(expectedErr)
		got, err := repository.FetchCampaignsToBeSent()
		require.ErrorIs(t, err, expectedErr)
		assert.Nil(t, got)
	})
}

func TestCampaignRepositoryDeleteForeignKeyViolation(t *testing.T) {
	repository, mock := NewRepositoryMock(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "campaigns" WHERE id = \$1`).WithArgs("id").WillReturnError(gorm.ErrForeignKeyViolated)
	mock.ExpectRollback()
	require.ErrorIs(t, repository.Delete("id"), errs.ErrForeignKeyViolated)
}
