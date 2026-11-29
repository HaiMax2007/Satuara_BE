package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

var fiberTestConfig = fiber.TestConfig{Timeout: 10 * time.Second}

// TestAccessControl adalah skenario metrik PRD "uji kontrol akses: 100% lulus": peran yang tidak berhak
// tidak dapat membaca identitas, laporan, maupun chat. Milik orang lain → 404, salah peran → 403.
func TestAccessControl(t *testing.T) {
	e := setup(t)

	owner := e.client() // pemilik SAT-0012 (data demo)
	expect(t, "login pemilik", owner.login("mahasiswa.demo@student.ub.ac.id", "Rina Ayu"), http.StatusFound)
	other := e.client()
	expect(t, "login mahasiswa lain", other.login("mahasiswa.asing@student.ub.ac.id", "Asing"), http.StatusFound)
	dewi := e.client() // konselor yang dipilih untuk SAT-0012
	expect(t, "login dewi", dewi.login("dewi.anggraini@ub.ac.id", ""), http.StatusFound)
	bima := e.client() // konselor lain
	expect(t, "login bima", bima.login("bima.santoso@ub.ac.id", ""), http.StatusFound)
	admin := e.client()
	expect(t, "login admin", admin.login("admin.satuara@ub.ac.id", "Admin"), http.StatusFound)
	anon := e.client()

	tests := []struct {
		name string
		who  *client
		path string
		want int
	}{
		{"pemilik membuka kasusnya", owner, "/api/v1/cases/SAT-0012", 200},
		{"mahasiswa lain membuka kasus orang", other, "/api/v1/cases/SAT-0012", 404},
		{"mahasiswa lain membuka chat tiket orang", other, "/api/v1/conversations/conv-sat-0012/messages", 404},
		{"mahasiswa lain membuka chat didengar orang", other, "/api/v1/conversations/conv-listening-demo/messages", 404},
		{"daftar kasus mahasiswa lain kosong", other, "/api/v1/cases", 200},
		{"konselor terpilih membuka tiket", dewi, "/api/v1/counselor/tickets/SAT-0012", 200},
		{"konselor lain membuka tiket", bima, "/api/v1/counselor/tickets/SAT-0012", 404},
		{"konselor lain membuka chat tiket", bima, "/api/v1/conversations/conv-sat-0012/messages", 404},
		{"konselor membuka tracker pelapor", dewi, "/api/v1/cases/SAT-0012", 403},
		{"konselor membuka draf pelapor", dewi, "/api/v1/reports/draft", 403},
		{"mahasiswa ke dasbor konselor", owner, "/api/v1/counselor/tickets", 403},
		{"mahasiswa ke log audit konselor", owner, "/api/v1/counselor/audit-log", 403},
		{"mahasiswa ke admin", owner, "/api/v1/admin/counselors", 403},
		{"konselor ke admin", dewi, "/api/v1/admin/counselors", 403},
		{"admin membuka kasus", admin, "/api/v1/cases/SAT-0012", 403},
		{"admin membuka tiket", admin, "/api/v1/counselor/tickets/SAT-0012", 403},
		{"admin membuka chat", admin, "/api/v1/conversations/conv-sat-0012/messages", 403},
		{"tanpa login: kasus", anon, "/api/v1/cases", 401},
		{"tanpa login: tiket", anon, "/api/v1/counselor/tickets", 401},
		{"tanpa login: chat", anon, "/api/v1/conversations", 401},
	}
	for _, tt := range tests {
		expect(t, tt.name, tt.who.get(tt.path), tt.want)
	}

	if got := other.get("/api/v1/cases").json(t)["data"].([]any); len(got) != 0 {
		t.Errorf("mahasiswa lain melihat %d kasus; want 0", len(got))
	}

	// Detail tiket tidak memuat identitas pelapor.
	detail := string(dewi.get("/api/v1/counselor/tickets/SAT-0012").body)
	for _, leak := range []string{"u_demo_mahasiswa", "mahasiswa.demo", "ownerUserId", "Rina"} {
		if strings.Contains(detail, leak) {
			t.Errorf("detail tiket membocorkan identitas pelapor (%q)", leak)
		}
	}

	// Cookie sesi yang disalin ke perangkat lain ditolak.
	thief := e.client()
	thief.cookies["satuara_session"] = owner.cookies["satuara_session"]
	expect(t, "sesi dicuri ke perangkat lain", thief.get("/api/v1/auth/me"), 401)
	expect(t, "pemilik tetap login", owner.get("/api/v1/auth/me"), 200)

	// Tanpa API key endpoint data ditolak, walau sesi & perangkat valid.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cases", nil)
	for k, v := range owner.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	resp, err := e.app.Fiber.Test(req, fiberTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("tanpa API key: status = %d; want 403", resp.StatusCode)
	}
}

// TestSubmitRules: tepat 3 bukti, tepat 3 saksi, consent wajib, konselor jeda → 409, lalu alur saksi.
func TestSubmitRules(t *testing.T) {
	e := setup(t)
	s := e.client()
	expect(t, "login", s.login("budi.uji@student.ub.ac.id", "Budi"), http.StatusFound)

	expect(t, "pilih konselor", s.send(http.MethodPut, "/api/v1/reports/draft", map[string]any{
		"facultyId": "filkom", "counselorId": "k-bima",
		"incident":  map[string]any{"location": "Gedung F", "activity": "Rapat", "story": "Cerita", "urgency": "tidak_mendesak"},
		"witnesses": []map[string]string{{"name": "A", "email": "a@contoh.com"}, {"name": "B", "email": "a@contoh.com"}},
	}), 200)

	r := s.send(http.MethodPost, "/api/v1/reports/draft/submit", map[string]any{"honestyStatement": true})
	expect(t, "submit belum lengkap", r, 422)
	fields := r.json(t)["error"].(map[string]any)["fields"].(map[string]any)
	for _, f := range []string{"evidence", "witnesses", "witnessConsent"} {
		if _, ok := fields[f]; !ok {
			t.Errorf("fields tidak memuat %q: %v", f, fields)
		}
	}

	png := append([]byte("\x89PNG\r\n\x1a\n"), []byte("uji")...)
	for _, slot := range []string{"1", "2", "3"} {
		expect(t, "unggah slot "+slot, s.upload(slot, png), 200)
	}
	expect(t, "lengkapi saksi & consent", s.send(http.MethodPut, "/api/v1/reports/draft", map[string]any{
		"witnesses": []map[string]string{
			{"name": "Saksi A", "email": "a@contoh.com"}, {"name": "Saksi B", "email": "b@contoh.com"}, {"name": "Saksi C", "email": "c@contoh.com"},
		},
		"witnessConsent": true,
	}), 200)

	// Konselor menjeda penerimaan → 409, draf tetap ada.
	if err := e.db.Exec("UPDATE counselors SET accepting = false WHERE id = 'k-bima'").Error; err != nil {
		t.Fatal(err)
	}
	r = s.send(http.MethodPost, "/api/v1/reports/draft/submit", map[string]any{"honestyStatement": true})
	expect(t, "konselor jeda", r, 409)
	if code := r.errCode(t); code != "counselor_unavailable" {
		t.Errorf("kode = %q; want counselor_unavailable", code)
	}
	if err := e.db.Exec("UPDATE counselors SET accepting = true WHERE id = 'k-bima'").Error; err != nil {
		t.Fatal(err)
	}

	r = s.send(http.MethodPost, "/api/v1/reports/draft/submit", map[string]any{"honestyStatement": true})
	expect(t, "submit lengkap", r, 200)
	code, _ := r.json(t)["data"].(map[string]any)["caseCode"].(string)
	if !strings.HasPrefix(code, "SAT-") || code <= "SAT-0012" {
		t.Errorf("caseCode = %q; want SAT- setelah data demo", code)
	}

	// Email saksi: 3 email, tanpa kode kasus maupun isi kasus.
	var links []string
	for range 50 {
		if len(e.mailer.all()) >= 3 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	for _, m := range e.mailer.all() {
		if strings.Contains(m.Text, code) || strings.Contains(m.Text, "Cerita") || strings.Contains(m.Text, "Budi") {
			t.Errorf("email saksi membocorkan kasus/pelapor: %q", m.Text)
		}
		if i := strings.Index(m.Text, "http://fe.test/saksi/"); i >= 0 {
			links = append(links, strings.Fields(m.Text[i:])[0])
		}
	}
	if len(links) != 3 {
		t.Fatalf("link saksi = %d; want 3", len(links))
	}
	token := strings.TrimPrefix(links[0], "http://fe.test/saksi/")
	w := e.client()
	sig := "data:image/png;base64,iVBORw0KGgpzaWc="
	expect(t, "saksi tanda tangan", w.send(http.MethodPost, "/api/v1/witness/sign/"+token,
		map[string]any{"fullName": "Saksi A", "signature": sig, "consentToContact": false}), 204)
	r = w.send(http.MethodPost, "/api/v1/witness/sign/"+token, map[string]any{"fullName": "Saksi A", "signature": sig, "consentToContact": false})
	expect(t, "token sekali pakai", r, 410)

	got := s.get("/api/v1/cases/" + code).json(t)["data"].(map[string]any)
	signed := 0
	for _, ws := range got["witnesses"].([]any) {
		if ws.(map[string]any)["signed"].(bool) {
			signed++
		}
	}
	if signed != 1 {
		t.Errorf("saksi bertanda tangan = %d; want 1", signed)
	}
}
