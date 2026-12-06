package main

import (
	"database/sql"
	_ "embed"
	"log"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

var db *sql.DB

func InitDB() {
	var err error
	// FIXED: "sqlite" instead of "sqlite3" to match the modernc.org driver
	db, err = sql.Open("sqlite", "./apexwash.db")
	if err != nil {
		log.Fatal(err)
	}

	// schema.sql is the single source of truth for tables, indexes and
	// foreign keys. Every statement is idempotent.
	if _, err = db.Exec(schemaSQL); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// Auto-fill prices if the table is new
	seedDefaultServices(db)
}

// seedDefaultServices fills the DB with your base prices on the first run
func seedDefaultServices(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM services").Scan(&count)

	if count == 0 {
		defaultServices := []Service{
			{Name: "Shirt (Wash and Iron)", Price: 1500},
			{Name: "Suit (2-Piece)", Price: 3000},
			{Name: "Trousers", Price: 1200},
			{Name: "Native Wear (Agbada)", Price: 2500},
			{Name: "Bed Sheet", Price: 2000},
		}

		for _, s := range defaultServices {
			_, err := db.Exec("INSERT INTO services (name, price) VALUES (?, ?)", s.Name, s.Price)
			if err != nil {
				log.Printf("Failed to seed service %s: %v", s.Name, err)
			}
		}
		log.Println("Seeded default laundry services into the database.")
	}
}
