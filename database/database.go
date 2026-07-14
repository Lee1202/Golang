package database

import (
	"database/sql"
	"fmt"

	"student-management-system/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {

	config.LoadEnv()

	connStr := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		config.GetEnv("DB_USER"),
		config.GetEnv("DB_PASSWORD"),
		config.GetEnv("DB_NAME"),
		config.GetEnv("DB_HOST"),
		config.GetEnv("DB_PORT"),
		config.GetEnv("DB_SSLMODE"),
	)

	var err error

	DB, err = sql.Open("postgres", connStr)

	if err != nil {
		panic(err)
	}

	err = DB.Ping()

	if err != nil {
		panic(err)
	}

	fmt.Println("Database Connected Successfully")
}
