package contracts

import "context"

// Mail adalah satu email teks biasa.
type Mail struct {
	To      string
	Subject string
	Text    string
}

// Mailer mengirim email. Implementasinya ada di internal/infra/mailer:
//   - SMTPMailer: dipakai jika SMTP_HOST diisi
//   - LogMailer: development, isi email dicetak ke log
type Mailer interface {
	Send(ctx context.Context, m Mail) error
}
