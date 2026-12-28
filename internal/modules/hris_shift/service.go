package hris_shift

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// PracticeChecker memvalidasi izin praktik (STR/SIP) pegawai; diimplementasikan modul hris_employee.
type PracticeChecker interface {
	EnsureCanPractice(ctx context.Context, employeeID int64, on time.Time) error
}

// Service adalah logika bisnis shift, presensi, dan tukar shift.
type Service interface {
	ListPatterns(ctx context.Context, activeOnly bool) ([]ShiftPatternResponse, error)
	CreatePattern(ctx context.Context, req ShiftPatternRequest) (*ShiftPatternResponse, error)
	UpdatePattern(ctx context.Context, id int64, req ShiftPatternRequest) (*ShiftPatternResponse, error)
	DeletePattern(ctx context.Context, id int64) error

	ListShifts(ctx context.Context, q RosterQuery) ([]ShiftResponse, int64, error)
	CreateShift(ctx context.Context, req ShiftRequest) (*ShiftResponse, error)
	BulkCreateShifts(ctx context.Context, req BulkShiftRequest) (*BulkShiftResult, error)
	UpdateShift(ctx context.Context, id int64, req UpdateShiftRequest) (*ShiftResponse, error)
	DeleteShift(ctx context.Context, id int64) error

	ListAttendances(ctx context.Context, q AttendanceQuery) ([]AttendanceResponse, int64, error)
	CheckIn(ctx context.Context, req CheckRequest) (*AttendanceResponse, error)
	CheckOut(ctx context.Context, req CheckRequest) (*AttendanceResponse, error)
	RecordManual(ctx context.Context, req ManualAttendanceRequest) (*AttendanceResponse, error)
	UpdateAttendance(ctx context.Context, id int64, req ManualAttendanceRequest) (*AttendanceResponse, error)

	ListSwaps(ctx context.Context, status string, employeeID int64, page, perPage int) ([]SwapResponse, int64, error)
	CreateSwap(ctx context.Context, req SwapRequest) (*SwapResponse, error)
	ApproveSwap(ctx context.Context, id, approverID int64) (*SwapResponse, error)
	RejectSwap(ctx context.Context, id, approverID int64) (*SwapResponse, error)
	CancelSwap(ctx context.Context, id int64) (*SwapResponse, error)
}

type service struct {
	db       *gorm.DB
	repo     Repository
	practice PracticeChecker
	now      func() time.Time
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository, practice PracticeChecker) Service {
	return &service{db: db, repo: repo, practice: practice, now: time.Now}
}

// ================================================================ Pola shift

func (s *service) ListPatterns(ctx context.Context, activeOnly bool) ([]ShiftPatternResponse, error) {
	rows, err := s.repo.ListPatterns(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	out := make([]ShiftPatternResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toPatternResponse(&rows[i]))
	}
	return out, nil
}

func (s *service) CreatePattern(ctx context.Context, req ShiftPatternRequest) (*ShiftPatternResponse, error) {
	p := &ShiftPattern{IsActive: true}
	if err := s.applyPattern(ctx, p, req, 0); err != nil {
		return nil, err
	}
	if err := s.repo.CreatePattern(ctx, p); err != nil {
		return nil, err
	}
	r := toPatternResponse(p)
	return &r, nil
}

func (s *service) UpdatePattern(ctx context.Context, id int64, req ShiftPatternRequest) (*ShiftPatternResponse, error) {
	p, err := s.repo.GetPattern(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	if err := s.applyPattern(ctx, p, req, id); err != nil {
		return nil, err
	}
	if err := s.repo.SavePattern(ctx, p); err != nil {
		return nil, err
	}
	r := toPatternResponse(p)
	return &r, nil
}

func (s *service) DeletePattern(ctx context.Context, id int64) error {
	if _, err := s.repo.GetPattern(ctx, id); err != nil {
		return notFoundOr(err)
	}
	n, err := s.repo.CountFutureShiftsByPattern(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return response.Conflict(fmt.Sprintf("Pola shift masih dipakai %d jadwal mendatang; nonaktifkan atau pindahkan jadwal terlebih dahulu", n))
	}
	return s.repo.SoftDeletePattern(ctx, id)
}

func (s *service) applyPattern(ctx context.Context, p *ShiftPattern, req ShiftPatternRequest, exceptID int64) error {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	start, err := response.ParseClock("start_time", req.StartTime)
	if err != nil {
		return err
	}
	end, err := response.ParseClock("end_time", req.EndTime)
	if err != nil {
		return err
	}
	if dup, err := s.repo.PatternCodeExists(ctx, code, exceptID); err != nil {
		return err
	} else if dup {
		return response.Unprocessable("Kode pola shift sudah dipakai", map[string]string{"code": "Kode sudah dipakai"})
	}
	p.Code = code
	p.Name = strings.TrimSpace(req.Name)
	p.ShiftType = req.ShiftType
	p.StartTime = response.Clock(start)
	p.EndTime = response.Clock(end)
	if req.IsActive != nil {
		p.IsActive = *req.IsActive
	}
	if req.ShiftType == "OFF" {
		p.IsOvernight = false
		p.WorkHours = decimal.Zero
		return nil
	}
	if start == end {
		return response.Unprocessable("Jam mulai dan selesai tidak boleh sama", map[string]string{"end_time": "Jam selesai harus berbeda dari jam mulai"})
	}
	p.IsOvernight = end < start
	ref := time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)
	ws, we := p.Window(ref)
	minutes := int64(we.Sub(ws).Minutes())
	if minutes > 24*60 {
		return response.Unprocessable("Durasi shift maksimal 24 jam", map[string]string{"end_time": "Durasi melebihi 24 jam"})
	}
	p.WorkHours = decimal.NewFromInt(minutes).Div(decimal.NewFromInt(60)).Round(2)
	return nil
}

// ================================================================ Roster

func (s *service) ListShifts(ctx context.Context, q RosterQuery) ([]ShiftResponse, int64, error) {
	if q.DateTo.Before(q.DateFrom) {
		return nil, 0, response.BadRequest("date_to harus setelah date_from")
	}
	if response.DaysBetween(q.DateFrom, q.DateTo) > 93 {
		return nil, 0, response.BadRequest("Rentang tanggal maksimal 93 hari")
	}
	rows, total, err := s.repo.ListShifts(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ShiftResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toShiftResponse(&rows[i]))
	}
	return out, total, nil
}

func (s *service) CreateShift(ctx context.Context, req ShiftRequest) (*ShiftResponse, error) {
	date, err := response.ParseDate("shift_date", req.ShiftDate)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		pattern, err := repo.GetPattern(ctx, req.ShiftPatternID)
		if err != nil {
			return response.Unprocessable("Pola shift tidak ditemukan", map[string]string{"shift_pattern_id": "Pola shift tidak ditemukan"})
		}
		if !pattern.IsActive {
			return response.Unprocessable("Pola shift nonaktif", map[string]string{"shift_pattern_id": "Pola shift nonaktif"})
		}
		if err := s.validateUnit(ctx, repo, req.UnitID); err != nil {
			return err
		}
		if reason, err := s.assignable(ctx, repo, req.EmployeeID, date, pattern, nil); err != nil {
			return err
		} else if reason != "" {
			return response.Unprocessable(reason, map[string]string{"employee_id": reason})
		}
		unitID := req.UnitID
		if unitID == nil {
			emp, err := repo.GetEmployee(ctx, req.EmployeeID)
			if err != nil {
				return err
			}
			unitID = emp.UnitID
		}
		row := &EmployeeShift{EmployeeID: req.EmployeeID, ShiftDate: date, ShiftPatternID: pattern.ID, UnitID: unitID, Status: "TERJADWAL", Notes: trimPtr(req.Notes)}
		if err := repo.CreateShift(ctx, row); err != nil {
			return err
		}
		id = row.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.repo.GetShift(ctx, id, false)
	if err != nil {
		return nil, err
	}
	r := toShiftResponse(saved)
	return &r, nil
}

func (s *service) BulkCreateShifts(ctx context.Context, req BulkShiftRequest) (*BulkShiftResult, error) {
	from, err := response.ParseDate("date_from", req.DateFrom)
	if err != nil {
		return nil, err
	}
	to, err := response.ParseDate("date_to", req.DateTo)
	if err != nil {
		return nil, err
	}
	if to.Before(from) {
		return nil, response.Unprocessable("Rentang tanggal tidak valid", map[string]string{"date_to": "Harus sama atau setelah tanggal mulai"})
	}
	if response.DaysBetween(from, to) >= MaxBulkDays {
		return nil, response.Unprocessable("Rentang terlalu panjang", map[string]string{"date_to": fmt.Sprintf("Maksimal %d hari", MaxBulkDays)})
	}
	ids := uniqueIDs(req.EmployeeIDs)
	if len(ids) > MaxBulkEmployees {
		return nil, response.Unprocessable("Terlalu banyak pegawai", map[string]string{"employee_ids": fmt.Sprintf("Maksimal %d pegawai per proses", MaxBulkEmployees)})
	}
	weekdays := map[int]bool{}
	for _, d := range req.Weekdays {
		weekdays[d] = true
	}

	result := &BulkShiftResult{Skipped: []BulkSkip{}}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		pattern, err := repo.GetPattern(ctx, req.ShiftPatternID)
		if err != nil || !pattern.IsActive {
			return response.Unprocessable("Pola shift tidak ditemukan atau nonaktif", map[string]string{"shift_pattern_id": "Pola shift tidak valid"})
		}
		if err := s.validateUnit(ctx, repo, req.UnitID); err != nil {
			return err
		}
		var rows []EmployeeShift
		for _, empID := range ids {
			emp, err := repo.GetEmployee(ctx, empID)
			if err != nil {
				result.Skipped = append(result.Skipped, BulkSkip{EmployeeID: empID, Reason: "Pegawai tidak ditemukan"})
				continue
			}
			unitID := req.UnitID
			if unitID == nil {
				unitID = emp.UnitID
			}
			// Baris yang dibuat dalam batch ini ikut diperhitungkan agar tidak bentrok satu sama lain.
			var pending []EmployeeShift
			for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
				wd := int(d.Weekday())
				if wd == 0 {
					wd = 7
				}
				if len(weekdays) > 0 && !weekdays[wd] {
					continue
				}
				reason, err := s.assignable(ctx, repo, empID, d, pattern, pending)
				if err != nil {
					return err
				}
				if reason != "" {
					result.Skipped = append(result.Skipped, BulkSkip{EmployeeID: empID, ShiftDate: response.DateString(d), Reason: reason})
					continue
				}
				row := EmployeeShift{EmployeeID: empID, ShiftDate: d, ShiftPatternID: pattern.ID, UnitID: unitID, Status: "TERJADWAL", Notes: trimPtr(req.Notes)}
				row.Pattern = pattern // dipakai pengecekan bentrok antarbaris; relasi tidak ikut disimpan
				pending = append(pending, row)
			}
			rows = append(rows, pending...)
		}
		if err := repo.CreateShifts(ctx, rows); err != nil {
			return err
		}
		result.Created = len(rows)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *service) UpdateShift(ctx context.Context, id int64, req UpdateShiftRequest) (*ShiftResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		row, err := repo.GetShift(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if row.Status == "HADIR" {
			return response.Conflict("Jadwal yang sudah dihadiri tidak dapat diubah")
		}
		fields := map[string]any{}
		if req.ShiftPatternID != nil && *req.ShiftPatternID != row.ShiftPatternID {
			pattern, err := repo.GetPattern(ctx, *req.ShiftPatternID)
			if err != nil || !pattern.IsActive {
				return response.Unprocessable("Pola shift tidak valid", map[string]string{"shift_pattern_id": "Pola shift tidak valid"})
			}
			if reason, err := s.assignableExcluding(ctx, repo, row.EmployeeID, row.ShiftDate, pattern, []int64{row.ID}); err != nil {
				return err
			} else if reason != "" {
				return response.Unprocessable(reason, map[string]string{"shift_pattern_id": reason})
			}
			fields["shift_pattern_id"] = pattern.ID
		}
		if req.UnitID != nil {
			if err := s.validateUnit(ctx, repo, req.UnitID); err != nil {
				return err
			}
			fields["unit_id"] = *req.UnitID
		}
		if req.Status != nil {
			if pending, err := repo.PendingSwapForShift(ctx, id); err != nil {
				return err
			} else if pending && *req.Status != row.Status {
				return response.Conflict("Jadwal sedang diajukan tukar shift")
			}
			fields["status"] = *req.Status
		}
		if req.Notes != nil {
			fields["notes"] = trimPtr(req.Notes)
		}
		return repo.UpdateShift(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	saved, err := s.repo.GetShift(ctx, id, false)
	if err != nil {
		return nil, err
	}
	r := toShiftResponse(saved)
	return &r, nil
}

func (s *service) DeleteShift(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if _, err := repo.GetShift(ctx, id, true); err != nil {
			return notFoundOr(err)
		}
		if has, err := repo.HasAttendanceForShift(ctx, id); err != nil {
			return err
		} else if has {
			return response.Conflict("Jadwal sudah memiliki presensi dan tidak dapat dihapus")
		}
		if pending, err := repo.PendingSwapForShift(ctx, id); err != nil {
			return err
		} else if pending {
			return response.Conflict("Jadwal sedang diajukan tukar shift")
		}
		return repo.SoftDeleteShift(ctx, id)
	})
}

// assignable mengembalikan alasan (string) bila pegawai tidak dapat dijadwalkan; "" berarti boleh.
func (s *service) assignable(ctx context.Context, repo Repository, employeeID int64, date time.Time, p *ShiftPattern, pending []EmployeeShift) (string, error) {
	reason, err := s.assignableExcluding(ctx, repo, employeeID, date, p, nil)
	if err != nil || reason != "" {
		return reason, err
	}
	if !p.IsOff() {
		start, end := p.Window(date)
		for i := range pending {
			if pending[i].Pattern == nil || pending[i].Pattern.IsOff() {
				continue
			}
			ps, pe := pending[i].Pattern.Window(pending[i].ShiftDate)
			if start.Before(pe) && ps.Before(end) {
				return "Bentrok dengan jadwal lain dalam proses yang sama", nil
			}
		}
	}
	return "", nil
}

func (s *service) assignableExcluding(ctx context.Context, repo Repository, employeeID int64, date time.Time, p *ShiftPattern, exclude []int64) (string, error) {
	emp, err := repo.GetEmployee(ctx, employeeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "Pegawai tidak ditemukan", nil
		}
		return "", err
	}
	if emp.Status != "AKTIF" {
		return "Status pegawai " + emp.Status, nil
	}
	if exists, err := repo.ShiftExists(ctx, employeeID, date, p.ID, exclude); err != nil {
		return "", err
	} else if exists {
		return "Jadwal dengan pola yang sama sudah ada", nil
	}
	if p.IsOff() {
		return "", nil
	}
	onLeave, err := repo.OnApprovedLeave(ctx, employeeID, date)
	if err != nil {
		return "", err
	}
	if onLeave {
		return "Pegawai sedang cuti yang disetujui", nil
	}
	// Blokir otomatis tenaga kesehatan yang STR/SIP-nya tidak berlaku pada tanggal shift.
	if s.practice != nil {
		if err := s.practice.EnsureCanPractice(ctx, employeeID, date); err != nil {
			var appErr *response.AppError
			if errors.As(err, &appErr) {
				return appErr.Message, nil
			}
			return "", err
		}
	}
	others, err := repo.ShiftsAround(ctx, employeeID, date.AddDate(0, 0, -1), date.AddDate(0, 0, 1))
	if err != nil {
		return "", err
	}
	start, end := p.Window(date)
	for i := range others {
		o := others[i]
		if containsID(exclude, o.ID) || o.Pattern == nil || o.Pattern.IsOff() {
			continue
		}
		os, oe := o.Pattern.Window(o.ShiftDate)
		if start.Before(oe) && os.Before(end) {
			return fmt.Sprintf("Bentrok dengan shift %s tanggal %s", o.Pattern.Name, o.ShiftDate.Format("02-01-2006")), nil
		}
	}
	return "", nil
}

func (s *service) validateUnit(ctx context.Context, repo Repository, unitID *int64) error {
	if unitID == nil {
		return nil
	}
	ok, err := repo.UnitExists(ctx, *unitID)
	if err != nil {
		return err
	}
	if !ok {
		return response.Unprocessable("Unit tidak ditemukan", map[string]string{"unit_id": "Unit tidak ditemukan"})
	}
	return nil
}

// ================================================================ Presensi

func (s *service) ListAttendances(ctx context.Context, q AttendanceQuery) ([]AttendanceResponse, int64, error) {
	if q.DateTo.Before(q.DateFrom) {
		return nil, 0, response.BadRequest("date_to harus setelah date_from")
	}
	rows, total, err := s.repo.ListAttendances(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AttendanceResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toAttendanceResponse(&rows[i]))
	}
	return out, total, nil
}

func (s *service) CheckIn(ctx context.Context, req CheckRequest) (*AttendanceResponse, error) {
	if err := requireGPS(req); err != nil {
		return nil, err
	}
	now := s.now()
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		emp, err := repo.GetEmployee(ctx, req.EmployeeID)
		if err != nil {
			return notFoundOr(err)
		}
		if emp.Status != "AKTIF" {
			return response.Unprocessable("Pegawai tidak aktif", map[string]string{"employee_id": "Status pegawai " + emp.Status})
		}
		if open, err := repo.OpenAttendance(ctx, req.EmployeeID); err == nil && open != nil {
			return response.Conflict("Pegawai belum check-out dari presensi sebelumnya")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		shift, err := s.resolveShift(ctx, repo, req.EmployeeID, req.EmployeeShiftID, now)
		if err != nil {
			return err
		}
		date := dateOf(now)
		status := "HADIR"
		late := 0
		var shiftID *int64
		if shift != nil {
			date = shift.ShiftDate
			sid := shift.ID
			shiftID = &sid
			start, _ := shift.Pattern.Window(shift.ShiftDate)
			if diff := int(now.Sub(start).Minutes()); diff > LateGraceMinutes {
				late = diff
				status = "TERLAMBAT"
			}
		}
		if existing, err := repo.FindAttendance(ctx, req.EmployeeID, date, shiftID); err == nil && existing != nil {
			return response.Conflict("Pegawai sudah check-in untuk jadwal ini")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		method := req.Method
		a := &Attendance{
			EmployeeID: req.EmployeeID, EmployeeShiftID: shiftID, AttendanceDate: date, CheckInAt: &now, CheckInMethod: &method,
			CheckInLat: toDecimal(req.Latitude), CheckInLng: toDecimal(req.Longitude),
			LateMinutes: late, Status: status, DeviceID: trimPtr(req.DeviceID), Notes: trimPtr(req.Notes),
		}
		if err := repo.CreateAttendance(ctx, a); err != nil {
			return err
		}
		if shift != nil {
			if err := repo.UpdateShift(ctx, shift.ID, map[string]any{"status": "HADIR"}); err != nil {
				return err
			}
		}
		id = a.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.attendanceByID(ctx, id)
}

func (s *service) CheckOut(ctx context.Context, req CheckRequest) (*AttendanceResponse, error) {
	if err := requireGPS(req); err != nil {
		return nil, err
	}
	now := s.now()
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := repo.OpenAttendance(ctx, req.EmployeeID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Tidak ada presensi check-in yang terbuka", map[string]string{"employee_id": "Belum check-in"})
			}
			return err
		}
		method := req.Method
		a.CheckOutAt = &now
		a.CheckOutMethod = &method
		a.CheckOutLat = toDecimal(req.Latitude)
		a.CheckOutLng = toDecimal(req.Longitude)
		if req.Notes != nil {
			a.Notes = trimPtr(req.Notes)
		}
		if a.EmployeeShiftID != nil {
			shift, err := repo.GetShift(ctx, *a.EmployeeShiftID, false)
			if err == nil && shift.Pattern != nil {
				_, end := shift.Pattern.Window(shift.ShiftDate)
				if diff := int(end.Sub(now).Minutes()); diff > 0 {
					a.EarlyLeaveMinutes = diff
				} else {
					a.EarlyLeaveMinutes = 0
				}
			}
		}
		if err := repo.SaveAttendance(ctx, a); err != nil {
			return err
		}
		id = a.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.attendanceByID(ctx, id)
}

func (s *service) RecordManual(ctx context.Context, req ManualAttendanceRequest) (*AttendanceResponse, error) {
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a := &Attendance{}
		if err := s.applyManual(ctx, repo, a, req); err != nil {
			return err
		}
		if existing, err := repo.FindAttendance(ctx, a.EmployeeID, a.AttendanceDate, a.EmployeeShiftID); err == nil && existing != nil {
			return response.Conflict("Presensi untuk pegawai, tanggal, dan jadwal ini sudah ada; gunakan koreksi")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := repo.CreateAttendance(ctx, a); err != nil {
			return err
		}
		if err := s.syncShiftStatus(ctx, repo, a); err != nil {
			return err
		}
		id = a.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.attendanceByID(ctx, id)
}

func (s *service) UpdateAttendance(ctx context.Context, id int64, req ManualAttendanceRequest) (*AttendanceResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := repo.GetAttendance(ctx, id)
		if err != nil {
			return notFoundOr(err)
		}
		if req.EmployeeID != a.EmployeeID {
			return response.Unprocessable("Pegawai presensi tidak dapat diganti", map[string]string{"employee_id": "Tidak dapat diganti"})
		}
		a.Employee, a.Shift = nil, nil
		if err := s.applyManual(ctx, repo, a, req); err != nil {
			return err
		}
		if err := repo.SaveAttendance(ctx, a); err != nil {
			return err
		}
		return s.syncShiftStatus(ctx, repo, a)
	})
	if err != nil {
		return nil, err
	}
	return s.attendanceByID(ctx, id)
}

func (s *service) applyManual(ctx context.Context, repo Repository, a *Attendance, req ManualAttendanceRequest) error {
	date, err := response.ParseDate("attendance_date", req.AttendanceDate)
	if err != nil {
		return err
	}
	if date.After(response.Today()) {
		return response.Unprocessable("Tanggal presensi tidak boleh di masa depan", map[string]string{"attendance_date": "Tidak boleh di masa depan"})
	}
	if _, err := repo.GetEmployee(ctx, req.EmployeeID); err != nil {
		return notFoundOr(err)
	}
	in, err := parseDateTime("check_in_at", req.CheckInAt)
	if err != nil {
		return err
	}
	out, err := parseDateTime("check_out_at", req.CheckOutAt)
	if err != nil {
		return err
	}
	if in != nil && out != nil && !out.After(*in) {
		return response.Unprocessable("Jam pulang harus setelah jam masuk", map[string]string{"check_out_at": "Harus setelah jam masuk"})
	}
	if (req.Status == "HADIR" || req.Status == "TERLAMBAT") && in == nil {
		return response.Unprocessable("Jam masuk wajib untuk status hadir", map[string]string{"check_in_at": "Wajib diisi"})
	}
	if req.EmployeeShiftID != nil {
		shift, err := repo.GetShift(ctx, *req.EmployeeShiftID, false)
		if err != nil {
			return response.Unprocessable("Jadwal tidak ditemukan", map[string]string{"employee_shift_id": "Jadwal tidak ditemukan"})
		}
		if shift.EmployeeID != req.EmployeeID {
			return response.Unprocessable("Jadwal bukan milik pegawai ini", map[string]string{"employee_shift_id": "Jadwal bukan milik pegawai ini"})
		}
		date = shift.ShiftDate
		a.LateMinutes, a.EarlyLeaveMinutes = 0, 0
		if shift.Pattern != nil {
			start, end := shift.Pattern.Window(shift.ShiftDate)
			if in != nil {
				if diff := int(in.Sub(start).Minutes()); diff > LateGraceMinutes {
					a.LateMinutes = diff
				}
			}
			if out != nil {
				if diff := int(end.Sub(*out).Minutes()); diff > 0 {
					a.EarlyLeaveMinutes = diff
				}
			}
		}
	}
	manual := "MANUAL"
	a.EmployeeID = req.EmployeeID
	a.EmployeeShiftID = req.EmployeeShiftID
	a.AttendanceDate = date
	a.CheckInAt = in
	a.CheckOutAt = out
	if in != nil {
		a.CheckInMethod = &manual
	} else {
		a.CheckInMethod = nil
	}
	if out != nil {
		a.CheckOutMethod = &manual
	} else {
		a.CheckOutMethod = nil
	}
	a.Status = req.Status
	if req.Status == "HADIR" && a.LateMinutes > 0 {
		a.Status = "TERLAMBAT"
	}
	note := strings.TrimSpace(req.Notes)
	a.Notes = &note
	return nil
}

func (s *service) syncShiftStatus(ctx context.Context, repo Repository, a *Attendance) error {
	if a.EmployeeShiftID == nil {
		return nil
	}
	status := "ABSEN"
	switch a.Status {
	case "HADIR", "TERLAMBAT", "DINAS_LUAR":
		status = "HADIR"
	case "CUTI":
		status = "CUTI"
	}
	return repo.UpdateShift(ctx, *a.EmployeeShiftID, map[string]any{"status": status})
}

// resolveShift memilih jadwal untuk check-in: yang dikirim klien, atau jadwal yang jendelanya mencakup waktu sekarang
// (2 jam sebelum mulai sampai jam selesai).
func (s *service) resolveShift(ctx context.Context, repo Repository, employeeID int64, shiftID *int64, now time.Time) (*EmployeeShift, error) {
	if shiftID != nil {
		sh, err := repo.GetShift(ctx, *shiftID, false)
		if err != nil {
			return nil, response.Unprocessable("Jadwal tidak ditemukan", map[string]string{"employee_shift_id": "Jadwal tidak ditemukan"})
		}
		if sh.EmployeeID != employeeID {
			return nil, response.Unprocessable("Jadwal bukan milik pegawai ini", map[string]string{"employee_shift_id": "Jadwal bukan milik pegawai ini"})
		}
		if sh.Pattern == nil || sh.Pattern.IsOff() {
			return nil, response.Unprocessable("Jadwal adalah hari libur", map[string]string{"employee_shift_id": "Hari libur"})
		}
		return sh, nil
	}
	today := dateOf(now)
	candidates, err := repo.ShiftsAround(ctx, employeeID, today.AddDate(0, 0, -1), today)
	if err != nil {
		return nil, err
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ShiftDate.Before(candidates[j].ShiftDate) })
	for i := range candidates {
		c := candidates[i]
		if c.Pattern == nil || c.Pattern.IsOff() || c.Status != "TERJADWAL" {
			continue
		}
		start, end := c.Pattern.Window(c.ShiftDate)
		if !now.Before(start.Add(-2*time.Hour)) && now.Before(end) {
			return &c, nil
		}
	}
	return nil, nil
}

func (s *service) attendanceByID(ctx context.Context, id int64) (*AttendanceResponse, error) {
	a, err := s.repo.GetAttendance(ctx, id)
	if err != nil {
		return nil, err
	}
	r := toAttendanceResponse(a)
	return &r, nil
}

// ================================================================ Tukar shift

func (s *service) ListSwaps(ctx context.Context, status string, employeeID int64, page, perPage int) ([]SwapResponse, int64, error) {
	rows, total, err := s.repo.ListSwaps(ctx, status, employeeID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]SwapResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toSwapResponse(&rows[i]))
	}
	return out, total, nil
}

func (s *service) CreateSwap(ctx context.Context, req SwapRequest) (*SwapResponse, error) {
	if req.RequesterShiftID == req.TargetShiftID {
		return nil, response.Unprocessable("Jadwal asal dan tujuan sama", map[string]string{"target_shift_id": "Pilih jadwal pegawai lain"})
	}
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, b, err := s.swapPair(ctx, repo, req.RequesterShiftID, req.TargetShiftID)
		if err != nil {
			return err
		}
		for _, sh := range []*EmployeeShift{a, b} {
			if pending, err := repo.PendingSwapForShift(ctx, sh.ID); err != nil {
				return err
			} else if pending {
				return response.Conflict("Salah satu jadwal sudah memiliki permohonan tukar shift yang belum diproses")
			}
		}
		swap := &ShiftSwapRequest{RequesterShiftID: a.ID, TargetShiftID: b.ID, Reason: trimPtr(req.Reason), Status: "DIAJUKAN"}
		if err := repo.CreateSwap(ctx, swap); err != nil {
			return err
		}
		id = swap.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.swapByID(ctx, id)
}

// ApproveSwap menukar pemilik kedua jadwal dalam satu transaksi dengan penguncian baris.
func (s *service) ApproveSwap(ctx context.Context, id, approverID int64) (*SwapResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		swap, err := repo.GetSwap(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if swap.Status != "DIAJUKAN" {
			return response.Conflict("Permohonan sudah diproses (" + swap.Status + ")")
		}
		a, b, err := s.swapPair(ctx, repo, swap.RequesterShiftID, swap.TargetShiftID)
		if err != nil {
			return err
		}
		exclude := []int64{a.ID, b.ID}
		// Pegawai B akan menerima jadwal A, dan sebaliknya.
		if reason, err := s.assignableExcluding(ctx, repo, b.EmployeeID, a.ShiftDate, a.Pattern, exclude); err != nil {
			return err
		} else if reason != "" {
			return response.Unprocessable("Tidak dapat menukar: "+b.Employee.FullName+" - "+reason, nil)
		}
		if reason, err := s.assignableExcluding(ctx, repo, a.EmployeeID, b.ShiftDate, b.Pattern, exclude); err != nil {
			return err
		} else if reason != "" {
			return response.Unprocessable("Tidak dapat menukar: "+a.Employee.FullName+" - "+reason, nil)
		}
		noteA := fmt.Sprintf("Hasil tukar shift #%d (semula %s)", swap.ID, a.Employee.FullName)
		noteB := fmt.Sprintf("Hasil tukar shift #%d (semula %s)", swap.ID, b.Employee.FullName)
		// Soft delete sementara agar unique index (employee_id, shift_date, pattern) tidak bentrok saat pertukaran.
		if err := repo.SoftDeleteShift(ctx, a.ID); err != nil {
			return err
		}
		if err := repo.UpdateShift(ctx, b.ID, map[string]any{"employee_id": a.EmployeeID, "notes": noteB}); err != nil {
			return err
		}
		if err := repo.RestoreShiftWithEmployee(ctx, a.ID, b.EmployeeID, noteA); err != nil {
			return err
		}
		now := s.now()
		return repo.UpdateSwap(ctx, id, map[string]any{"status": "DISETUJUI", "approved_by": approverID, "approved_at": now})
	})
	if err != nil {
		return nil, err
	}
	return s.swapByID(ctx, id)
}

func (s *service) RejectSwap(ctx context.Context, id, approverID int64) (*SwapResponse, error) {
	return s.closeSwap(ctx, id, "DITOLAK", &approverID)
}

func (s *service) CancelSwap(ctx context.Context, id int64) (*SwapResponse, error) {
	return s.closeSwap(ctx, id, "DIBATALKAN", nil)
}

func (s *service) closeSwap(ctx context.Context, id int64, status string, approverID *int64) (*SwapResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		swap, err := repo.GetSwap(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if swap.Status != "DIAJUKAN" {
			return response.Conflict("Permohonan sudah diproses (" + swap.Status + ")")
		}
		fields := map[string]any{"status": status}
		if approverID != nil {
			fields["approved_by"] = *approverID
			fields["approved_at"] = s.now()
		}
		return repo.UpdateSwap(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	return s.swapByID(ctx, id)
}

// swapPair memuat & mengunci dua jadwal lalu memvalidasi syarat tukar shift.
func (s *service) swapPair(ctx context.Context, repo Repository, aID, bID int64) (*EmployeeShift, *EmployeeShift, error) {
	// Kunci dengan urutan id agar tidak terjadi deadlock saat dua permohonan diproses bersamaan.
	first, second := aID, bID
	if first > second {
		first, second = second, first
	}
	if _, err := repo.GetShift(ctx, first, true); err != nil {
		return nil, nil, response.Unprocessable("Jadwal tidak ditemukan", map[string]string{"requester_shift_id": "Jadwal tidak ditemukan"})
	}
	if _, err := repo.GetShift(ctx, second, true); err != nil {
		return nil, nil, response.Unprocessable("Jadwal tidak ditemukan", map[string]string{"target_shift_id": "Jadwal tidak ditemukan"})
	}
	a, err := repo.GetShift(ctx, aID, false)
	if err != nil {
		return nil, nil, err
	}
	b, err := repo.GetShift(ctx, bID, false)
	if err != nil {
		return nil, nil, err
	}
	today := response.Today()
	switch {
	case a.EmployeeID == b.EmployeeID:
		return nil, nil, response.Unprocessable("Kedua jadwal milik pegawai yang sama", map[string]string{"target_shift_id": "Pilih jadwal pegawai lain"})
	case a.Status != "TERJADWAL" || b.Status != "TERJADWAL":
		return nil, nil, response.Conflict("Hanya jadwal berstatus TERJADWAL yang dapat ditukar")
	case a.ShiftDate.Before(today) || b.ShiftDate.Before(today):
		return nil, nil, response.Conflict("Jadwal yang sudah lewat tidak dapat ditukar")
	case a.Pattern == nil || b.Pattern == nil:
		return nil, nil, response.Conflict("Pola shift jadwal tidak ditemukan")
	}
	return a, b, nil
}

func (s *service) swapByID(ctx context.Context, id int64) (*SwapResponse, error) {
	swap, err := s.repo.GetSwapDetail(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	r := toSwapResponse(swap)
	return &r, nil
}

// ================================================================ helper

func toPatternResponse(p *ShiftPattern) ShiftPatternResponse {
	return ShiftPatternResponse{
		ID: p.ID, Code: p.Code, Name: p.Name, ShiftType: p.ShiftType,
		StartTime: response.ClockString(string(p.StartTime)), EndTime: response.ClockString(string(p.EndTime)),
		IsOvernight: p.IsOvernight, WorkHours: p.WorkHours.StringFixed(2), IsActive: p.IsActive,
	}
}

func toShiftResponse(s *EmployeeShift) ShiftResponse {
	r := ShiftResponse{ID: s.ID, ShiftDate: response.DateString(s.ShiftDate), Status: s.Status, Notes: s.Notes}
	if s.Employee != nil {
		r.Employee = &EmployeeBrief{ID: s.Employee.ID, EmployeeNo: s.Employee.EmployeeNo, FullName: s.Employee.FullName, Profession: s.Employee.Profession}
	}
	if s.Pattern != nil {
		p := toPatternResponse(s.Pattern)
		r.Pattern = &p
		if !s.Pattern.IsOff() {
			start, end := s.Pattern.Window(s.ShiftDate)
			r.StartsAt, r.EndsAt = &start, &end
		}
	}
	if s.Unit != nil {
		r.Unit = &RefItem{ID: s.Unit.ID, Code: s.Unit.Code, Name: s.Unit.Name}
	}
	return r
}

func toAttendanceResponse(a *Attendance) AttendanceResponse {
	r := AttendanceResponse{
		ID: a.ID, EmployeeShiftID: a.EmployeeShiftID, AttendanceDate: response.DateString(a.AttendanceDate),
		CheckInAt: a.CheckInAt, CheckOutAt: a.CheckOutAt, CheckInMethod: a.CheckInMethod, CheckOutMethod: a.CheckOutMethod,
		LateMinutes: a.LateMinutes, EarlyLeaveMinutes: a.EarlyLeaveMinutes, Status: a.Status, DeviceID: a.DeviceID, Notes: a.Notes,
	}
	if a.Employee != nil {
		r.Employee = &EmployeeBrief{ID: a.Employee.ID, EmployeeNo: a.Employee.EmployeeNo, FullName: a.Employee.FullName, Profession: a.Employee.Profession}
	}
	if a.Shift != nil && a.Shift.Pattern != nil {
		name := a.Shift.Pattern.Name
		r.ShiftName = &name
	}
	return r
}

func toSwapResponse(s *ShiftSwapRequest) SwapResponse {
	r := SwapResponse{ID: s.ID, Reason: s.Reason, Status: s.Status, ApprovedBy: s.ApprovedBy, ApprovedAt: s.ApprovedAt, CreatedAt: s.CreatedAt}
	if s.RequesterShift != nil {
		x := toShiftResponse(s.RequesterShift)
		r.RequesterShift = &x
	}
	if s.TargetShift != nil {
		x := toShiftResponse(s.TargetShift)
		r.TargetShift = &x
	}
	return r
}

func requireGPS(req CheckRequest) error {
	if req.Method == "GPS" && (req.Latitude == nil || req.Longitude == nil) {
		return response.Unprocessable("Koordinat wajib untuk presensi GPS", map[string]string{"latitude": "Wajib untuk metode GPS"})
	}
	return nil
}

func parseDateTime(field string, raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	v := strings.TrimSpace(*raw)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02T15:04:05"} {
		var (
			t   time.Time
			err error
		)
		if layout == time.RFC3339 {
			t, err = time.Parse(layout, v)
		} else {
			t, err = time.ParseInLocation(layout, v, time.Local)
		}
		if err == nil {
			return &t, nil
		}
	}
	return nil, response.Unprocessable("Format waktu tidak valid", map[string]string{field: "Format harus YYYY-MM-DDTHH:MM"})
}

func dateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func toDecimal(f *float64) *decimal.Decimal {
	if f == nil {
		return nil
	}
	d := decimal.NewFromFloat(*f).Round(7)
	return &d
}

func uniqueIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func containsID(ids []int64, id int64) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}
