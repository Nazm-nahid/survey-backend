package db

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"survey/internal/entities"
)

func NewPostgresDB(connStr string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Database successfully connected")

	// Run migrations
	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %v", err)
	}

	log.Println("Migrations applied.")
	return db, nil
}

func runMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&entities.User{},
		&entities.Survey{},
		&entities.SurveyField{},
		&entities.SurveyFieldOption{},
		&entities.Submission{},
		&entities.SubmissionField{},
	)
	if err != nil {
		return fmt.Errorf("error running migrations: %v", err)
	}
	return nil
}
