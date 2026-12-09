package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"ic-plus-backend/models"
)

// MockEmailSender implements EmailSender for testing
type MockEmailSender struct {
	SentEmails []struct {
		To      string
		Subject string
		Body    string
	}
	ErrorToReturn error
}

func (m *MockEmailSender) SendEmail(to, subject, body string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	m.SentEmails = append(m.SentEmails, struct {
		To      string
		Subject string
		Body    string
	}{To: to, Subject: subject, Body: body})
	return nil
}

func TestSchedulerService_RunH1NotificationJob_Success(t *testing.T) {
	jadwalRepo := NewMockJadwalRepo()
	notifRepo := NewMockNotifikasiRepo()
	pengaturanRepo := NewMockPengaturanRepo()
	emailSender := &MockEmailSender{}

	// Setup settings
	pengaturanRepo.Settings["nama_klinik"] = "Klinik Indah Care Plus (IC+)"
	pengaturanRepo.Settings["jam_kontrol"] = "08:00 - selesai"

	// Setup tomorrow's schedule
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)

	// Patient details
	catatan := "Kontrol Rutin"
	jk := &models.JadwalKontrol{
		ID:                 1,
		PasienID:           10,
		BidanID:            2,
		TanggalKontrol:     tomorrow,
		Catatan:            &catatan,
		StatusNotifikasi:   "belum",
		NamaPasien:         "Doeng",
		NoWaPasien:         "081259277769",
		EmailPasien:        "doeng@example.com",
		JenisKelaminPasien: "laki-laki",
	}
	jadwalRepo.Schedules[jk.ID] = jk

	service := NewSchedulerService(jadwalRepo, notifRepo, pengaturanRepo, emailSender)

	// Run job
	service.runH1NotificationJob()

	// Verify Email Sender was called
	if len(emailSender.SentEmails) != 1 {
		t.Fatalf("expected 1 email to be sent, got %d", len(emailSender.SentEmails))
	}
	msg := emailSender.SentEmails[0]
	if msg.To != "doeng@example.com" {
		t.Errorf("expected target doeng@example.com, got %s", msg.To)
	}
	if !strings.Contains(msg.Body, "Bapak Doeng") {
		t.Errorf("expected message to contain 'Bapak Doeng', got: %s", msg.Body)
	}
	if !strings.Contains(msg.Body, "Klinik Indah Care Plus (IC+)") {
		t.Errorf("expected message to contain clinic name, got: %s", msg.Body)
	}
	if !strings.Contains(msg.Body, "https://indah-care.vercel.app/") {
		t.Errorf("expected message to contain status check link, got: %s", msg.Body)
	}

	// Verify notification record in DB
	if len(notifRepo.Notifs) != 1 {
		t.Fatalf("expected 1 notification record created, got %d", len(notifRepo.Notifs))
	}
	notif := notifRepo.Notifs[0]
	if notif.PasienID != 10 || *notif.JadwalKontrolID != 1 || notif.StatusKirim != "terkirim" {
		t.Errorf("unexpected notification properties: %+v", notif)
	}

	// Verify status in schedule repo updated to "terkirim"
	updatedJk := jadwalRepo.Schedules[1]
	if updatedJk.StatusNotifikasi != "terkirim" {
		t.Errorf("expected schedule status to be 'terkirim', got '%s'", updatedJk.StatusNotifikasi)
	}
}

func TestSchedulerService_RunH1NotificationJob_GatewayError(t *testing.T) {
	jadwalRepo := NewMockJadwalRepo()
	notifRepo := NewMockNotifikasiRepo()
	pengaturanRepo := NewMockPengaturanRepo()
	emailSender := &MockEmailSender{
		ErrorToReturn: errors.New("smtp offline"),
	}

	// Setup tomorrow's schedule
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)

	catatan := "Kontrol Rutin"
	jk := &models.JadwalKontrol{
		ID:               1,
		PasienID:         10,
		BidanID:          2,
		TanggalKontrol:   tomorrow,
		Catatan:          &catatan,
		StatusNotifikasi: "belum",
		NamaPasien:       "Doeng",
		NoWaPasien:       "081259277769",
		EmailPasien:      "doeng@example.com",
	}
	jadwalRepo.Schedules[jk.ID] = jk

	service := NewSchedulerService(jadwalRepo, notifRepo, pengaturanRepo, emailSender)

	// Run job
	service.runH1NotificationJob()

	// Verify notification record in DB is saved as "gagal"
	if len(notifRepo.Notifs) != 1 {
		t.Fatalf("expected 1 notification record created, got %d", len(notifRepo.Notifs))
	}
	notif := notifRepo.Notifs[0]
	if notif.StatusKirim != "gagal" {
		t.Errorf("expected notification status to be 'gagal', got '%s'", notif.StatusKirim)
	}

	// Verify schedule notification status updated to "gagal"
	updatedJk := jadwalRepo.Schedules[1]
	if updatedJk.StatusNotifikasi != "gagal" {
		t.Errorf("expected schedule status to be 'gagal', got '%s'", updatedJk.StatusNotifikasi)
	}
}
