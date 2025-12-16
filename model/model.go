package model

import (
	"time"
)

// --- MODEL DATA: Post (Artikel) ---

// Post merepresentasikan struktur data untuk tabel 'posts' di database.
// Field tag 'gorm' digunakan untuk pemetaan database, sementara 'json' untuk input/output API.
// Tag 'binding' digunakan oleh Gin dan Validator untuk validasi input.
type Post struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`                                          // Kunci utama, otomatis bertambah (Auto Increment).
	Title       string    `gorm:"type:varchar(200);not null" json:"title" binding:"required,min=20,max=200"`   // Judul artikel, wajib, min 20 karakter.
	Content     string    `gorm:"type:text;not null" json:"content" binding:"required,min=200"`                // Isi artikel, wajib, min 200 karakter.
	Category    string    `gorm:"type:varchar(100);not null" json:"category" binding:"required,min=3,max=100"` // Kategori artikel, wajib, min 3 karakter.
	Status      string    `gorm:"type:varchar(100);not null" json:"status" validate:"required,status_check"`   // Status artikel: 'publish', 'draft', atau 'thrash'. Wajib divalidasi kustom.
	CreatedDate time.Time `gorm:"type:datetime" json:"created_date"`                                           // Waktu pembuatan artikel (otomatis oleh Gorm).
	UpdatedDate time.Time `gorm:"type:datetime" json:"updated_date"`                                           // Waktu terakhir pembaruan artikel (otomatis oleh Gorm).
}
