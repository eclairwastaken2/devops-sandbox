package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type DB struct {
	*sql.DB
}

func Connect(host, port, user, password, dbname string) (*DB, error) {
	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	sqlDB, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Printf("Failed to open database: %v\n", err)
		return nil, err
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)

	if err := sqlDB.Ping(); err != nil {
		log.Printf("Failed to ping database: %v\n", err)
		return nil, err
	}

	log.Println("Database connection established successfully")
	return &DB{sqlDB}, nil
}

func (d *DB) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := d.Exec(schema)
	if err != nil {
		log.Printf("Failed to create schema: %v\n", err)
		return err
	}

	log.Println("Schema initialized successfully")
	return nil
}

func (d *DB) Close() error {
	return d.DB.Close()
}
