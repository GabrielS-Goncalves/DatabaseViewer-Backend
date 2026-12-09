package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/GabrielS-Goncalves/DatabaseViewer-Backend/bootstrap"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalln("Error to load .env file!", err)
	}

	fmt.Println("Hello, World!");
	bootstrap.OpenPostgresConnection();
}
