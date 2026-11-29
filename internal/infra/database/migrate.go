package database

import (
	"fmt"

	"gorm.io/gorm"

	"satuara_be/domain/entity"
)

// Migrate menyamakan struktur tabel dengan entity. Aman dijalankan setiap start (hanya menambah).
// Fitur baru: buat entity-nya lalu tambahkan ke daftar di bawah.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&entity.Faculty{},
		&entity.Counselor{},
		&entity.User{},
		&entity.Session{},
		&entity.ReportDraft{},
		&entity.EvidenceFile{},
		&entity.Case{},
		&entity.CaseStageEvent{},
		&entity.CaseActivity{},
		&entity.Witness{},
		&entity.Conversation{},
		&entity.Message{},
		&entity.ScheduleSlot{},
		&entity.AuditLog{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	// Nomor kasus SAT-0001, SAT-0002, ... dari sequence supaya aman saat submit bersamaan.
	if err := db.Exec("CREATE SEQUENCE IF NOT EXISTS case_code_seq START 1").Error; err != nil {
		return fmt.Errorf("create case_code_seq: %w", err)
	}
	return nil
}

// SyncCaseSequence memastikan sequence tidak pernah menghasilkan kode yang sudah dipakai (mis. setelah seed).
func SyncCaseSequence(db *gorm.DB) error {
	// Hanya dinaikkan bila kode terbesar di tabel sudah menyusul sequence; tidak pernah diturunkan.
	return db.Exec(`SELECT setval('case_code_seq', s.m) FROM (
		SELECT MAX(CAST(SUBSTRING(code FROM 5) AS BIGINT)) AS m FROM cases) s
		WHERE s.m IS NOT NULL AND s.m >= (SELECT last_value FROM case_code_seq)`).Error
}
