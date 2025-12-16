package main

import (
	"article-api/controller"
	"article-api/db"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// --- FUNGSI UTAMA (MAIN) ---
func main() {
	// 1. Inisialisasi koneksi database dan migrasi
	db.InitDB()

	// 2. Inisialisasi Validator (untuk validasi input JSON)
	controller.InitValidator()

	// 3. Setup Router Gin
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	// Definisi Endpoints API
	router.POST("/article/", controller.CreateArticle)                     // Membuat artikel baru
	router.GET("/article/limit/:limit/:offset", controller.GetAllArticles) // Menampilkan artikel dengan paging
	router.GET("/article/:id", controller.GetArticleByID)                  // Menampilkan detail artikel by ID
	router.PUT("/article/:id", controller.UpdateArticle)                   // Memperbarui artikel by ID
	router.DELETE("/article/:id", controller.DeleteArticle)                // Menghapus artikel by ID

	// Tentukan port untuk menjalankan server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Port default
	}

	log.Printf("Server Microservice Article berjalan di port :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
