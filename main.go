package main

import (
	"log"
	"os"

	"backend-wisata/config"
	"backend-wisata/handlers"
	"backend-wisata/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment variable dari sistem")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}

	app := fiber.New()
	destinasiHandler := handlers.NewDestinasiHandler(db)

	routes.SetupRoutes(app, destinasiHandler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(app.Listen(":" + port))
}
