package witness

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/helpers/dates"
)

// mailTimeout membatasi waktu kirim satu email.
const mailTimeout = 30 * time.Second

// notifier mengirim email undangan ke saksi. Email sengaja netral: tidak memuat nama pelapor, kode kasus,
// maupun isi kasus (PRD F9 & risiko K).
type notifier struct {
	mailer    contracts.Mailer
	feBaseURL string
}

// NewWitnessNotifier membuat pengirim undangan saksi. Tautan mengarah ke halaman FE /saksi/<token>.
func NewWitnessNotifier(mailer contracts.Mailer, feBaseURL string) contracts.WitnessNotifier {
	return &notifier{mailer: mailer, feBaseURL: feBaseURL}
}

// SendInvites mengirim undangan di goroutine terpisah supaya submit laporan tidak menunggu SMTP.
// Goroutine selesai setelah semua email dicoba (masing-masing maks. 30 detik); kegagalan dicatat di log
// tanpa alamat email lengkap.
func (n *notifier) SendInvites(ctx context.Context, invites []dto.WitnessInvite) {
	ctx = context.WithoutCancel(ctx)
	go func() {
		for _, inv := range invites {
			sendCtx, cancel := context.WithTimeout(ctx, mailTimeout)
			if err := n.mailer.Send(sendCtx, n.inviteMail(inv)); err != nil {
				slog.Error("send witness invite", "to", entity.MaskEmail(inv.Email), "err", err)
			}
			cancel()
		}
	}()
}

func (n *notifier) inviteMail(inv dto.WitnessInvite) contracts.Mail {
	link := n.feBaseURL + "/saksi/" + inv.Token
	until := dates.LabelHariPanjang(inv.ExpiresAt.In(dates.WIB).Format(dates.YMDLayout))
	return contracts.Mail{
		To:      inv.Email,
		Subject: "Permintaan tanda tangan saksi · SATUARA",
		Text: fmt.Sprintf(`Halo %s,

Kamu menerima email ini karena namamu dicantumkan sebagai saksi dalam sebuah proses pendampingan di lingkungan Universitas Brawijaya melalui SATUARA.

Bila kamu bersedia, buka tautan berikut untuk memberikan tanda tangan persetujuan:
%s

Tautan ini hanya bisa dipakai satu kali dan berlaku sampai %s.

Demi menjaga kerahasiaan, email ini tidak memuat nama pelapor maupun detail apa pun. Bila kamu merasa tidak berkaitan, abaikan saja email ini.

Salam,
SATUARA · Satu Pintu, Setiap Suara Berarti
`, inv.Name, link, until),
	}
}
