package main

import (
	"log"
	"os"

	"github.com/J-V-S-C/MindBox/infra/http/routes"
	"github.com/J-V-S-C/MindBox/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	db := database.Connect()
	defer db.Close()

	port := os.Getenv("PORT")
	if port == "" {
		panic("Application PORT is required")
	}

	r := routes.SetupRouter(db)

	log.Printf("you should connect to http://localhost:%s/ for GraphQL playground", port)
	
	log.Fatal(r.Run(":" + port))
}

func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}
