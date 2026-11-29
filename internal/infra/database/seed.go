// Package database membuka koneksi PostgreSQL (postgres.go), menyamakan skema (migrate.go), dan mengisi
// data awal: fakultas di semua lingkungan (seed.go) dan data SIMULASI untuk demo (seed_demo.go).
package database

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"satuara_be/domain/entity"
)

// faculties adalah 8 fakultas yang dipakai FE. Diisi di semua lingkungan (data referensi, bukan rahasia).
var faculties = [][2]string{
	{"filkom", "Fakultas Ilmu Komputer"},
	{"ft", "Fakultas Teknik"},
	{"feb", "Fakultas Ekonomi dan Bisnis"},
	{"fh", "Fakultas Hukum"},
	{"fisip", "Fakultas Ilmu Sosial dan Ilmu Politik"},
	{"fk", "Fakultas Kedokteran"},
	{"fp", "Fakultas Pertanian"},
	{"fib", "Fakultas Ilmu Budaya"},
}

// SeedFaculties mengisi fakultas (idempoten).
func SeedFaculties(db *gorm.DB) error {
	for i, f := range faculties {
		row := entity.Faculty{ID: f[0], Name: f[1], SortOrder: i}
		if err := db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
			return fmt.Errorf("seed faculty %s: %w", f[0], err)
		}
	}
	return nil
}
