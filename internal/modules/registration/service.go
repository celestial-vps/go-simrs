package registration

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

// SlotReserver memastikan kuota jadwal (doctor_schedule.Service).
type SlotReserver interface {
	ReserveSlot(ctx context.Context, tx *gorm.DB, scheduleID int64, date time.Time, payerType string, online bool) (*doctor_schedule.SessionAvailability, error)
}

// TicketIssuer menerbitkan tiket antrean (queue.Service).
type TicketIssuer interface {
	IssueTicket(ctx context.Context, tx *gorm.DB, in queue.IssueInput) (*queue.Ticket, error)
	Get(ctx context.Context, id int64) (*queue.TicketResponse, error)
}

// Service adalah logika bisnis registrasi kunjungan.
type Service interface {
	List(ctx context.Context, q ListQuery) ([]RegistrationResponse, int64, error)
	Get(ctx context.Context, id int64) (*RegistrationResponse, error)
	Create(ctx context.Context, req RegistrationRequest, userID int64) (*CreateResponse, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*RegistrationResponse, error)
	Cancel(ctx context.Context, id int64, reason string) (*RegistrationResponse, error)

	// RegisterInpatient membuat registrasi RAWAT_INAP di dalam transaksi ADT. Mengembalikan id & nomor registrasi.
	RegisterInpatient(ctx context.Context, tx *gorm.DB, in InpatientInput) (*Registration, error)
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

func toResponse(r *registrationRow) RegistrationResponse {
	return RegistrationResponse{
		ID: r.ID, RegistrationNo: r.RegistrationNo, PatientID: r.PatientID, MedicalRecordNo: r.MedicalRecordNo,
		PatientName: r.PatientName, PatientGender: r.PatientGender, PatientBirthDate: response.DateString(r.PatientBirth),
		VisitType: r.VisitType, RegistrationAt: r.RegistrationAt, PolyclinicID: r.PolyclinicID, PolyclinicName: r.PolyclinicName,
		DoctorID: r.DoctorID, DoctorName: r.DoctorName, ScheduleID: r.ScheduleID, BookingID: r.BookingID, BookingCode: r.BookingCode,
		ParentRegistrationID: r.ParentRegistrationID, ParentRegistrationNo: r.ParentNo, PayerID: r.PayerID, PayerName: r.PayerName,
		PayerType: r.PayerType, MemberClass: r.MemberClass, IsNewPatient: r.IsNewPatient, ReferralType: r.ReferralType,
		ReferralNo: r.ReferralNo, ReferralFrom: r.ReferralFrom, VisitReason: r.VisitReason, Status: r.Status, SEPNo: r.SEPNo,
		BillStatus: r.BillStatus, ClosedAt: r.ClosedAt,
	}
}

func (s *service) row(ctx context.Context, id int64) (*RegistrationResponse, error) {
	r, err := s.repo.GetRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toResponse(r)
	return &out, nil
}

func (s *service) List(ctx context.Context, q ListQuery) ([]RegistrationResponse, int64, error) {
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]RegistrationResponse, len(rows))
	for i := range rows {
		out[i] = toResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) Get(ctx context.Context, id int64) (*RegistrationResponse, error) {
	return s.row(ctx, id)
}

// validatePatientPayer memeriksa status pasien dan kelengkapan penjamin; mengembalikan penjamin.
func validatePatientPayer(ctx context.Context, repo Repository, patientID, payerID int64) (*patientRef, *payerRef, error) {
	p, err := repo.LockPatient(ctx, patientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, response.Unprocessable("Pasien tidak ditemukan", map[string]string{"patient_id": "Tidak ditemukan"})
		}
		return nil, nil, err
	}
	if p.Status != "AKTIF" {
		return nil, nil, response.Unprocessable("Pasien tidak aktif / sudah di-merge", map[string]string{"patient_id": "Status " + p.Status})
	}
	if p.IsDeceased {
		return nil, nil, response.Unprocessable("Pasien tercatat meninggal dunia", map[string]string{"patient_id": "Pasien meninggal"})
	}
	payer, err := repo.GetPayer(ctx, payerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, response.Unprocessable("Penjamin tidak ditemukan/aktif", map[string]string{"payer_id": "Tidak ditemukan"})
		}
		return nil, nil, err
	}
	if payer.PayerType == "BPJS" && (p.BPJSCardNo == nil || strings.TrimSpace(*p.BPJSCardNo) == "") {
		return nil, nil, response.Unprocessable("No. kartu BPJS pasien belum diisi", map[string]string{"payer_id": "Lengkapi No. kartu BPJS di data pasien / penjamin"})
	}
	return p, payer, nil
}

func uniqueToConflict(err error) error {
	if name, ok := dberr.UniqueViolation(err); ok {
		if name == "uq_registrations_no" {
			return response.Conflict("Nomor registrasi bentrok, silakan ulangi")
		}
		return response.Conflict("Data bentrok dengan data yang sudah ada (" + name + ")")
	}
	return err
}

func (s *service) Create(ctx context.Context, req RegistrationRequest, userID int64) (*CreateResponse, error) {
	if req.VisitType == "RAWAT_JALAN" && req.BookingID == nil && req.ScheduleID == nil {
		return nil, response.Unprocessable("Pilih jadwal dokter untuk kunjungan rawat jalan", map[string]string{"schedule_id": "Wajib diisi"})
	}
	var (
		regID    int64
		ticketID int64
	)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		p, payer, err := validatePatientPayer(ctx, repo, req.PatientID, req.PayerID)
		if err != nil {
			return err
		}
		today := response.Today()
		reg := &Registration{
			PatientID: p.ID, VisitType: req.VisitType, RegistrationAt: time.Now(), PayerID: payer.ID, PayerType: payer.PayerType,
			MemberClass: clean(req.MemberClass), ReferralType: req.ReferralType, ReferralNo: clean(req.ReferralNo),
			ReferralFrom: clean(req.ReferralFrom), VisitReason: clean(req.VisitReason), SEPNo: clean(req.SEPNo),
			Status: "TERDAFTAR", BillStatus: "OPEN",
		}
		if userID > 0 {
			reg.RegisteredBy = &userID
		}

		switch {
		case req.BookingID != nil:
			b, err := repo.LockBooking(ctx, *req.BookingID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return response.Unprocessable("Booking tidak ditemukan", map[string]string{"booking_id": "Tidak ditemukan"})
				}
				return err
			}
			if b.Status != "DIBOOKING" && b.Status != "CHECK_IN" {
				return response.Conflict("Booking berstatus " + b.Status + " tidak dapat diregistrasi")
			}
			if response.DateString(b.BookingDate) != response.DateString(today) {
				return response.Conflict("Booking bukan untuk hari ini (" + response.DateString(b.BookingDate) + ")")
			}
			if b.PatientID != nil && *b.PatientID != p.ID {
				return response.Unprocessable("Booking milik pasien lain", map[string]string{"booking_id": "Pasien tidak sesuai"})
			}
			if doctor_schedule.PayerCategory(b.PayerType) != doctor_schedule.PayerCategory(payer.PayerType) {
				return response.Unprocessable("Penjamin berbeda kategori dengan booking (kuota booking: "+b.PayerType+")",
					map[string]string{"payer_id": "Batalkan booking lalu daftar ulang bila penjamin berubah"})
			}
			reg.BookingID, reg.ScheduleID, reg.DoctorID = &b.ID, b.ScheduleID, b.DoctorID
			poli := b.PolyclinicID
			reg.PolyclinicID = &poli
			if reg.ReferralNo == nil {
				if b.BPJSReferralNo != nil {
					reg.ReferralNo = b.BPJSReferralNo
				} else if b.BPJSControlLetterNo != nil {
					reg.ReferralNo = b.BPJSControlLetterNo
					kontrol := "KONTROL"
					reg.ReferralType = &kontrol
				}
			}
			fields := map[string]any{"status": "SELESAI"}
			if b.PatientID == nil {
				fields["patient_id"] = p.ID
			}
			if b.Status == "DIBOOKING" {
				fields["checkin_at"] = time.Now()
			}
			if err := repo.UpdateBooking(ctx, b.ID, fields); err != nil {
				if name, ok := dberr.UniqueViolation(err); ok && name == "uq_bookings_patient_active" {
					return response.Conflict("Pasien sudah memiliki booking aktif lain di poli ini hari ini")
				}
				return err
			}
		case req.ScheduleID != nil:
			slot, err := s.slots.ReserveSlot(ctx, tx, *req.ScheduleID, today, payer.PayerType, false)
			if err != nil {
				return err
			}
			poli, doctor := slot.Polyclinic.ID, slot.ActingDoctor.ID
			reg.ScheduleID, reg.PolyclinicID, reg.DoctorID = req.ScheduleID, &poli, &doctor
		default:
			if req.PolyclinicID != nil {
				ok, err := repo.PolyclinicExists(ctx, *req.PolyclinicID)
				if err != nil {
					return err
				}
				if !ok {
					return response.Unprocessable("Poliklinik tidak ditemukan", map[string]string{"polyclinic_id": "Tidak ditemukan"})
				}
				reg.PolyclinicID = req.PolyclinicID
			}
			if req.DoctorID != nil {
				ok, err := repo.DoctorExists(ctx, *req.DoctorID)
				if err != nil {
					return err
				}
				if !ok {
					return response.Unprocessable("Dokter tidak ditemukan", map[string]string{"doctor_id": "Tidak ditemukan"})
				}
				reg.DoctorID = req.DoctorID
			}
		}

		if payer.PayerType == "BPJS" && req.VisitType == "RAWAT_JALAN" && reg.ReferralNo == nil {
			return response.Unprocessable("Kunjungan JKN rawat jalan wajib No. rujukan / surat kontrol", map[string]string{"referral_no": "Wajib diisi"})
		}

		// Satu kunjungan aktif per pasien per poli (RJ) / per jenis layanan (lainnya) per hari.
		var poliFilter *int64
		if req.VisitType == "RAWAT_JALAN" {
			poliFilter = reg.PolyclinicID
		}
		if dup, err := repo.ActiveSameDay(ctx, p.ID, req.VisitType, poliFilter, today); err == nil && dup != nil {
			return response.Conflict("Pasien sudah terdaftar hari ini dengan No. registrasi " + dup.RegistrationNo)
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if reg.MemberClass == nil {
			mc, err := repo.PrimaryMemberClass(ctx, p.ID, payer.ID)
			if err != nil {
				return err
			}
			reg.MemberClass = mc
		}
		n, err := repo.CountByPatient(ctx, p.ID)
		if err != nil {
			return err
		}
		reg.IsNewPatient = n == 0

		no, err := docnumber.Daily(ctx, tx, "REG_"+visitPrefix[req.VisitType], visitPrefix[req.VisitType], time.Now(), 5)
		if err != nil {
			return err
		}
		reg.RegistrationNo = no
		if err := repo.Create(ctx, reg); err != nil {
			return uniqueToConflict(err)
		}
		regID = reg.ID

		if req.QueueTicketID != nil {
			if _, err := repo.CompleteAdmisiTicket(ctx, *req.QueueTicketID, reg.ID, p.ID); err != nil {
				return err
			}
		}
		// Rawat jalan langsung masuk antrean nurse station poli tujuan.
		if req.VisitType == "RAWAT_JALAN" && reg.PolyclinicID != nil {
			t, err := s.queues.IssueTicket(ctx, tx, queue.IssueInput{Stage: queue.StageNurseStation, PolyclinicID: reg.PolyclinicID,
				DoctorID: reg.DoctorID, PatientID: &p.ID, BookingID: reg.BookingID, RegistrationID: &reg.ID, Priority: req.Priority})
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
	r, err := s.row(ctx, regID)
	if err != nil {
		return nil, err
	}
	out := &CreateResponse{Registration: *r}
	if ticketID > 0 {
		if out.Ticket, err = s.queues.Get(ctx, ticketID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *service) Update(ctx context.Context, id int64, req UpdateRequest) (*RegistrationResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := repo.Get(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if reg.Status == "BATAL" || reg.BillStatus != "OPEN" {
			return response.Conflict("Kunjungan sudah dibatalkan atau tagihan sudah final; data tidak dapat diubah")
		}
		fields := map[string]any{}
		set := func(col string, v *string) {
			if v != nil {
				fields[col] = clean(v)
			}
		}
		set("sep_no", req.SEPNo)
		set("member_class", req.MemberClass)
		set("referral_no", req.ReferralNo)
		set("referral_from", req.ReferralFrom)
		set("visit_reason", req.VisitReason)
		if req.ReferralType != nil {
			fields["referral_type"] = *req.ReferralType
		}
		return repo.Update(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, id)
}

// Cancel membatalkan kunjungan yang belum diperiksa: antrean terbuka dibatalkan dan kuota booking dikembalikan.
func (s *service) Cancel(ctx context.Context, id int64, reason string) (*RegistrationResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := repo.Get(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		switch reg.Status {
		case "TERDAFTAR", "MENUNGGU_PERAWAT", "MENUNGGU_DOKTER":
		default:
			return response.Conflict("Kunjungan berstatus " + reg.Status + " tidak dapat dibatalkan dari pendaftaran")
		}
		if reg.BillStatus != "OPEN" {
			return response.Conflict("Tagihan kunjungan sudah final")
		}
		if reg.VisitType == "RAWAT_INAP" {
			return response.Conflict("Registrasi rawat inap dibatalkan melalui modul ADT")
		}
		if err := repo.Update(ctx, id, map[string]any{"status": "BATAL", "closed_at": time.Now()}); err != nil {
			return err
		}
		if err := repo.CancelOpenTickets(ctx, id); err != nil {
			return err
		}
		if reg.BookingID != nil {
			return repo.UpdateBooking(ctx, *reg.BookingID, map[string]any{"status": "DIBATALKAN",
				"cancel_reason": fmt.Sprintf("Registrasi %s dibatalkan: %s", reg.RegistrationNo, strings.TrimSpace(reason))})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, id)
}

func (s *service) RegisterInpatient(ctx context.Context, tx *gorm.DB, in InpatientInput) (*Registration, error) {
	repo := s.repo.WithTx(tx)
	p, payer, err := validatePatientPayer(ctx, repo, in.PatientID, in.PayerID)
	if err != nil {
		return nil, err
	}
	reg := &Registration{
		PatientID: p.ID, VisitType: "RAWAT_INAP", RegistrationAt: time.Now(), PolyclinicID: in.PolyclinicID, DoctorID: in.DoctorID,
		ParentRegistrationID: in.ParentRegistrationID, PayerID: payer.ID, PayerType: payer.PayerType, MemberClass: clean(in.MemberClass),
		ReferralType: in.ReferralType, ReferralNo: clean(in.ReferralNo), ReferralFrom: clean(in.ReferralFrom),
		VisitReason: clean(in.VisitReason), SEPNo: clean(in.SEPNo), Status: "DIRAWAT", BillStatus: "OPEN",
	}
	if in.RegisteredBy > 0 {
		reg.RegisteredBy = &in.RegisteredBy
	}
	if in.ParentRegistrationID != nil {
		parent, err := repo.Get(ctx, *in.ParentRegistrationID, true)
		if err != nil {
			return nil, response.Unprocessable("Registrasi asal tidak ditemukan", map[string]string{"parent_registration_id": "Tidak ditemukan"})
		}
		if parent.PatientID != p.ID {
			return nil, response.Unprocessable("Registrasi asal milik pasien lain", map[string]string{"parent_registration_id": "Pasien tidak sesuai"})
		}
		if parent.Status == "BATAL" {
			return nil, response.Unprocessable("Registrasi asal sudah dibatalkan", map[string]string{"parent_registration_id": "Batal"})
		}
		// Kunjungan asal (IGD/poli) ditutup dengan status DIRAWAT.
		if err := repo.Update(ctx, parent.ID, map[string]any{"status": "DIRAWAT"}); err != nil {
			return nil, err
		}
		if err := repo.CancelOpenTickets(ctx, parent.ID); err != nil {
			return nil, err
		}
	}
	if reg.MemberClass == nil {
		if reg.MemberClass, err = repo.PrimaryMemberClass(ctx, p.ID, payer.ID); err != nil {
			return nil, err
		}
	}
	n, err := repo.CountByPatient(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	reg.IsNewPatient = n == 0
	no, err := docnumber.Daily(ctx, tx, "REG_RI", "RI", time.Now(), 5)
	if err != nil {
		return nil, err
	}
	reg.RegistrationNo = no
	if err := repo.Create(ctx, reg); err != nil {
		return nil, uniqueToConflict(err)
	}
	return reg, nil
}
