package handlers

import (
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
)

type JadwalPraktikHandler struct {
	jpRepo      repositories.JadwalPraktikRepo
	antrianRepo repositories.AntrianRepo
	klinikRepo  repositories.KlinikRepo
}

func NewJadwalPraktikHandler(jpRepo repositories.JadwalPraktikRepo, antrianRepo repositories.AntrianRepo, klinikRepo repositories.KlinikRepo) *JadwalPraktikHandler {
	return &JadwalPraktikHandler{
		jpRepo:      jpRepo,
		antrianRepo: antrianRepo,
		klinikRepo:  klinikRepo,
	}
}

// GetJadwalPraktik returns weekly clinic schedule and holiday dates.
func (h *JadwalPraktikHandler) GetJadwalPraktik(c *gin.Context) {
	ctx := c.Request.Context()
	weekly, err := h.jpRepo.GetWeekly(ctx)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil jadwal praktik: "+err.Error())
		return
	}
	holidays, err := h.jpRepo.GetHolidays(ctx)
	if err != nil {
		utils.InternalError(c, "Gagal mengambil daftar hari libur: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Berhasil", gin.H{
		"weekly":   weekly,
		"holidays": holidays,
	})
}

// UpdateWeeklySchedule saves all 7 weekly schedule rows.
func (h *JadwalPraktikHandler) UpdateWeeklySchedule(c *gin.Context) {
	var payload struct {
		Weekly   []models.JadwalPraktik `json:"weekly"`
		Schedule []models.JadwalPraktik `json:"schedule"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		utils.BadRequest(c, "Data jadwal tidak valid: "+err.Error())
		return
	}

	items := payload.Weekly
	if len(items) == 0 {
		items = payload.Schedule
	}
	if len(items) == 0 {
		utils.BadRequest(c, "Daftar jadwal mingguan tidak boleh kosong")
		return
	}

	if err := h.jpRepo.UpsertWeekly(c.Request.Context(), items); err != nil {
		utils.InternalError(c, "Gagal menyimpan jadwal praktik: "+err.Error())
		return
	}

	updated, _ := h.jpRepo.GetWeekly(c.Request.Context())
	utils.SuccessResponse(c, "Jadwal praktik mingguan berhasil disimpan", updated)
}

// CreateHoliday adds a clinic holiday / leave date.
func (h *JadwalPraktikHandler) CreateHoliday(c *gin.Context) {
	var req struct {
		Tanggal    string `json:"tanggal" binding:"required"`
		Keterangan string `json:"keterangan" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Tanggal dan keterangan wajib diisi")
		return
	}
	utils.TrimStrings(&req.Tanggal, &req.Keterangan)
	if req.Tanggal == "" || req.Keterangan == "" {
		utils.BadRequest(c, "Tanggal dan keterangan tidak boleh kosong")
		return
	}

	if _, err := time.Parse("2006-01-02", req.Tanggal); err != nil {
		utils.BadRequest(c, "Format tanggal tidak valid (gunakan YYYY-MM-DD)")
		return
	}

	holiday, err := h.jpRepo.CreateHoliday(c.Request.Context(), req.Tanggal, req.Keterangan)
	if err != nil {
		utils.InternalError(c, "Gagal menambah hari libur: "+err.Error())
		return
	}
	utils.CreatedResponse(c, "Hari libur berhasil ditambahkan", holiday)
}

// DeleteHoliday removes a clinic holiday entry.
func (h *JadwalPraktikHandler) DeleteHoliday(c *gin.Context) {
	id := parseID(c, "id")
	if id == 0 {
		return
	}
	if err := h.jpRepo.DeleteHoliday(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Gagal menghapus hari libur: "+err.Error())
		return
	}
	utils.SuccessResponse(c, "Hari libur berhasil dihapus", nil)
}

// ValidateBookingDate checks schedule, holidays, and remaining daily quota for a booking date.
func (h *JadwalPraktikHandler) ValidateBookingDate(c *gin.Context) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.Local
	}
	tanggalStr := strings.TrimSpace(c.Query("tanggal"))
	if tanggalStr == "" {
		tanggalStr = time.Now().In(loc).Format("2006-01-02")
	}

	parsedDate, err := time.ParseInLocation("2006-01-02", tanggalStr, loc)
	if err != nil {
		utils.BadRequest(c, "Format tanggal tidak valid (gunakan YYYY-MM-DD)")
		return
	}

	ctx := c.Request.Context()
	nowWIB := time.Now().In(loc)
	today := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, loc)
	if parsedDate.Before(today) {
		utils.SuccessResponse(c, "Tanggal tidak valid", gin.H{
			"valid":  false,
			"reason": "Tanggal kunjungan tidak boleh di masa lampau.",
		})
		return
	}

	if holiday, err := h.jpRepo.GetHolidayByDate(ctx, tanggalStr); err == nil && holiday != nil {
		utils.SuccessResponse(c, "Klinik libur", gin.H{
			"valid":  false,
			"reason": fmt.Sprintf("Klinik tutup / cuti (%s).", holiday.Keterangan),
		})
		return
	}

	hariMap := map[time.Weekday]string{
		time.Monday:    "Senin",
		time.Tuesday:   "Selasa",
		time.Wednesday: "Rabu",
		time.Thursday:  "Kamis",
		time.Friday:    "Jumat",
		time.Saturday:  "Sabtu",
		time.Sunday:    "Minggu",
	}
	hariName := hariMap[parsedDate.Weekday()]

	sched, err := h.jpRepo.GetByHari(ctx, hariName)
	if err != nil {
		utils.InternalError(c, "Gagal memeriksa jadwal hari: "+err.Error())
		return
	}
	if sched == nil || !sched.IsOpen {
		utils.SuccessResponse(c, "Jadwal tutup", gin.H{
			"valid":   false,
			"hari":    hariName,
			"is_open": false,
			"reason":  fmt.Sprintf("Praktik Bidan tutup pada hari %s.", hariName),
		})
		return
	}

	terisi, _ := h.antrianRepo.CountActiveByDate(ctx, tanggalStr)
	sisaKuota := sched.Kuota - terisi
	if sisaKuota < 0 {
		sisaKuota = 0
	}

	if sisaKuota == 0 {
		utils.SuccessResponse(c, "Kuota penuh", gin.H{
			"valid":      false,
			"hari":       hariName,
			"is_open":    true,
			"kuota":      sched.Kuota,
			"terisi":     terisi,
			"sisa_kuota": 0,
			"reason":     fmt.Sprintf("Kuota antrean pada tanggal %s sudah penuh (%d/%d).", tanggalStr, terisi, sched.Kuota),
		})
		return
	}

	slots := generatePracticeTimeSlots(sched)
	utils.SuccessResponse(c, "Tanggal tersedia", gin.H{
		"valid":                 true,
		"hari":                  hariName,
		"is_open":               sched.IsOpen,
		"kuota":                 sched.Kuota,
		"terisi":                terisi,
		"sisa_kuota":            sisaKuota,
		"jam_buka":              sched.JamBuka,
		"jam_tutup":             sched.JamTutup,
		"ada_istirahat":         sched.AdaIstirahat,
		"jam_istirahat_mulai":   sched.JamIstirahatMulai,
		"jam_istirahat_selesai": sched.JamIstirahatSelesai,
		"estimasi_menit":        sched.EstimasiMenit,
		"available_slots":       slots,
	})
}

func generatePracticeTimeSlots(sched *models.JadwalPraktik) []string {
	toMinutes := func(hhmm string) int {
		var h, m int
		_, _ = fmt.Sscanf(hhmm, "%d:%d", &h, &m)
		return h*60 + m
	}

	startMin := toMinutes(sched.JamBuka)
	endMin := toMinutes(sched.JamTutup)
	if endMin <= startMin {
		return []string{fmt.Sprintf("%s - %s WIB", sched.JamBuka, sched.JamTutup)}
	}

	step := sched.EstimasiMenit * 2
	if step < 30 {
		step = 30
	}
	breakStart := toMinutes(sched.JamIstirahatMulai)
	breakEnd := toMinutes(sched.JamIstirahatSelesai)

	var slots []string
	for cur := startMin; cur+30 <= endMin; cur += step {
		if sched.AdaIstirahat && cur >= breakStart && cur < breakEnd {
			continue
		}
		endSlot := cur + step
		if endSlot > endMin {
			endSlot = endMin
		}
		slots = append(slots, fmt.Sprintf("%02d:%02d - %02d:%02d", cur/60, cur%60, endSlot/60, endSlot%60))
		if len(slots) >= 12 {
			break
		}
	}
	return slots
}
