package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func PostgresConnection() *gorm.DB {
	dsn := "host=localhost user=postgres password=postgres dbname=campaign port=5432 sslmode=disable TimeZone=America/Recife"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("fail connect to database")
	}

	return db
}