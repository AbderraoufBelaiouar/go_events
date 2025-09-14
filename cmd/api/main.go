package main

import (
	"database/sql"
	"log"
   _ "github.com/AbderraoufBelaiouar/go-events/docs"
	"github.com/AbderraoufBelaiouar/go-events/internal/database"
	"github.com/AbderraoufBelaiouar/go-events/internal/env"
   _ "github.com/joho/godotenv/autoload"
	_ "github.com/mattn/go-sqlite3"
)
// @title Go Events API
// @version 1.0
// @description This is a sample server for managing events and attendees.
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
type application struct {
	port      int
	jwtSecret string

	models    database.Models
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	models := database.NewModels(db)
	app := &application{
		port:      env.GetEnvInt("PORT", 4000),
		jwtSecret: env.GetEnvString("JWT_SECRET", "$2a$12$hXM7Y44EwsX9PZ3Q9YvtGegsKxclDFl/sVVW4o.7ApDME6KWsxztW"),
		models:    models,
	}
	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
