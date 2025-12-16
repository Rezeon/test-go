package controller

import (
	"article-api/db"
	"article-api/model"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

// validate adalah instance validator yang digunakan untuk memeriksa input request.
var validate *validator.Validate

// statusCheck adalah fungsi validasi kustom yang memastikan 'Status' hanya berisi
// salah satu dari nilai yang diizinkan: "publish", "draft", atau "thrash".
func statusCheck(fl validator.FieldLevel) bool {
	status := fl.Field().String()

	//Daftar status yang diizinkan saat membuat/mengedit artikel
	allowedStatuses := map[string]bool{
		"publish": true,
		"draft":   true,
		"trash":   true,
	}

	// Cek apakah status yang diberikan ada di daftar yang diizinkan
	return allowedStatuses[status]
}

// initValidator menginisialisasi validator dan mendaftarkan aturan validasi kustom.
func InitValidator() {
	validate = validator.New()
	// Daftarkan aturan kustom 'status_check'
	validate.RegisterValidation("status_check", statusCheck)
}

// --- HANDLERS: LOGIKA ENDPOINT API ---

// CreateArticle (POST /article/)
// Menerima data artikel baru dari request, melakukan validasi, dan menyimpannya ke db.DB.
func CreateArticle(c *gin.Context) {
	var input model.Post

	// Coba binding JSON ke struct Post
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON Request tidak valid atau format salah.", "details": err.Error()})
		return
	}

	// Jalankan validasi kustom (panjang min Title/Content/Category, Status Check)
	if err := validate.Struct(input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Validasi field gagal. Periksa min length dan Status.", "details": err.Error()})
		return
	}

	// Set waktu pembuatan dan pembaruan
	now := time.Now()
	input.CreatedDate = now
	input.UpdatedDate = now

	// Simpan record baru ke database
	if result := db.DB.Create(&input); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan article ke database.", "details": result.Error.Error()})
		return
	}

	// Respon berhasil (201 Created)
	c.Status(http.StatusCreated)
}

// GetAllArticles (GET /article/:limit/:offset)
// Mengambil daftar artikel dari database dengan dukungan paging (limit dan offset).
func GetAllArticles(c *gin.Context) {
	limitStr := c.Param("limit")
	offsetStr := c.Param("offset")

	// Konversi dan validasi limit
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	// Konversi dan validasi offset
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	var posts []model.Post // Ganti Post dengan model.Post yang sebenarnya

	// Query database dengan limit, offset, dan urutan tanggal terbaru
	result := db.DB.Limit(limit).Offset(offset).Order("created_date desc").Find(&posts)

	// --- DEBUGGING START ---
	fmt.Printf("DEBUG: Query /article/limit/%d/%d executed.\n", limit, offset)
	fmt.Printf("DEBUG: RowsAffected: %d\n", result.RowsAffected)
	if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
		fmt.Printf("DEBUG: GORM Error: %v\n", result.Error)
		// --- DEBUGGING END ---
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data dari database."})
		return
	}

	// --- DEBUGGING START ---
	if len(posts) > 0 {
		fmt.Printf("DEBUG: Data berhasil ditemukan. Post pertama: %+v\n", posts[0])
	}
	// --- DEBUGGING END ---

	// Jika tidak ada data, kembalikan array kosong
	if len(posts) == 0 {
		c.JSON(http.StatusOK, []model.Post{}) // Ganti Post dengan model.Post
		return
	}

	c.JSON(http.StatusOK, posts)
}

// GetArticleByID (GET /article/:id)
// Mengambil detail satu artikel berdasarkan ID unik.
func GetArticleByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID article tidak valid."})
		return
	}

	var post model.Post

	// Cari artikel berdasarkan ID
	if result := db.DB.First(&post, id); result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Article tidak ditemukan."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data dari database."})
		return
	}

	c.JSON(http.StatusOK, post)
}

// UpdateArticle (PUT /article/:id)
// Memperbarui semua data artikel berdasarkan ID.
func UpdateArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID article tidak valid."})
		return
	}

	// 1. Cari data lama
	var existingPost model.Post
	if result := db.DB.First(&existingPost, id); result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Article yang akan diubah tidak ditemukan."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencari article."})
		return
	}

	// 2. Bind dan Validasi data baru
	var input model.Post
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON Request tidak valid."})
		return
	}

	// Validasi input data baru
	if err := validate.Struct(input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Validasi field gagal. Periksa min length dan Status.", "details": err.Error()})
		return
	}

	// 3. Update field (kecuali ID dan CreatedDate)
	existingPost.Title = input.Title
	existingPost.Content = input.Content
	existingPost.Category = input.Category
	existingPost.Status = input.Status
	existingPost.UpdatedDate = time.Now() // Otomatis diperbarui

	// 4. Simpan perubahan ke database
	if result := db.DB.Save(&existingPost); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan perubahan ke database."})
		return
	}

	// Respon berhasil (200 OK)
	c.Status(http.StatusOK)
}

// DeleteArticle (DELETE /article/:id)
// Menghapus artikel dari database berdasarkan ID.
func DeleteArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID article tidak valid."})
		return
	}

	// Hapus record berdasarkan ID
	result := db.DB.Delete(&model.Post{}, id)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus article dari database."})
		return
	}

	// Jika tidak ada baris yang terpengaruh, berarti artikel tidak ditemukan
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article yang akan dihapus tidak ditemukan."})
		return
	}

	// Respon berhasil (200 OK)
	c.Status(http.StatusOK)
}
