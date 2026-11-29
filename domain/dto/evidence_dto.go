package dto

// EvidenceLinkScope membedakan tanda tangan signed URL bukti dari jenis tautan lain (pkg/signedurl).
const EvidenceLinkScope = "evidence"

// EvidenceBasePath adalah path signed URL bukti untuk versi API tertentu. Relatif, supaya lewat proxy FE
// (yang menyisipkan API key), mis. "/api/v1/files/evidence/".
func EvidenceBasePath(version string) string {
	return "/api/" + version + "/files/evidence/"
}

// EvidenceDownload adalah file bukti yang sudah didekripsi untuk dibuka konselor.
type EvidenceDownload struct {
	FileName string
	MimeType string
	Data     []byte
}
