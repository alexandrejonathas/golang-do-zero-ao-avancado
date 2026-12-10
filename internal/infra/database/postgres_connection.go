package database

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func PostgresConnection() *gorm.DB {
	dsn := "host=localhost user=postgres password=postgres dbname=db_campaigns port=5432 sslmode=disable TimeZone=America/Recife"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
	})

	if err != nil {
		panic("fail connect to database")
	}

	db.AutoMigrate(&campaign.Campaign{}, &campaign.Contact{})

	return db
}