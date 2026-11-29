package enums

import "slices"

// Tahap kasus, berurutan. Disimpan di kolom cases.stage.
const (
	StageDiterima        = "diterima"
	StageDivalidasi      = "divalidasi"
	StageDitindaklanjuti = "ditindaklanjuti"
	StageSelesai         = "selesai"
)

// Stages adalah urutan tahap kasus.
var Stages = []string{StageDiterima, StageDivalidasi, StageDitindaklanjuti, StageSelesai}

// StageLabel: "divalidasi" → "Divalidasi" (label aktivitas tiket).
var StageLabel = map[string]string{
	StageDiterima:        "Diterima",
	StageDivalidasi:      "Divalidasi",
	StageDitindaklanjuti: "Ditindaklanjuti",
	StageSelesai:         "Selesai",
}

// IsStage mengecek nilai tahap.
func IsStage(s string) bool { return slices.Contains(Stages, s) }
