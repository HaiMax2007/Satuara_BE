// Package mailer berisi implementasi contracts.Mailer.
//
//   - SMTPMailer (smtp_mailer.go): dipakai bila SMTP_HOST diisi.
//   - LogMailer (file ini): development, isi email dicetak ke log (alamat tujuan disamarkan).
package mailer

import (
	"context"
	"fmt"
	"log/slog"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
)

// LogMailer mencetak email ke log. Berguna untuk mengambil link saksi saat development.
type LogMailer struct{}

var _ contracts.Mailer = LogMailer{}

// Send mencetak email.
func (LogMailer) Send(_ context.Context, m contracts.Mail) error {
	slog.Info("email (SMTP_HOST kosong, tidak dikirim)", "to", entity.MaskEmail(m.To), "subject", m.Subject)
	fmt.Println("----- EMAIL -----\nSubject: " + m.Subject + "\n\n" + m.Text + "\n-----------------")
	return nil
}
