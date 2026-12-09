package bootstrap

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"

	_ "github.com/lib/pq"
)

func OpenPostgresConnection() {
	postgresURI := os.Getenv("DB_URL")

	conn, _ := url.Parse(postgresURI)
	conn.RawQuery = "sslmode=verify-ca;sslrootcert=certs/ca.pem"

	db, err := sql.Open("postgres", conn.String())
	if err != nil {
		log.Fatalln("Error to open PostgreSQL connection!", err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT version()")
	if err != nil {
		panic(err)
	}

	for rows.Next() {
		var result string

		rowsErr := rows.Err()
		if rowsErr != nil {
			panic(rowsErr)
		}

		err = rows.Scan(&result)
		if err != nil {
			panic(err)
		}
		
		fmt.Printf("Version: %s\n", result)
	}
}

func ClosePostgresConnection() {
	
}