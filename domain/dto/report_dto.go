package dto

import (
	"time"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/pkg/optional"
	"satuara_be/pkg/validator"
)

// Batas panjang isian laporan (sama dengan maxLength di FE).
const (
	MaxLocation    = 200
	MaxActivity    = 200
	MaxStory       = 5000
	MaxWitnessName = 100
)

// IncidentInput adalah isian kejadian. Urgency nil = belum dipilih.
type IncidentInput struct {
	Location string  `json:"location"`
	Activity string  `json:"activity"`
	Story    string  `json:"story"`
	Urgency  *string `json:"urgency"`
}

// EvidenceFile adalah bukti di draf.
type EvidenceFile struct {
	ID         string    `json:"id"`
	Slot       int       `json:"slot"`
	FileName   string    `json:"fileName"`
	Size       int64     `json:"size"`
	MimeType   string    `json:"mimeType"`
	UploadedAt time.Time `json:"uploadedAt"`
}

// NewEvidenceFile mengubah entity.EvidenceFile menjadi EvidenceFile (nama file sudah didekripsi).
func NewEvidenceFile(e *entity.EvidenceFile, fileName string) EvidenceFile {
	return EvidenceFile{ID: e.ID, Slot: e.Slot, FileName: fileName, Size: e.Size, MimeType: e.MimeType, UploadedAt: e.UploadedAt}
}

// WitnessInput adalah saksi yang diisi pelapor.
type WitnessInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ReportDraft adalah draf laporan milik mahasiswa yang login.
type ReportDraft struct {
	ID             string         `json:"id"`
	FacultyID      *string        `json:"facultyId"`
	CounselorID    *string        `json:"counselorId"`
	Incident       IncidentInput  `json:"incident"`
	Evidence       []EvidenceFile `json:"evidence"`
	Witnesses      []WitnessInput `json:"witnesses"`
	WitnessConsent bool           `json:"witnessConsent"`
	LastStep       string         `json:"lastStep"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

// NewReportDraft membentuk ReportDraft dari draf + isi yang sudah didekripsi.
func NewReportDraft(d *entity.ReportDraft, in entity.Incident, ws []entity.DraftWitness, evidence []EvidenceFile) ReportDraft {
	witnesses := make([]WitnessInput, 0, len(ws))
	for _, w := range ws {
		witnesses = append(witnesses, WitnessInput{Name: w.Name, Email: w.Email})
	}
	if evidence == nil {
		evidence = []EvidenceFile{}
	}
	return ReportDraft{
		ID:             d.ID,
		FacultyID:      d.FacultyID,
		CounselorID:    d.CounselorID,
		Incident:       IncidentInput{Location: in.Location, Activity: in.Activity, Story: in.Story, Urgency: d.Urgency},
		Evidence:       evidence,
		Witnesses:      witnesses,
		WitnessConsent: d.WitnessConsent,
		LastStep:       d.LastStep,
		UpdatedAt:      d.UpdatedAt,
	}
}

// DraftUpdate adalah body PUT /reports/draft (parsial). Field yang tidak dikirim tidak diubah.
type DraftUpdate struct {
	FacultyID      optional.Value[string]         `json:"facultyId"`
	CounselorID    optional.Value[string]         `json:"counselorId"`
	Incident       optional.Value[IncidentInput]  `json:"incident"`
	Witnesses      optional.Value[[]WitnessInput] `json:"witnesses"`
	WitnessConsent optional.Value[bool]           `json:"witnessConsent"`
	LastStep       optional.Value[string]         `json:"lastStep"`
}

// Validate memeriksa batas panjang & nilai enum. Validasinya ringan karena dipanggil autosave saat
// pengguna mengetik; kelengkapan (wajib isi, format email saksi) dicek saat submit.
func (u *DraftUpdate) Validate() error {
	v := validator.New()
	if u.Incident.Set && !u.Incident.Null {
		in := u.Incident.Value
		v.Check(validator.Len(in.Location) <= MaxLocation, "location", "Lokasi maksimal 200 karakter.")
		v.Check(validator.Len(in.Activity) <= MaxActivity, "activity", "Kegiatan maksimal 200 karakter.")
		v.Check(validator.Len(in.Story) <= MaxStory, "story", "Cerita maksimal 5000 karakter.")
		v.Check(in.Urgency == nil || enums.IsUrgency(*in.Urgency), "urgency", "Pilihan urgensi tidak dikenal.")
	}
	if u.Witnesses.Set && !u.Witnesses.Null {
		ws := u.Witnesses.Value
		v.Check(len(ws) <= enums.RequiredWitnesses, "witnesses", "Maksimal 3 saksi.")
		for _, w := range ws {
			v.Check(validator.Len(w.Name) <= MaxWitnessName, "witnesses", "Nama saksi maksimal 100 karakter.")
			v.Check(len(w.Email) <= 254, "witnesses", "Email saksi terlalu panjang.")
		}
	}
	if u.LastStep.Set {
		v.Check(!u.LastStep.Null && enums.IsReportStep(u.LastStep.Value), "lastStep", "Langkah formulir tidak dikenal.")
	}
	return v.Err()
}

// EvidenceUpload adalah file bukti dari form multipart (sudah dibaca handler, maks. 10 MB + 1 byte).
type EvidenceUpload struct {
	Slot     int
	FileName string
	Data     []byte
}

// SubmitReportRequest adalah body POST /reports/draft/submit.
type SubmitReportRequest struct {
	HonestyStatement bool `json:"honestyStatement"`
}

// SubmitReportResult adalah hasil pengiriman laporan.
type SubmitReportResult struct {
	CaseCode string `json:"caseCode"`
}
