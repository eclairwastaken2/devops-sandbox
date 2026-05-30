package database

import (
	"fmt"
	"log"
)

type SeedUser struct {
	Name  string
	Email string
}

func (d *DB) Seed() error {
	users := []SeedUser{
		{Name: "Alice Johnson", Email: "alice.johnson@example.com"},
		{Name: "Bob Smith", Email: "bob.smith@example.com"},
		{Name: "Charlie Brown", Email: "charlie.brown@example.com"},
		{Name: "Diana Prince", Email: "diana.prince@example.com"},
		{Name: "Eve Williams", Email: "eve.williams@example.com"},
	}

	for _, user := range users {
		// Check if user already exists
		var exists bool
		err := d.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)",
			user.Email,
		).Scan(&exists)

		if err != nil {
			log.Printf("Error checking user existence: %v\n", err)
			continue
		}

		if exists {
			log.Printf("User %s already exists, skipping\n", user.Email)
			continue
		}

		// Insert user
		_, err = d.Exec(
			"INSERT INTO users (name, email) VALUES ($1, $2)",
			user.Name,
			user.Email,
		)

		if err != nil {
			log.Printf("Error seeding user %s: %v\n", user.Email, err)
			continue
		}

		log.Printf("Seeded user: %s\n", user.Name)
	}

	fmt.Println("Database seeding completed")
	return nil
}
