package dto

import "satuara_be/domain/entity"

// Faculty adalah fakultas beserta jumlah konselor yang masih punya slot hari ini.
type Faculty struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	AvailableCounselors int    `json:"availableCounselors"`
}

// Counselor adalah konselor yang bisa dipilih pelapor.
type Counselor struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Unit           string `json:"unit"`
	FacultyID      string `json:"facultyId"`
	SlotsLeftToday int    `json:"slotsLeftToday"`
}

// NewCounselor mengubah entity.Counselor menjadi Counselor. busyToday = slot terpakai hari ini.
func NewCounselor(c *entity.Counselor, busyToday int) Counselor {
	return Counselor{
		ID:             c.ID,
		Name:           c.Name,
		Unit:           c.Unit,
		FacultyID:      c.FacultyID,
		SlotsLeftToday: c.SlotsLeft(busyToday),
	}
}

// UnknownCounselor dipakai bila data konselor sebuah kasus/chat lama sudah tidak ada.
func UnknownCounselor(id string) Counselor {
	return Counselor{ID: id, Name: "Konselor", Unit: "-", FacultyID: "-"}
}
