package services

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"ic-plus-backend/models"
)

// EmailSender is the interface for sending transactional emails.
type EmailSender interface {
	SendEmail(to, subject, body string) error
}

// SMTPEmailService sends emails via SMTP or falls back to console logging when SMTP_USER/SMTP_PASS are empty.
type SMTPEmailService struct {
	Host string
	Port string
	User string
	Pass string
	From string
}

func NewSMTPEmailService(host, port, user, pass, from string) *SMTPEmailService {
	if port == "" {
		port = "587"
	}
	if from == "" {
		from = "Klinik Indah Care Plus <noreply@indahcare.id>"
	}
	return &SMTPEmailService{
		Host: host,
		Port: port,
		User: user,
		Pass: pass,
		From: from,
	}
}

func (s *SMTPEmailService) SendEmail(to, subject, body string) error {
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("alamat email tujuan kosong")
	}

	if s.Host == "" || s.User == "" || s.Pass == "" {
		log.Printf("[EMAIL STUB] To: %s | Subject: %s\n%s\n", to, subject, body)
		return nil
	}

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.From, to, subject, body)

	auth := smtp.PlainAuth("", s.User, s.Pass, s.Host)
	addr := fmt.Sprintf("%s:%s", s.Host, s.Port)
	if err := smtp.SendMail(addr, auth, s.User, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("gagal mengirim email ke %s: %w", to, err)
	}
	return nil
}

func SendOTPEmail(sender EmailSender, to, otp string) error {
	subject := "Kode OTP Reset Password - Klinik Indah Care Plus"
	body := fmt.Sprintf(
		"Halo,\n\nBerikut adalah kode OTP untuk melakukan reset password akun Klinik Indah Care Plus (IC+) Anda:\n\n%s\n\nKode ini berlaku selama 15 menit. Jangan bagikan kode ini kepada siapa pun.\n\nSalam sehat,\nKlinik Indah Care Plus",
		otp,
	)
	return sender.SendEmail(to, subject, body)
}

func SendReceiptEmail(sender EmailSender, to string, t *models.Tagihan) error {
	if t == nil {
		return fmt.Errorf("data tagihan tidak tersedia")
	}
	noKw := t.NoInvoice
	if t.NoKwitansi != nil && *t.NoKwitansi != "" {
		noKw = *t.NoKwitansi
	}
	layanan := "Pemeriksaan & Tindakan Kebidanan"
	if t.LayananNama != nil && *t.LayananNama != "" {
		layanan = *t.LayananNama
	}
	subject := fmt.Sprintf("Kwitansi Pembayaran Resmi %s - Klinik Indah Care Plus", noKw)
	body := fmt.Sprintf(
		"Halo %s,\n\nTerima kasih telah berkunjung ke Praktik Mandiri Bidan Indah Care Plus.\nBerikut ringkasan kwitansi pembayaran resmi Anda:\n\nNo. Kwitansi : %s\nNo. Invoice  : %s\nLayanan      : %s\nTotal Biaya  : Rp %.0f\nMetode Bayar : %s\nStatus       : LUNAS\n\nSemoga sehat selalu!\nKlinik Indah Care Plus",
		t.NamaPasien, noKw, t.NoInvoice, layanan, t.TotalTagihan, t.MetodePembayaran,
	)
	return sender.SendEmail(to, subject, body)
}
