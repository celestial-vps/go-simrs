package doctor_schedule

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis jadwal praktik.
type Service interface {
	ListSchedules(ctx context.Context, q ScheduleQuery) ([]ScheduleResponse, int64, error)
	GetSchedule(ctx context.Context, id int64) (*ScheduleResponse, error)
	CreateSchedule(ctx context.Context, req ScheduleRequest) (*ScheduleResponse, error)
	UpdateSchedule(ctx context.Context, id int64, req ScheduleRequest) (*ScheduleResponse, error)
	DeleteSchedule(ctx context.Context, id int64) error

	ListExceptions(ctx context.Context, from, to time.Time, doctorID int64, page, perPage int) ([]ExceptionResponse, int64, error)
	CreateException(ctx context.Context, req ExceptionRequest) (*ExceptionResponse, error)
	DeleteException(ctx context.Context, id int64) error

	Availability(ctx context.Context, q AvailabilityQuery) ([]SessionAvailability, error)
	// ReserveSlot mengunci baris jadwal (FOR UPDATE) di dalam tx lalu memastikan kuota kategori penjamin masih tersedia.
	// Dipakai modul booking & registrasi agar kuota tidak terlampaui saat transaksi bersamaan.
	ReserveSlot(ctx context.Context, tx *gorm.DB, scheduleID int64, date time.Time, payerType string, online bool) (*SessionAvailability, error)

	LookupDoctors(ctx context.Context, search string, polyclinicID int64) ([]DoctorLookup, error)
	LookupPolyclinics(ctx context.Context, search string) ([]PolyclinicLookup, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

var dayNames = [...]string{"", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

// DoctorName menyusun nama dokter lengkap dengan gelar.
func doctorName(d *Doctor) string {
	if d == nil || d.Employee == nil {
		return ""
	}
	parts := []string{}
	if d.Employee.FrontTitle != nil && strings.TrimSpace(*d.Employee.FrontTitle) != "" {
		parts = append(parts, strings.TrimSpace(*d.Employee.FrontTitle))
	}
	parts = append(parts, d.Employee.FullName)
	name := strings.Join(parts, " ")
	if d.Employee.BackTitle != nil && strings.TrimSpace(*d.Employee.BackTitle) != "" {
		name += ", " + strings.TrimSpace(*d.Employee.BackTitle)
	}
	return name
}

func clock(c response.Clock) string { return response.ClockString(string(c)) }

func toScheduleResponse(s *Schedule) ScheduleResponse {
	out := ScheduleResponse{
		ID: s.ID, DayOfWeek: s.DayOfWeek, SessionNo: s.SessionNo, StartTime: clock(s.StartTime), EndTime: clock(s.EndTime),
		QuotaJKN: s.QuotaJKN, QuotaGeneral: s.QuotaGeneral, QuotaInsurance: s.QuotaInsurance,
		QuotaTotal: s.QuotaJKN + s.QuotaGeneral + s.QuotaInsurance, QuotaOnlinePct: s.QuotaOnlinePct, RoomName: s.RoomName,
		ValidFrom: response.DateString(s.ValidFrom), ValidTo: response.DatePtr(s.ValidTo), IsActive: s.IsActive,
		BlockedReason: s.BlockedReason, UpdatedAt: s.UpdatedAt,
		Doctor: RefBrief{ID: s.DoctorID, Name: doctorName(s.Doctor)}, Polyclinic: RefBrief{ID: s.PolyclinicID},
	}
	if s.DayOfWeek >= 1 && s.DayOfWeek <= 7 {
		out.DayName = dayNames[s.DayOfWeek]
	}
	if s.Polyclinic != nil {
		out.Polyclinic.Name = s.Polyclinic.Name
	}
	return out
}

// ================================================================ Jadwal

func (s *service) ListSchedules(ctx context.Context, q ScheduleQuery) ([]ScheduleResponse, int64, error) {
	rows, total, err := s.repo.ListSchedules(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ScheduleResponse, len(rows))
	for i := range rows {
		out[i] = toScheduleResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) GetSchedule(ctx context.Context, id int64) (*ScheduleResponse, error) {
	sc, err := s.repo.GetSchedule(ctx, id, false)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toScheduleResponse(sc)
	return &out, nil
}

func (s *service) apply(ctx context.Context, repo Repository, sc *Schedule, req ScheduleRequest) error {
	start, err := response.ParseClock("start_time", req.StartTime)
	if err != nil {
		return err
	}
	end, err := response.ParseClock("end_time", req.EndTime)
	if err != nil {
		return err
	}
	if end <= start {
		return response.Unprocessable("Jam selesai harus setelah jam mulai", map[string]string{"end_time": "Harus setelah jam mulai"})
	}
	from, err := response.ParseDate("valid_from", req.ValidFrom)
	if err != nil {
		return err
	}
	to, err := response.ParseOptionalDate("valid_to", req.ValidTo)
	if err != nil {
		return err
	}
	if to != nil && to.Before(from) {
		return response.Unprocessable("Masa berlaku tidak valid", map[string]string{"valid_to": "Harus setelah tanggal mulai berlaku"})
	}
	if req.QuotaJKN+req.QuotaGeneral+req.QuotaInsurance == 0 {
		return response.Unprocessable("Kuota belum diisi", map[string]string{"quota_general": "Minimal satu kategori kuota > 0"})
	}
	if _, err := repo.GetDoctor(ctx, req.DoctorID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Unprocessable("Dokter tidak ditemukan", map[string]string{"doctor_id": "Tidak ditemukan"})
		}
		return err
	}
	if _, err := repo.GetPolyclinic(ctx, req.PolyclinicID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Unprocessable("Poliklinik tidak ditemukan", map[string]string{"polyclinic_id": "Tidak ditemukan"})
		}
		return err
	}
	sc.DoctorID, sc.PolyclinicID, sc.DayOfWeek = req.DoctorID, req.PolyclinicID, req.DayOfWeek
	sc.SessionNo = req.SessionNo
	if sc.SessionNo == 0 {
		sc.SessionNo = 1
	}
	sc.StartTime, sc.EndTime = response.Clock(start), response.Clock(end)
	sc.QuotaJKN, sc.QuotaGeneral, sc.QuotaInsurance = req.QuotaJKN, req.QuotaGeneral, req.QuotaInsurance
	if req.QuotaOnlinePct != nil {
		sc.QuotaOnlinePct = *req.QuotaOnlinePct
	} else if sc.ID == 0 {
		sc.QuotaOnlinePct = 50
	}
	sc.RoomName = nil
	if req.RoomName != nil && strings.TrimSpace(*req.RoomName) != "" {
		v := strings.TrimSpace(*req.RoomName)
		sc.RoomName = &v
	}
	sc.ValidFrom, sc.ValidTo = from, to
	if req.IsActive != nil {
		sc.IsActive = *req.IsActive
	} else if sc.ID == 0 {
		sc.IsActive = true
	}
	if sc.IsActive {
		sc.BlockedReason = nil
		other, err := repo.OverlapExists(ctx, sc)
		if err == nil && other != nil {
			poli := ""
			if other.Polyclinic != nil {
				poli = other.Polyclinic.Name
			}
			return response.Conflict(fmt.Sprintf("Jadwal bentrok dengan jadwal %s %s-%s di %s",
				dayNames[other.DayOfWeek], clock(other.StartTime), clock(other.EndTime), poli))
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	return nil
}

// dbError menerjemahkan error trigger kredensial & indeks unik jadwal.
func dbError(err error) error {
	if msg, ok := dberr.CheckViolation(err); ok {
		return response.Unprocessable("Jadwal praktik ditolak", map[string]string{"doctor_id": strings.TrimPrefix(msg, "Jadwal praktik ditolak: ")})
	}
	if name, ok := dberr.UniqueViolation(err); ok && name == "uq_doctor_schedule" {
		return response.Conflict("Sesi yang sama (dokter, poli, hari, sesi, tanggal berlaku) sudah ada")
	}
	return err
}

func (s *service) CreateSchedule(ctx context.Context, req ScheduleRequest) (*ScheduleResponse, error) {
	sc := &Schedule{}
	if err := s.apply(ctx, s.repo, sc, req); err != nil {
		return nil, err
	}
	if err := s.repo.CreateSchedule(ctx, sc); err != nil {
		return nil, dbError(err)
	}
	return s.GetSchedule(ctx, sc.ID)
}

func (s *service) UpdateSchedule(ctx context.Context, id int64, req ScheduleRequest) (*ScheduleResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		oldDay, oldDoctor, oldPoli := sc.DayOfWeek, sc.DoctorID, sc.PolyclinicID
		if err := s.apply(ctx, repo, sc, req); err != nil {
			return err
		}
		// Booking yang sudah ada mengikat jadwal: hari/dokter/poli tidak boleh dipindah selama masih ada booking aktif.
		if sc.DayOfWeek != oldDay || sc.DoctorID != oldDoctor || sc.PolyclinicID != oldPoli || !sc.IsActive {
			n, err := repo.CountActiveBookings(ctx, id, response.Today(), nil)
			if err != nil {
				return err
			}
			if n > 0 {
				return response.Conflict(fmt.Sprintf("Masih ada %d booking aktif pada jadwal ini; batalkan/pindahkan booking terlebih dahulu", n))
			}
		}
		sc.Doctor, sc.Polyclinic = nil, nil
		if err := repo.SaveSchedule(ctx, sc); err != nil {
			return dbError(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetSchedule(ctx, id)
}

func (s *service) DeleteSchedule(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.GetSchedule(ctx, id, true); err != nil {
			return notFoundOr(err)
		}
		n, err := repo.CountActiveBookings(ctx, id, response.Today(), nil)
		if err != nil {
			return err
		}
		if n > 0 {
			return response.Conflict(fmt.Sprintf("Masih ada %d booking aktif pada jadwal ini", n))
		}
		return repo.SoftDeleteSchedule(ctx, id)
	})
}

// ================================================================ Pengecualian

func (s *service) toExceptionResponse(ctx context.Context, e *ScheduleException) ExceptionResponse {
	out := ExceptionResponse{ID: e.ID, Doctor: RefBrief{ID: e.DoctorID, Name: doctorName(e.Doctor)}, ScheduleID: e.ScheduleID,
		ExceptionDate: response.DateString(e.ExceptionDate), ExceptionType: e.ExceptionType, Reason: e.Reason, CreatedAt: e.CreatedAt}
	if e.Replacement != nil {
		out.Replacement = &RefBrief{ID: e.Replacement.ID, Name: doctorName(e.Replacement)}
	}
	if e.Schedule != nil {
		poli := ""
		if e.Schedule.Polyclinic != nil {
			poli = e.Schedule.Polyclinic.Name + " "
		}
		label := fmt.Sprintf("%sSesi %d (%s-%s)", poli, e.Schedule.SessionNo, clock(e.Schedule.StartTime), clock(e.Schedule.EndTime))
		out.ScheduleLabel = &label
	}
	if blocksPractice(e.ExceptionType) {
		var err error
		if e.ScheduleID != nil {
			out.ActiveBookings, err = s.repo.CountActiveBookings(ctx, *e.ScheduleID, e.ExceptionDate, &e.ExceptionDate)
		} else {
			out.ActiveBookings, err = s.repo.CountActiveBookingsForDoctor(ctx, e.DoctorID, e.ExceptionDate)
		}
		if err != nil {
			out.ActiveBookings = 0
		}
	}
	return out
}

// blocksPractice: pengecualian yang membuat sesi tidak dapat dipesan.
func blocksPractice(t string) bool {
	switch t {
	case "LIBUR", "CUTI", "SEMINAR", "OPERASI":
		return true
	}
	return false
}

func (s *service) ListExceptions(ctx context.Context, from, to time.Time, doctorID int64, page, perPage int) ([]ExceptionResponse, int64, error) {
	rows, total, err := s.repo.ListExceptions(ctx, from, to, doctorID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ExceptionResponse, len(rows))
	for i := range rows {
		out[i] = s.toExceptionResponse(ctx, &rows[i])
	}
	return out, total, nil
}

func (s *service) CreateException(ctx context.Context, req ExceptionRequest) (*ExceptionResponse, error) {
	date, err := response.ParseDate("exception_date", req.ExceptionDate)
	if err != nil {
		return nil, err
	}
	if date.Before(response.Today()) {
		return nil, response.Unprocessable("Tanggal sudah lewat", map[string]string{"exception_date": "Tidak boleh sebelum hari ini"})
	}
	if _, err := s.repo.GetDoctor(ctx, req.DoctorID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Dokter tidak ditemukan", map[string]string{"doctor_id": "Tidak ditemukan"})
		}
		return nil, err
	}
	if req.ScheduleID != nil {
		sc, err := s.repo.GetSchedule(ctx, *req.ScheduleID, false)
		if err != nil {
			return nil, response.Unprocessable("Jadwal tidak ditemukan", map[string]string{"schedule_id": "Tidak ditemukan"})
		}
		if sc.DoctorID != req.DoctorID {
			return nil, response.Unprocessable("Jadwal bukan milik dokter ini", map[string]string{"schedule_id": "Tidak sesuai dokter"})
		}
		dow := int16(date.Weekday())
		if dow == 0 {
			dow = 7
		}
		if sc.DayOfWeek != dow {
			return nil, response.Unprocessable("Jadwal tidak berlaku pada hari tersebut", map[string]string{"exception_date": "Hari tidak sesuai jadwal " + dayNames[sc.DayOfWeek]})
		}
	}
	if req.ExceptionType == "PENGGANTI" {
		if req.ReplacementDoctorID == nil || *req.ReplacementDoctorID == req.DoctorID {
			return nil, response.Unprocessable("Dokter pengganti wajib diisi", map[string]string{"replacement_doctor_id": "Pilih dokter lain sebagai pengganti"})
		}
		rep, err := s.repo.GetDoctor(ctx, *req.ReplacementDoctorID)
		if err != nil {
			return nil, response.Unprocessable("Dokter pengganti tidak ditemukan", map[string]string{"replacement_doctor_id": "Tidak ditemukan"})
		}
		var can bool
		if err := s.db.WithContext(ctx).Raw("SELECT fn_employee_can_practice(?, ?::date)", rep.EmployeeID, response.DateString(date)).Scan(&can).Error; err != nil {
			return nil, err
		}
		if !can {
			return nil, response.Unprocessable("STR/SIP dokter pengganti tidak berlaku pada tanggal tersebut", map[string]string{"replacement_doctor_id": "Kredensial tidak berlaku"})
		}
	} else {
		req.ReplacementDoctorID = nil
	}
	e := &ScheduleException{DoctorID: req.DoctorID, ScheduleID: req.ScheduleID, ExceptionDate: date, ExceptionType: req.ExceptionType,
		ReplacementDoctorID: req.ReplacementDoctorID}
	if req.Reason != nil && strings.TrimSpace(*req.Reason) != "" {
		v := strings.TrimSpace(*req.Reason)
		e.Reason = &v
	}
	if err := s.repo.CreateException(ctx, e); err != nil {
		return nil, err
	}
	full, err := s.repo.GetException(ctx, e.ID)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := s.toExceptionResponse(ctx, full)
	return &out, nil
}

func (s *service) DeleteException(ctx context.Context, id int64) error {
	if _, err := s.repo.GetException(ctx, id); err != nil {
		return notFoundOr(err)
	}
	return s.repo.DeleteException(ctx, id)
}

// ================================================================ Ketersediaan

func addMinutes(c response.Clock, minutes int) string {
	t, err := time.Parse("15:04:05", string(c))
	if err != nil {
		t, err = time.Parse("15:04", string(c))
		if err != nil {
			return clock(c)
		}
	}
	return t.Add(time.Duration(minutes) * time.Minute).Format("15:04")
}

func onlineQuota(quota int, pct int16) int {
	return int(math.Floor(float64(quota) * float64(pct) / 100))
}

func (s *service) availability(ctx context.Context, repo Repository, q AvailabilityQuery) ([]SessionAvailability, error) {
	rows, err := repo.SessionsOn(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]SessionAvailability, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]int64, len(rows))
	doctorSet := map[int64]bool{}
	doctorIDs := []int64{}
	for i, r := range rows {
		ids[i] = r.ID
		if !doctorSet[r.DoctorID] {
			doctorSet[r.DoctorID] = true
			doctorIDs = append(doctorIDs, r.DoctorID)
		}
	}
	usage, err := repo.UsageOn(ctx, q.Date, ids)
	if err != nil {
		return nil, err
	}
	used := map[int64]map[string]usageRow{}
	for _, u := range usage {
		if used[u.ScheduleID] == nil {
			used[u.ScheduleID] = map[string]usageRow{}
		}
		used[u.ScheduleID][u.Category] = u
	}
	exceptions, err := repo.ExceptionsOn(ctx, q.Date, doctorIDs)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	isToday := response.DateString(q.Date) == response.DateString(now)
	for _, r := range rows {
		a := SessionAvailability{
			ScheduleID: r.ID, Date: response.DateString(q.Date), Doctor: RefBrief{ID: r.DoctorID, Name: r.DoctorName},
			Polyclinic: RefBrief{ID: r.PolyclinicID, Name: r.PolyclinicName}, QueueCluster: r.QueueCluster,
			SessionNo: r.SessionNo, StartTime: clock(r.StartTime), EndTime: clock(r.EndTime), RoomName: r.RoomName,
			AvgServiceMinutes: r.AvgServiceMinutes, Available: true,
		}
		a.ActingDoctor = a.Doctor
		quotas := map[string]int{CategoryJKN: r.QuotaJKN, CategoryInsurance: r.QuotaInsurance, CategoryGeneral: r.QuotaGeneral}
		for _, cat := range []string{CategoryJKN, CategoryInsurance, CategoryGeneral} {
			u := used[r.ID][cat]
			qi := QuotaInfo{Category: cat, Quota: quotas[cat], Used: u.Total, OnlineQuota: onlineQuota(quotas[cat], r.QuotaOnlinePct), OnlineUsed: u.Online}
			qi.Remaining = max(qi.Quota-qi.Used, 0)
			a.Quotas = append(a.Quotas, qi)
			a.TotalUsed += u.Total
		}
		avg := r.AvgServiceMinutes
		if avg <= 0 {
			avg = 15
		}
		a.EstimatedNextTime = addMinutes(r.StartTime, a.TotalUsed*avg)

		reason := ""
		for _, e := range exceptions {
			if e.DoctorID != r.DoctorID || (e.ScheduleID != nil && *e.ScheduleID != r.ID) {
				continue
			}
			switch {
			case blocksPractice(e.ExceptionType):
				reason = "Dokter " + strings.ToLower(e.ExceptionType)
				if e.Reason != nil {
					reason += ": " + *e.Reason
				}
			case e.ExceptionType == "PENGGANTI" && e.Replacement != nil:
				a.ActingDoctor = RefBrief{ID: e.Replacement.ID, Name: doctorName(e.Replacement)}
			}
		}
		if reason == "" && !r.CanPractice {
			reason = "STR/SIP dokter tidak berlaku pada tanggal ini"
		}
		if reason == "" && isToday && now.Format("15:04") >= a.EndTime {
			reason = "Sesi praktik sudah berakhir"
		}
		if reason == "" && q.PayerType != "" && a.Quota(PayerCategory(q.PayerType)).Remaining == 0 {
			reason = "Kuota " + PayerCategory(q.PayerType) + " habis"
		}
		if reason != "" {
			a.Available = false
			a.UnavailableReason = &reason
		}
		out = append(out, a)
	}
	return out, nil
}

func (s *service) Availability(ctx context.Context, q AvailabilityQuery) ([]SessionAvailability, error) {
	if q.Date.Before(response.Today()) {
		return nil, response.Unprocessable("Tanggal sudah lewat", map[string]string{"date": "Tidak boleh sebelum hari ini"})
	}
	return s.availability(ctx, s.repo, q)
}

func (s *service) ReserveSlot(ctx context.Context, tx *gorm.DB, scheduleID int64, date time.Time, payerType string, online bool) (*SessionAvailability, error) {
	repo := s.repo.WithTx(tx)
	if _, err := repo.GetSchedule(ctx, scheduleID, true); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Jadwal dokter tidak ditemukan", map[string]string{"schedule_id": "Tidak ditemukan"})
		}
		return nil, err
	}
	list, err := s.availability(ctx, repo, AvailabilityQuery{Date: date, ScheduleID: scheduleID})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, response.Unprocessable("Jadwal tidak berlaku pada tanggal tersebut", map[string]string{"schedule_id": "Jadwal tidak aktif/berlaku pada tanggal ini"})
	}
	a := &list[0]
	if !a.Available {
		return nil, response.Unprocessable("Sesi praktik tidak tersedia: "+*a.UnavailableReason, map[string]string{"schedule_id": *a.UnavailableReason})
	}
	cat := PayerCategory(payerType)
	qi := a.Quota(cat)
	if qi.Remaining <= 0 {
		return nil, response.Conflict(fmt.Sprintf("Kuota %s untuk sesi ini sudah habis (%d/%d)", cat, qi.Used, qi.Quota))
	}
	if online && qi.OnlineUsed >= qi.OnlineQuota {
		return nil, response.Conflict(fmt.Sprintf("Kuota booking online %s sudah habis (%d/%d); silakan daftar langsung di loket", cat, qi.OnlineUsed, qi.OnlineQuota))
	}
	return a, nil
}

// ================================================================ Lookup

func (s *service) LookupDoctors(ctx context.Context, search string, polyclinicID int64) ([]DoctorLookup, error) {
	rows, err := s.repo.LookupDoctors(ctx, strings.TrimSpace(search), polyclinicID, 30)
	if err != nil {
		return nil, err
	}
	out := make([]DoctorLookup, len(rows))
	for i := range rows {
		d := &rows[i]
		out[i] = DoctorLookup{ID: d.ID, EmployeeID: d.EmployeeID, Name: doctorName(d), MainPolyclinicID: d.MainPolyclinicID}
		if d.Employee != nil {
			out[i].EmployeeNo, out[i].Specialization = d.Employee.EmployeeNo, d.Employee.Specialization
		}
	}
	return out, nil
}

func (s *service) LookupPolyclinics(ctx context.Context, search string) ([]PolyclinicLookup, error) {
	rows, err := s.repo.LookupPolyclinics(ctx, strings.TrimSpace(search), 50)
	if err != nil {
		return nil, err
	}
	out := make([]PolyclinicLookup, len(rows))
	for i, p := range rows {
		out[i] = PolyclinicLookup{ID: p.ID, Code: p.Code, Name: p.Name, Category: p.Category, QueueCluster: p.QueueCluster,
			AvgServiceMinutes: p.AvgServiceMinutes, IsExecutive: p.IsExecutive}
	}
	return out, nil
}
