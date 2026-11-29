#!/usr/bin/env bash
# Uji E2E SATUARA BE terhadap stack dev yang sedang berjalan (http://localhost:4010).
# Pemakaian: bash e2e.sh <path .env> <folder kerja>
set -u
# Interpreter Python untuk membaca JSON (python3 di Linux/macOS, py di Windows).
PY=$(for c in python3 python py; do if command -v "$c" >/dev/null && "$c" -c "import json" >/dev/null 2>&1; then echo "$c"; break; fi; done)
[ -n "$PY" ] || { echo "Python tidak ditemukan"; exit 1; }
ENV_FILE="$1"; WORK="$2"; mkdir -p "$WORK"; cd "$WORK" || exit 1
rm -f jar_* *.json *.bin
BASE=http://localhost:4010
KEY=$(grep '^API_KEYS=' "$ENV_FILE" | head -1 | cut -d= -f2- | cut -d, -f1 | cut -d: -f2-)
PASS=0; FAIL=0
ok()   { PASS=$((PASS+1)); echo "  ✔ $1"; }
bad()  { FAIL=$((FAIL+1)); echo "  ✘ $1"; }
check(){ if [ "$2" = "$3" ]; then ok "$1 ($2)"; else bad "$1: dapat $2, harap $3"; fi; }
# req <jar> <method> <path> [curl args...] → body di out.json, status di $S
req() { local jar=$1 m=$2 p=$3; shift 3
  S=$(curl -s -o out.json -w '%{http_code}' -X "$m" -H "X-API-Key: $KEY" -b "jar_$jar" -c "jar_$jar" "$@" "$BASE$p"); }
json() { "$PY" -c "import json,sys; d=json.load(open('out.json',encoding='utf-8')); print(eval(sys.argv[1]))" "$1" 2>/dev/null; }
login(){ local jar=$1 email=$2 name=${3:-}
  S=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -X POST -H "X-API-Key: $KEY" -b "jar_$jar" -c "jar_$jar" \
      --data-urlencode "email=$email" --data-urlencode "name=$name" --data-urlencode "next=/beranda" "$BASE/api/v1/auth/demo"); }

echo "== Health, API key, versi"
S=$(curl -s -o out.json -w '%{http_code}' $BASE/api/health); check "health tanpa key" "$S" 200
S=$(curl -s -o out.json -w '%{http_code}' $BASE/api/v1/faculties); check "tanpa X-API-Key" "$S" 403; check "kode invalid_api_key" "$(json "d['error']['code']")" invalid_api_key
S=$(curl -s -o out.json -w '%{http_code}' -H "X-API-Key: salah-salah-salah-salah-salah-salah-1" $BASE/api/v1/faculties); check "X-API-Key salah" "$S" 403
req anon GET /api/v1/faculties; check "key benar, belum login" "$S" 401
S=$(curl -s -o /dev/null -w '%{http_code}' -H "X-API-Key: $KEY" $BASE/api/v9/faculties); check "versi tidak aktif v9" "$S" 404
H=$(curl -s -D - -o /dev/null -H "X-API-Key: $KEY" $BASE/api/v2/auth/demo | tr -d '\r' | grep -i '^x-api-version' | awk '{print $2}'); check "header X-API-Version v2" "$H" v2
S=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -X POST -H "X-API-Key: $KEY" --data-urlencode "preset=mahasiswa" \
    -d "next=%2F%2Fevil.com" "$BASE/api/v1/auth/demo")  # di-encode: Git Bash mengubah argumen //x menjadi /x
check "open redirect ditolak" "$S" "302 http://localhost:3000/beranda"
echo "== Login Google (OAuth)"
H=$(curl -s -D - -o /dev/null -H "X-API-Key: $KEY" -c jar_oauth "$BASE/api/v1/auth/oauth/login?next=/lapor" | tr -d '\r' | grep -i '^location' | awk '{print $2}')
case "$H" in
  https://accounts.google.com/*code_challenge_method=S256*) ok "redirect ke Google + PKCE S256" ;;
  http://localhost:3000/login?error=oauth_unavailable) ok "GOOGLE_CLIENT_ID kosong → /login?error=oauth_unavailable" ;;
  *) bad "redirect login Google: $H" ;;
esac
case "$H" in https://accounts.google.com/*)
  grep -q satuara_oauth jar_oauth && ok "cookie flow satuara_oauth dipasang" || bad "cookie flow tidak ada"
  for p in state= nonce= code_challenge= prompt=select_account; do
    case "$H" in *"$p"*) ok "parameter $p" ;; *) bad "parameter $p tidak ada" ;; esac
  done ;;
esac
S=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -H "X-API-Key: $KEY" "$BASE/api/v1/auth/oauth/callback?code=x&state=palsu")
check "callback tanpa cookie flow" "$S" "302 http://localhost:3000/login?error=session_expired"
S=$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -H "X-API-Key: $KEY" "$BASE/api/v1/auth/oauth/callback?error=access_denied")
check "dibatalkan di Google" "$S" "302 http://localhost:3000/login?error=access_denied"

echo "== Login mahasiswa (akun demo, development)"
login stu mahasiswa.uji@student.ub.ac.id "Budi Santoso"; check "login mahasiswa → 302 ke FE" "$S" "302 http://localhost:3000/beranda"
grep -q satuara_device jar_stu && ok "cookie satuara_device diterbitkan" || bad "cookie device tidak ada"
grep -q satuara_session jar_stu && ok "cookie satuara_session diterbitkan" || bad "cookie sesi tidak ada"
req stu GET /api/v1/auth/me; check "/auth/me" "$S" 200; check "role" "$(json "d['data']['role']")" mahasiswa; check "inisial" "$(json "d['data']['initials']")" BS
login bad orang@gmail.com; check "email non-UB ditolak" "${S%% *}" 403

echo "== Fakultas & konselor"
req stu GET /api/v1/faculties; check "faculties" "$S" 200; check "jumlah fakultas" "$(json "len(d['data'])")" 8
req stu GET /api/v1/faculties/filkom/counselors; check "konselor filkom" "$S" 200
check "termasuk ULTKSP" "$(json "any(c['facultyId']=='*' for c in d['data'])")" True
check "Yoga (jeda) slotsLeftToday 0" "$(json "[c['slotsLeftToday'] for c in d['data'] if c['id']=='k-yoga'][0]")" 0
req stu GET /api/v1/faculties/tidakada/counselors; check "fakultas tidak dikenal" "$S" 404

echo "== Draf laporan"
req stu GET /api/v1/reports/draft; check "draf kosong" "$(json "d['data']")" None
req stu PUT /api/v1/reports/draft -H 'Content-Type: application/json' -d '{"facultyId":"filkom","counselorId":"k-bima","lastStep":"kejadian"}'
check "simpan draf" "$S" 200; check "counselorId" "$(json "d['data']['counselorId']")" k-bima
req stu PUT /api/v1/reports/draft -H 'Content-Type: application/json' -d '{"counselorId":"k-ft-1"}'
check "konselor fakultas lain ditolak" "$S" 422; check "fields.counselorId" "$(json "'counselorId' in d['error']['fields']")" True
req stu PUT /api/v1/reports/draft -H 'Content-Type: application/json' -d '{"incident":{"location":"Gedung F","activity":"Rapat himpunan","story":"Cerita uji E2E (simulasi).","urgency":"mendesak"},"witnesses":[{"name":"Saksi Satu","email":"saksi1@contoh.com"},{"name":"Saksi Dua","email":"saksi2@contoh.com"},{"name":"Saksi Tiga","email":"saksi3@contoh.com"}],"witnessConsent":true,"lastStep":"tinjau"}'
check "isi kejadian & saksi" "$S" 200; check "cerita tersimpan (terdekripsi)" "$(json "d['data']['incident']['story']")" "Cerita uji E2E (simulasi)."
req stu POST /api/v1/reports/draft/submit -H 'Content-Type: application/json' -d '{"honestyStatement":false}'
check "submit tanpa bukti" "$S" 422; check "fields evidence & honesty" "$(json "sorted(k for k in d['error']['fields'])")" "['evidence', 'honestyStatement']"

printf '\x89PNG\r\n\x1a\n%s' "bukti-uji-png" > b1.bin; printf '%%PDF-1.4\n%s' "bukti uji pdf" > b2.bin; printf '\xff\xd8\xff\xe0%s' "bukti-uji-jpg" > b3.bin
printf 'MZ bukan gambar' > bad.bin
req stu POST /api/v1/reports/draft/evidence -F slot=1 -F "file=@bad.bin;filename=virus.png;type=image/png"; check "file palsu (bukan PNG asli) ditolak" "$S" 422
for i in 1 2 3; do req stu POST /api/v1/reports/draft/evidence -F slot=$i -F "file=@b$i.bin;filename=bukti-$i.dat"; check "unggah bukti slot $i" "$S" 200; done
check "mime slot 3 terdeteksi" "$(json "d['data']['mimeType']")" image/jpeg
EV1=$(curl -s -H "X-API-Key: $KEY" -b jar_stu $BASE/api/v1/reports/draft | "$PY" -c "import json,sys; print(json.load(sys.stdin)['data']['evidence'][0]['id'])")
req stu POST /api/v1/reports/draft/evidence -F slot=1 -F "file=@b1.bin;filename=ganti.png"; check "ganti bukti slot 1" "$S" 200
req stu GET /api/v1/reports/draft; check "tetap 3 bukti" "$(json "len(d['data']['evidence'])")" 3
check "bukti lama terganti" "$(json "'$EV1' in [e['id'] for e in d['data']['evidence']]")" False

echo "== Submit"
req stu POST /api/v1/reports/draft/submit -H 'Content-Type: application/json' -d '{"honestyStatement":true}'
check "submit laporan" "$S" 200; CODE=$(json "d['data']['caseCode']"); echo "    kode kasus: $CODE"
req stu GET /api/v1/reports/draft; check "draf terhapus setelah submit" "$(json "d['data']")" None
req stu GET /api/v1/cases/$CODE; check "detail kasus" "$S" 200; check "tahap" "$(json "d['data']['stage']")" diterima
check "3 saksi tersamar" "$(json "[w['maskedEmail'] for w in d['data']['witnesses']]")" "['s***@contoh.com', 's***@contoh.com', 's***@contoh.com']"
CONV=$(json "d['data']['conversationId']")
req stu GET /api/v1/conversations/$CONV/messages; check "sapaan konselor otomatis" "$(json "d['data'][0]['sender']")" konselor
req stu POST /api/v1/conversations/$CONV/messages -H 'Content-Type: application/json' -d '{"body":"  Halo Kak, ini pesan uji.  "}'
check "kirim pesan" "$S" 200; check "pengirim dari sesi" "$(json "d['data']['sender']")" pelapor; LAST=$(json "d['data']['sentAt']")
req stu GET "/api/v1/conversations/$CONV/messages?after=$LAST"; check "polling after → kosong" "$(json "len(d['data'])")" 0
req stu GET "/api/v1/conversations/$CONV/messages?after=kemarin"; check "after tidak valid" "$S" 422
req stu POST /api/v1/conversations/listening; check "chat didengar dulu" "$S" 200; LCONV=$(json "d['data']['id']")
req stu POST /api/v1/conversations/listening; check "listening idempoten" "$(json "d['data']['id']")" "$LCONV"

echo "== Kontrol akses antar mahasiswa"
login stu2 mahasiswa.lain2@student.ub.ac.id "Citra"
req stu2 GET /api/v1/cases/$CODE; check "kasus orang lain → 404" "$S" 404
req stu2 GET /api/v1/conversations/$CONV/messages; check "chat orang lain → 404" "$S" 404
req stu2 GET /api/v1/counselor/tickets; check "mahasiswa ke endpoint konselor → 403" "$S" 403

echo "== Device key: cookie sesi dicuri ke perangkat lain"
SESS=$(awk '$6=="satuara_session"{print $7}' jar_stu)
S=$(curl -s -o /dev/null -w '%{http_code}' -H "X-API-Key: $KEY" -H "Cookie: satuara_session=$SESS" $BASE/api/v1/auth/me); check "sesi tanpa device asli → 401" "$S" 401

echo "== Saksi"
sleep 2
TOKEN=$(docker compose -f "$(dirname "$ENV_FILE")/compose.dev.yaml" logs api --since 3m 2>/dev/null | grep -o '/saksi/[A-Za-z0-9_-]*' | tail -1 | cut -d/ -f3)
[ -n "$TOKEN" ] && ok "link saksi tercetak di log (SMTP kosong)" || bad "link saksi tidak ditemukan di log"
req wit GET /api/v1/witness/sign/$TOKEN; check "status tautan" "$(json "d['data']['status']")" aktif
SIG="data:image/png;base64,$(printf '\x89PNG\r\n\x1a\nttd' | base64 -w0)"
req wit POST /api/v1/witness/sign/$TOKEN -H 'Content-Type: application/json' -d "{\"fullName\":\"Saksi Tiga\",\"signature\":\"$SIG\",\"consentToContact\":true}"; check "tanda tangan saksi" "$S" 204
req wit POST /api/v1/witness/sign/$TOKEN -H 'Content-Type: application/json' -d "{\"fullName\":\"Saksi Tiga\",\"signature\":\"$SIG\",\"consentToContact\":true}"; check "token hangus → 410" "$S" 410
req wit GET /api/v1/witness/sign/$TOKEN; check "status terpakai" "$(json "d['data']['status']")" terpakai
req wit GET /api/v1/witness/sign/tidak-ada; check "token tidak dikenal" "$S" 404

echo "== Konselor (Bima, dipilih pelapor)"
login bima bima.santoso@ub.ac.id; check "login konselor → /konselor" "$S" "302 http://localhost:3000/konselor"
req bima GET /api/v1/auth/me; check "me konselor + data konselor" "$(json "d['data']['counselor']['id']")" k-bima
req bima GET /api/v1/counselor/tickets; check "daftar tiket memuat kasus baru" "$(json "'$CODE' in [t['code'] for t in d['data']]")" True
check "saksi 1/3 bertanda tangan" "$(json "[t['witnessesSigned'] for t in d['data'] if t['code']=='$CODE'][0]")" 1; check "pesan belum dibaca" "$(json "[t['unreadMessages'] for t in d['data'] if t['code']=='$CODE'][0]")" 1
req bima GET /api/v1/counselor/tickets/summary; check "ringkasan urgent ≥1" "$(json "d['data']['urgent']>=1")" True
req bima GET /api/v1/counselor/tickets/$CODE; check "detail tiket" "$S" 200
check "tanpa identitas pelapor" "$(json "'owner' in str(d).lower() or 'mahasiswa.uji' in str(d)")" False
EVURL=$(json "d['data']['evidence'][0]['url']"); check "aktivitas mendesak" "$(json "[a['label'] for a in d['data']['activity']][-2:]")" "['Ditandai mendesak oleh pelapor', 'Laporan masuk']"
S=$(curl -s -o ev.bin -w '%{http_code}' -H "X-API-Key: $KEY" -b jar_bima "$BASE$EVURL"); check "unduh bukti (signed URL, dekripsi)" "$S" 200
cmp -s ev.bin b1.bin && ok "isi bukti sama dengan aslinya" || bad "isi bukti berbeda"
S=$(curl -s -o /dev/null -w '%{http_code}' -H "X-API-Key: $KEY" -b jar_bima "$BASE${EVURL%sig=*}sig=00"); check "signed URL dirusak → 403" "$S" 403
req bima PATCH /api/v1/counselor/tickets/$CODE/stage -H 'Content-Type: application/json' -d '{"stage":"divalidasi"}'
check "ubah tahap" "$(json "d['data']['stage']")" divalidasi; check "aktivitas tahap" "$(json "d['data']['activity'][0]['label']")" "Tahap: Divalidasi"
req bima PATCH /api/v1/counselor/tickets/$CODE/stage -H 'Content-Type: application/json' -d '{"stage":"ngawur"}'; check "tahap tidak dikenal" "$S" 422
req stu GET /api/v1/cases/$CODE; check "pelapor melihat riwayat tahap" "$(json "[h['stage'] for h in d['data']['stageHistory']]")" "['diterima', 'divalidasi']"
req bima GET /api/v1/counselor/schedule; check "jadwal minggu ini" "$S" 200; WS=$(json "d['data']['weekStart']")
check "slot hari pertama (lewati 12.00)" "$(json "[s['time'] for s in d['data']['days'][0]['slots']]")" "['09:00', '10:00', '11:00', '13:00', '14:00']"
SLOT="${WS}T13:00"
req bima PUT /api/v1/counselor/schedule/slots/$SLOT -H 'Content-Type: application/json' -d "{\"status\":\"terisi\",\"caseCode\":\"$CODE\",\"mode\":\"daring\",\"note\":\"Sesi awal\"}"
check "jadwalkan sesi" "$S" 200
req stu GET /api/v1/conversations/$CONV/messages; check "info jadwal masuk ke chat pelapor" "$(json "d['data'][-1]['body'].startswith('Sesi konseling dijadwalkan:')")" True
req bima PUT /api/v1/counselor/schedule/slots/2026-13-40T99:00 -H 'Content-Type: application/json' -d '{"status":"ditutup"}'; check "id slot tidak valid" "$S" 422
req bima GET /api/v1/counselor/settings; check "pengaturan" "$(json "d['data']['dailyQuota']")" 5
req bima PUT /api/v1/counselor/settings -H 'Content-Type: application/json' -d '{"accepting":true,"dailyQuota":9,"workDays":[1,6],"startHour":16,"endHour":9,"modes":[],"offlineLocation":"","greeting":"","notify":{"newReport":true,"urgent":true,"newMessage":true,"dailyDigest":false}}'
check "validasi pengaturan (semua field)" "$(json "sorted(d['error']['fields'])")" "['dailyQuota', 'endHour', 'modes', 'workDays']"
req bima GET /api/v1/counselor/audit-log; check "log audit tercatat" "$(json "'Membuka detail tiket' in [a['action'] for a in d['data']]")" True

echo "== Konselor lain tidak bisa melihat tiket Bima"
login dewi dewi.anggraini@ub.ac.id
req dewi GET /api/v1/counselor/tickets/$CODE; check "tiket konselor lain → 404" "$S" 404
req dewi GET /api/v1/conversations/$CONV/messages; check "chat tiket konselor lain → 404" "$S" 404
req dewi GET /api/v1/counselor/tickets; check "Dewi melihat 5 tiket demo" "$(json "len(d['data'])")" 5
check "urutan: mendesak dulu" "$(json "d['data'][0]['code']")" SAT-0012

echo "== Admin"
login adm admin.satuara@ub.ac.id "Admin Unit"; check "login admin → /admin" "$S" "302 http://localhost:3000/admin"
req adm GET /api/v1/admin/counselors; check "daftar akun konselor" "$S" 200
NEWMAIL="konselor.uji.$RANDOM@filkom.ub.ac.id"
req adm POST /api/v1/admin/counselors -H 'Content-Type: application/json' -d "{\"name\":\"Konselor Uji\",\"email\":\"$NEWMAIL\",\"facultyId\":\"filkom\",\"dailyQuota\":4}"
check "tambah konselor → 201" "$S" 201; NEWID=$(json "d['data']['id']"); check "status diundang" "$(json "d['data']['status']")" diundang
req adm POST /api/v1/admin/counselors -H 'Content-Type: application/json' -d "{\"name\":\"Konselor Uji\",\"email\":\"$NEWMAIL\",\"facultyId\":\"filkom\",\"dailyQuota\":4}"; check "email ganda → 409" "$S" 409
check "kode email_taken" "$(json "d['error']['code']")" email_taken
req adm POST /api/v1/admin/counselors -H 'Content-Type: application/json' -d '{"name":"Ab","email":"x@gmail.com","facultyId":"zzz","dailyQuota":0}'
check "validasi admin (semua field)" "$(json "sorted(d['error']['fields'])")" "['dailyQuota', 'email', 'facultyId', 'name']"
req stu GET /api/v1/faculties/filkom/counselors; check "konselor diundang belum tampil" "$(json "'$NEWID' in [c['id'] for c in d['data']]")" False
login newc "$NEWMAIL"; check "login pertama konselor undangan" "${S%% *}" 302
req adm GET /api/v1/admin/counselors; check "status jadi aktif" "$(json "[c['status'] for c in d['data'] if c['id']=='$NEWID'][0]")" aktif
req adm PATCH /api/v1/admin/counselors/$NEWID -H 'Content-Type: application/json' -d '{"status":"nonaktif"}'; check "nonaktifkan" "$(json "d['data']['status']")" nonaktif
req newc GET /api/v1/auth/me; check "sesi konselor nonaktif dicabut" "$S" 401
login newc "$NEWMAIL"; check "konselor nonaktif tidak bisa login" "${S%% *}" 403
req stu GET /api/v1/admin/counselors; check "mahasiswa ke admin → 403" "$S" 403

echo "== Sesi per perangkat"
login stu mahasiswa.uji@student.ub.ac.id "Budi Santoso"   # login ulang di perangkat yang sama
login stu3 mahasiswa.uji@student.ub.ac.id "Budi Santoso"  # perangkat lain
req stu POST /api/v1/auth/sessions/revoke-others; check "revoke-others" "$S" 204
req stu3 GET /api/v1/auth/me; check "perangkat lain keluar" "$S" 401
req stu GET /api/v1/auth/me; check "perangkat ini tetap login" "$S" 200

echo "== Rate limit per perangkat"
codes=$(for i in $(seq 1 620); do curl -s -o /dev/null -w '%{http_code}\n' -H "X-API-Key: $KEY" -b jar_spam -c jar_spam $BASE/api/v1/auth/demo; done | sort | uniq -c | tr '\n' ' ')
echo "    hasil 620 request satu perangkat: $codes"
echo "$codes" | grep -q ' 429' && ok "perangkat spam kena 429" || bad "tidak ada 429"
H=$(curl -s -D - -o out.json -H "X-API-Key: $KEY" -b jar_spam $BASE/api/v1/auth/demo | tr -d '\r' | grep -i '^retry-after' | awk '{print $2}')
[ -n "$H" ] && ok "header Retry-After: $H" || bad "Retry-After tidak ada"; check "kode rate_limited" "$(json "d['error']['code']")" rate_limited
req stu GET /api/v1/auth/me; check "perangkat lain (IP sama) tetap jalan" "$S" 200

echo "== Logout"
req stu POST /api/v1/auth/logout; check "logout" "$S" 204
req stu GET /api/v1/auth/me; check "setelah logout" "$S" 401

echo; echo "HASIL: $PASS lulus, $FAIL gagal"
[ "$FAIL" -eq 0 ]
