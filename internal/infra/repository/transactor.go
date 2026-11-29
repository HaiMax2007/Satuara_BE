// Package repository berisi implementasi GORM untuk interface repository di domain/contracts.
// Satu file per entity; semua query memakai parameter (tanpa menyambung string dari input pengguna).
package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"satuara_be/domain/contracts"
)

// txKey adalah kunci untuk menyimpan transaksi (*gorm.DB) di dalam context.
// Tipenya privat supaya tidak bisa bentrok dengan nilai lain di context.
type txKey struct{}

// forUpdate = SELECT ... FOR UPDATE: baris yang dibaca dikunci sampai transaksi selesai.
// Hanya berarti jika dipakai di dalam transaksi.
var forUpdate = clause.Locking{Strength: "UPDATE"}

type transactor struct {
	db *gorm.DB
}

// NewTransactor membuat Transactor berbasis GORM. Tipe kembaliannya interface contracts.Transactor.
func NewTransactor(db *gorm.DB) contracts.Transactor {
	return &transactor{db: db}
}

// WithinTransaction membuka transaksi, lalu menitipkannya di ctx yang dioper ke fn.
// Repository mengambil transaksi itu lewat conn(ctx, ...), jadi service tidak perlu mengenal *gorm.DB.
// Jika ctx sudah berada di dalam transaksi, fn langsung dijalankan di transaksi yang sama.
func (t *transactor) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// conn mengembalikan koneksi yang harus dipakai repository:
// transaksi yang dititipkan di ctx (jika ada), atau koneksi biasa.
func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db.WithContext(ctx)
}

// findOne menjalankan query First. "Tidak ditemukan" diubah menjadi notFound (errx milik entity itu),
// error lain dibungkus dengan nama operasi op.
func findOne[T any](q *gorm.DB, notFound error, op string) (*T, error) {
	var out T
	if err := q.First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, notFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &out, nil
}

// countBy menjalankan "SELECT key, COUNT(*) ... GROUP BY key" dan mengembalikan map key → jumlah.
func countBy(q *gorm.DB, keyCol, op string) (map[string]int, error) {
	var rows []struct {
		K string
		N int
	}
	if err := q.Select(keyCol + " AS k, COUNT(*) AS n").Group(keyCol).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.K] = r.N
	}
	return out, nil
}

// wrap membungkus error GORM dengan nama operasi (nil tetap nil).
func wrap(err error, op string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
