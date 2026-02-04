package main

import (
	"log"
	"net/http"

	"kubenotes-backend/db"
	"kubenotes-backend/routes"
)

func main() {
	db.ConnectDB() // 🔥 REQUIRED

	routes.RegisterRoutes()

	log.Println("KubeNotes backend running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
