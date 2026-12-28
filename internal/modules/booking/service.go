package booking

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/internal/modules/doctor_schedule"
	"github.com/rs-simrs/go-simrs/internal/modules/queue"
	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// SlotReserver memastikan kuota jadwal (diimplementasikan doctor_schedule.Service).
type SlotReserver interface {
	ReserveSlot(ctx context.Context, tx *gorm.DB, scheduleID int64, date time.Time, payerType string, online bool) (*doctor_schedule.SessionAvailability, error)
}

// TicketIssuer menerbitkan tiket antrean (diimplementasikan queue.Service).
type TicketIssuer interface {
	IssueTicket(ctx context.Context, tx *gorm.DB, in queue.IssueInput) (*queue.Ticket, error)
	Get(ctx context.Context, id int64) (*queue.TicketResponse, error)
}

// MaxDaysAhead adalah batas hari booking ke depan.
const MaxDaysAhead = 90

// Service adalah logika bisnis booking.
type Service interface {
	List(ctx context.Context, q ListQuery) ([]BookingResponse, int64, error)
	Get(ctx context.Context, id int64) (*BookingResponse, error)
	GetByCode(ctx context.Context, code string) (*BookingResponse, error)
	Create(ctx context.Context, req BookingRequest) (*BookingResponse, error)
	CheckIn(ctx context.Context, id int64, req CheckInRequest) (*CheckInResponse, error)
	Cancel(ctx context.Context, id int64, reason string) (*BookingResponse, error)
	MarkNoShow(ctx context.Context) (*NoShowResult, error)
}

type service struct {
	db     *gorm.DB
	repo   Repository
	slots  SlotReserver
	queues TicketIssuer
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository, slots SlotReserver, queues TicketIssuer) Service {
	return &service{db: db, repo: repo, slots: slots, queues: queues}
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

func clean(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

func toResponse(r *bookingRow) BookingResponse {
	out := BookingResponse{
		ID: r.ID, BookingCode: r.BookingCode, PatientID: r.PatientID, PatientName: r.PatientName, MedicalRecordNo: r.MedicalRecordNo,
		GuestName: r.GuestName, GuestNIK: r.GuestNIK, GuestPhone: r.GuestPhone, IsNewPatient: r.PatientID == nil,
		PolyclinicID: r.PolyclinicID, PolyclinicName: r.PolyclinicName, DoctorID: r.DoctorID, DoctorName: r.DoctorName,
		ScheduleID: r.ScheduleID, BookingDate: response.DateString(r.BookingDate), QueueNo: r.QueueNo, Channel: r.Channel,
		PayerType: r.PayerType, PayerID: r.PayerID, PayerName: r.PayerName, BPJSReferralNo: r.BPJSReferralNo,
		BPJSControlLetterNo: r.BPJSControlLetterNo, Status: r.Status, CancelReason: r.CancelReason, CheckinAt: r.CheckinAt,
		CreatedAt: r.CreatedAt,
	}
	switch {
	case r.PatientName != nil:
		out.DisplayName = *r.PatientName
	case r.GuestName != nil:
		out.DisplayName = *r.GuestName
	}
	if r.EstimatedTime != "" {
		v := response.ClockString(string(r.EstimatedTime))
		out.EstimatedTime = &v
	}
	if r.SessionStart != nil && r.SessionEnd != nil {
		v := response.ClockString(string(*r.SessionStart)) + "-" + response.ClockString(string(*r.SessionEnd))
		out.SessionTime = &v
	}
	return out
}

func (s *service) row(ctx context.Context, id int64) (*BookingResponse, error) {
	r, err := s.repo.GetRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toResponse(r)
	return &out, nil
}

func (s *service) List(ctx context.Context, q ListQuery) ([]BookingResponse, int64, error) {
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]BookingResponse, len(rows))
	for i := range rows {
		out[i] = toResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) Get(ctx context.Context, id int64) (*BookingResponse, error) { return s.row(ctx, id) }

func (s *service) GetByCode(ctx context.Context, code string) (*BookingResponse, error) {
	r, err := s.repo.GetRowByCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toResponse(r)
	return &out, nil
}

func (s *service) Create(ctx context.Context, req BookingRequest) (*BookingResponse, error) {
	date, err := response.ParseDate("booking_date", req.BookingDate)
	if err != nil {
		return nil, err
	}
	today := response.Today()
	if date.Before(today) {
		return nil, response.Unprocessable("Tanggal booking sudah lewat", map[string]string{"booking_date": "Tidak boleh sebelum hari ini"})
	}
	if date.After(today.AddDate(0, 0, MaxDaysAhead)) {
		return nil, response.Unprocessable("Tanggal booking terlalu jauh", map[string]string{"booking_date": fmt.Sprintf("Maksimal %d hari ke depan", MaxDaysAhead)})
	}

	b := &Booking{Channel: req.Channel, BookingDate: date, Status: "DIBOOKING", ScheduleID: &req.ScheduleID,
		BPJSReferralNo: clean(req.BPJSReferralNo), BPJSControlLetterNo: clean(req.BPJSControlLetterNo)}

	if req.PatientID != nil {
		p, err := s.repo.GetPatient(ctx, *req.PatientID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
			}
			return nil, err
		}
		if p.Status != "AKTIF" {
			return nil, response.Unprocessable("Pasien tidak aktif / sudah di-merge", map[string]string{"patient_id": "Status " + p.Status})
		}
		if p.IsDeceased {
			return nil, response.Unprocessable("Pasien tercatat meninggal dunia", map[string]string{"patient_id": "Pasien meninggal"})
		}
		b.PatientID = &p.ID
		b.GuestName, b.GuestNIK, b.GuestPhone = nil, nil, clean(req.GuestPhone)
	} else {
		name := clean(req.GuestName)
		phone := clean(req.GuestPhone)
		fields := map[string]string{}
		if name == nil {
			fields["guest_name"] = "Wajib diisi untuk pasien baru"
		}
		if phone == nil {
			fields["guest_phone"] = "Wajib diisi untuk pasien baru"
		}
		if len(fields) > 0 {
			return nil, response.Unprocessable("Data calon pasien baru belum lengkap", fields)
		}
		upper := strings.ToUpper(*name)
		b.GuestName, b.GuestNIK, b.GuestPhone = &upper, clean(req.GuestNIK), phone
	}

	payer, err := s.repo.GetPayer(ctx, req.PayerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Penjamin tidak ditemukan/aktif", map[string]string{"payer_id": "Tidak ditemukan"})
		}
		return nil, err
	}
	b.PayerID, b.PayerType = &payer.ID, payer.PayerType
	if payer.PayerType == "BPJS" && b.BPJSReferralNo == nil && b.BPJSControlLetterNo == nil {
		return nil, response.Unprocessable("Pasien JKN wajib menyertakan No. rujukan atau No. surat kontrol",
			map[string]string{"bpjs_referral_no": "Isi No. rujukan FKTP atau No. surat kontrol"})
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		slot, err := s.slots.ReserveSlot(ctx, tx, req.ScheduleID, date, payer.PayerType, req.Channel != "ONSITE")
		if err != nil {
			return err
		}
		b.PolyclinicID = slot.Polyclinic.ID
		actingDoctor := slot.ActingDoctor.ID
		b.DoctorID = &actingDoctor
		b.EstimatedTime = response.Clock(slot.EstimatedNextTime + ":00")

		code, err := docnumber.Daily(ctx, tx, "BOOKING", "BK", time.Now(), 5)
		if err != nil {
			return err
		}
		b.BookingCode = code
		seq, err := docnumber.Next(ctx, tx, fmt.Sprintf("BKQ:%d", req.ScheduleID), date.Format("20060102"))
		if err != nil {
			return err
		}
		qn := fmt.Sprintf("B%d-%03d", slot.SessionNo, seq)
		b.QueueNo = &qn
		if err := s.repo.WithTx(tx).Create(ctx, b); err != nil {
			if name, ok := dberr.UniqueViolation(err); ok && name == "uq_bookings_patient_active" {
				return response.Conflict("Pasien sudah memiliki booking aktif di poliklinik ini pada tanggal tersebut")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, b.ID)
}

func (s *service) CheckIn(ctx context.Context, id int64, req CheckInRequest) (*CheckInResponse, error) {
	var ticketID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		b, err := repo.Get(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if b.Status != "DIBOOKING" {
			return response.Conflict("Booking berstatus " + b.Status + "; check-in tidak dapat dilakukan")
		}
		if response.DateString(b.BookingDate) != response.DateString(response.Today()) {
			return response.Conflict("Check-in hanya dapat dilakukan pada tanggal booking (" + response.DateString(b.BookingDate) + ")")
		}
		if err := repo.Update(ctx, id, map[string]any{"status": "CHECK_IN", "checkin_at": time.Now()}); err != nil {
			return err
		}
		if req.IssueTicket == nil || *req.IssueTicket {
			poli := b.PolyclinicID
			t, err := s.queues.IssueTicket(ctx, tx, queue.IssueInput{Stage: queue.StageAdmisi, PolyclinicID: &poli, DoctorID: b.DoctorID,
				PatientID: b.PatientID, BookingID: &b.ID, Priority: req.Priority})
			if err != nil {
				return err
			}
			ticketID = t.ID
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	bk, err := s.row(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &CheckInResponse{Booking: *bk}
	if ticketID > 0 {
		if out.Ticket, err = s.queues.Get(ctx, ticketID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *service) Cancel(ctx context.Context, id int64, reason string) (*BookingResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		b, err := repo.Get(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if b.Status != "DIBOOKING" && b.Status != "CHECK_IN" {
			return response.Conflict("Booking berstatus " + b.Status + " tidak dapat dibatalkan")
		}
		return repo.Update(ctx, id, map[string]any{"status": "DIBATALKAN", "cancel_reason": strings.TrimSpace(reason)})
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, id)
}

// MarkNoShow menandai booking yang tidak check-in sampai tanggalnya lewat sebagai TIDAK_HADIR (dipanggil job harian).
func (s *service) MarkNoShow(ctx context.Context) (*NoShowResult, error) {
	n, err := s.repo.MarkNoShow(ctx, response.Today())
	if err != nil {
		return nil, err
	}
	return &NoShowResult{Marked: n}, nil
}
