package database

import (
    "fmt"
    "os"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

// ConnectPostgres connects to the Postgres DB using env vars
func ConnectPostgres() (*gorm.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_NAME"),
        os.Getenv("DB_PORT"),
    )
    return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

// MigrateModels runs migrations for all provided models
func MigrateModels(db *gorm.DB, models ...interface{}) error {
    return db.AutoMigrate(models...)
}
