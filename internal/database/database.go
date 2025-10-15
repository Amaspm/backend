package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(databaseURL string) error {
	var err error
	for i := 0; i < 30; i++ {
		DB, err = sql.Open("postgres", databaseURL)
		if err != nil {
			log.Printf("Failed to connect to database (attempt %d): %v", i+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		if err = DB.Ping(); err != nil {
			log.Printf("Failed to ping database (attempt %d): %v", i+1, err)
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}

	if err != nil {
		return fmt.Errorf("could not connect to database after 30 attempts: %v", err)
	}

	fmt.Println("Connected to database successfully")
	return nil
}