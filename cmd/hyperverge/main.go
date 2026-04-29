package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/paceMitranjay/hyperver/handler"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	router := http.NewServeMux()

	router.HandleFunc("POST /api/generateAuthToken", handler.HyperverseHandler)

	fmt.Println("Server is running on http://localhost:8080")

	http.ListenAndServe(":8080", router)
}
