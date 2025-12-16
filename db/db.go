package db

import (
	"article-api/model"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB adalah instance koneksi global ke database (MySQL)
var DB *gorm.DB

// --- FUNGSI UTILITY: KONEKSI DATABASE & MIGRASI ---

// initDB berfungsi untuk membuat koneksi ke MySQL dan memastikan tabel 'posts' telah
// terbuat atau diperbarui (migrasi otomatis) berdasarkan model 'Post'.
func InitDB() {
	// DSN (Data Source Name): Konfigurasi koneksi database.
	// PASTIKAN DSN INI SESUAI dengan pengaturan MySQL lokal Anda.
	// KARENA PASSWORD KOSONG, FORMAT DSN MENJADI: "username:@tcp(host:port)/dbname?..."
	dsn := "root:@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		// Jika koneksi gagal, hentikan aplikasi
		log.Fatalf("Gagal terhubung ke database article: %v", err)
	}

	// Lakukan migrasi otomatis untuk membuat/memperbarui tabel 'posts'
	err = DB.AutoMigrate(&model.Post{})
	if err != nil {
		log.Fatalf("Gagal melakukan migrasi tabel posts: %v", err)
	}
	log.Println("Database 'article' dan tabel 'posts' siap digunakan.")
}
