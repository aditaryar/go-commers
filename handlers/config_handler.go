package handlers

import (
	"fmt"
	"go-commers/migrations"
	"go-commers/seeders"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
)

var db *gorm.DB

func init() {
	var err error

	dsn := "host=localhost user=postgres password=postgres dbname=gorm port=5432 sslmode=disable"

	db, err := gorm.Open("postgres", dsn)
	if err == nil {
		if pingErr := db.DB().Ping(); pingErr != nil {
			err = pingErr
		}
	}

	if err != nil {
		db, err = gorm.Open("sqlite3", ":memory:")
		if err != nil {
			panic("failed to connect database: " + err.Error())
		}
		db.DB().SetMaxOpenConns(1)
	}
	fmt.Println("[handlers] running migrations and seeding test data")
	migrations.Migrate(db)
	seeders.Seed(db)
}
