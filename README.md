Article Microservice API (Golang)

Proyek ini adalah implementasi microservice sederhana untuk mengelola Artikel yang saya buat 1 file saja agar ringkas, dibuat menggunakan Golang dengan framework Gin dan ORM GORM. Proyek ini dibangun untuk memenuhi kriteria uji coba Backend - Sharing Vision 2023.

Fitur Utama

Aplikasi menyediakan fungsionalitas CRUD (Create, Read, Update, Delete) untuk entitas artikel dengan fitur-fitur berikut:

Paging: Dukungan untuk menampilkan daftar artikel dengan parameter limit dan offset.

Database: Menggunakan MySQL.

Validasi Input: Validasi ketat pada request POST dan PUT untuk menjaga integritas data.

Migrasi Otomatis: Skema tabel posts dibuat otomatis saat aplikasi startup menggunakan GORM AutoMigrate.

No

URL

Method

Deskripsi

1

/article/

POST

Membuat artikel baru.

2

/article/:limit/:offset

GET

Menampilkan semua artikel dengan paging.

3

/article/:id

GET

Menampilkan detail artikel berdasarkan ID.

4

/article/:id

PUT

Memperbarui data artikel.

5

/article/:id

DELETE

Menghapus artikel.

Validasi Data (Persyaratan Tambahan)

Validasi berikut diimplementasikan pada request POST dan PUT sebelum data disimpan:

Field

Aturan Validasi

title

Wajib diisi, minimal 20 karakter.

content

Wajib diisi, minimal 200 karakter.

category

Wajib diisi, minimal 3 karakter.

status

Wajib diisi, harus salah satu dari: "publish", "draft", atau "thrash".

Prasyarat

Pastikan Anda telah menginstal hal-hal berikut di lingkungan Anda:

Go Language: Versi 1.18 atau lebih baru.

MySQL Server: Server database MySQL yang berjalan.

Database Kosong: Buat database bernama article di MySQL Anda.

Setup dan Instalasi Proyek

Ikuti langkah-langkah ini untuk menyiapkan dan menjalankan proyek secara lokal:

1. Inisialisasi Modul Go

Buka terminal di direktori proyek, lalu inisialisasi modul Go:

go mod init article-api
# Atau gunakan nama modul Anda sendiri, misal: go mod init [github.com/user/article-api](https://github.com/user/article-api)


2. Instalasi Dependencies

Instal semua paket yang diperlukan Gin, GORM, MySQL Driver, Validator:

go get [github.com/gin-gonic/gin](https://github.com/gin-gonic/gin) gorm.io/gorm gorm.io/driver/mysql [github.com/go-playground/validator/v10](https://github.com/go-playground/validator/v10)


3. Konfigurasi Database

Buka file main.go dan pastikan DSN (Data Source Name) di fungsi initDB() sesuai dengan kredensial MySQL Anda.

Jika Anda menggunakan pengguna root tanpa password (umum di lingkungan lokal), DSN sudah diatur dengan benar:

dsn := "root:@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"


Jika Anda menggunakan password, ubah menjadi root:PASSWORD_ANDA@tcp...

4. Menjalankan Server

Jalankan aplikasi Go dari terminal:

go run main.go


Server akan berjalan di http://localhost:8080.

Pengujian API

Gunakan Postman untuk menguji semua endpoint yang tersedia.

Impor Koleksi: Anda dapat menggunakan referensi di file postman_collection.md yang berisi detail setiap request (URL, metode, dan body JSON).

Pengujian Paging: Uji GET /article/limit/:limit/:offset setelah Anda membuat beberapa artikel untuk memverifikasi fungsionalitas paging.# test-go
