package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

var db *sql.DB

func connectDB() {

	var err error

	connStr := "user=postgres password=Asmi@1407 dbname=studentdb sslmode=disable"

	db, err = sql.Open("postgres", connStr)

	if err != nil {
		panic(err)
	}

	err = db.Ping()

	if err != nil {
		panic(err)
	}

	fmt.Println("Database connection successful")
}
