package main

import (
	"github.com/gin-gonic/gin"
	"github.com/levcode/levpay/shared/db"
	"github.com/levcode/levpay/user-service/internal/handlers"
	"log"
)

func main() {
	// Connect to DB
	db, err := database.ConnectPostgres()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Auto migrate User model
	err = database.MigrateModels(db)
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	r := gin.Default()

	// Setup routes for User
	handlers.RegisterUserRoutes(r, db)

	log.Println("Starting User Service on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
