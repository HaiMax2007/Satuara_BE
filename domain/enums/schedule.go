package enums

// Status slot jadwal. Slot "tersedia" tidak disimpan; status lain disimpan di schedule_slots.status.
const (
	SlotTersedia = "tersedia"
	SlotTerisi   = "terisi"
	SlotDitutup  = "ditutup"
	SlotSelesai  = "selesai"
)

// IsSlotStatus mengecek nilai status slot.
func IsSlotStatus(s string) bool {
	return s == SlotTersedia || s == SlotTerisi || s == SlotDitutup || s == SlotSelesai
}
