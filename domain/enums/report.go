package enums

import "slices"

// Urgensi laporan. Disimpan di kolom report_drafts.urgency & cases.urgency.
const (
	UrgencyMendesak      = "mendesak"
	UrgencyTidakMendesak = "tidak_mendesak"
)

// IsUrgency mengecek nilai urgensi.
func IsUrgency(s string) bool { return s == UrgencyMendesak || s == UrgencyTidakMendesak }

// ReportSteps adalah langkah formulir laporan (ReportStep di FE). Disimpan di report_drafts.last_step.
var ReportSteps = []string{"konselor", "kejadian", "bukti", "saksi", "tinjau"}

// IsReportStep mengecek nilai langkah formulir.
func IsReportStep(s string) bool { return slices.Contains(ReportSteps, s) }

// Aturan laporan yang dikonfirmasi user: tepat 3 bukti dan tepat 3 saksi, file maks. 10 MB.
const (
	RequiredEvidence  = 3
	RequiredWitnesses = 3
	MaxEvidenceBytes  = 10 << 20
)
