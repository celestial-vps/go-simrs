package queue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis antrean.
type Service interface {
	// IssueTicket menerbitkan tiket di dalam transaksi pemanggil (booking/registrasi).
	IssueTicket(ctx context.Context, tx *gorm.DB, in IssueInput) (*Ticket, error)

	Issue(ctx context.Context, req IssueRequest) (*TicketResponse, error)
	Get(ctx context.Context, id int64) (*TicketResponse, error)
	List(ctx context.Context, q TicketQuery) ([]TicketResponse, int64, error)
	Board(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) (*BoardResponse, error)
	Clusters(ctx context.Context) ([]ClusterResponse, error)

	CallNext(ctx context.Context, req CallNextRequest) (*TicketResponse, error)
	Recall(ctx context.Context, id int64, counterID *int64) (*TicketResponse, error)
	Serve(ctx context.Context, id int64) (*TicketResponse, error)
	Skip(ctx context.Context, id int64) (*TicketResponse, error)
	Finish(ctx context.Context, id int64) (*TicketResponse, error)
	Cancel(ctx context.Context, id int64) (*TicketResponse, error)
	Advance(ctx context.Context, id int64, req AdvanceRequest) (*TicketResponse, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

var stageLetter = map[string]string{
	StageAdmisi: "", StageNurseStation: "P", StageDoctor: "D", StagePharmacy: "", StageCashier: "",
}

var stageLabel = map[string]string{
	StageAdmisi: "loket pendaftaran", StageNurseStation: "nurse station", StageDoctor: "ruang periksa dokter",
	StagePharmacy: "loket farmasi", StageCashier: "kasir",
}

// Status kunjungan saat tiket diterbitkan / mulai dilayani pada tahap tertentu.
var regStatusWaiting = map[string]string{
	StageNurseStation: "MENUNGGU_PERAWAT", StageDoctor: "MENUNGGU_DOKTER", StagePharmacy: "FARMASI", StageCashier: "KASIR",
}
var regStatusServing = map[string]string{
	StageNurseStation: "DIPERIKSA_PERAWAT", StageDoctor: "DIPERIKSA_DOKTER",
}

func notFoundOr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.ErrNotFound
	}
	return err
}

// spell mengeja nomor tiket agar dibaca per karakter oleh text-to-speech (mis. "A 0 1 2" -> "A, nol, satu, dua").
func spell(ticketNo string) string {
	digits := []string{"nol", "satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan"}
	parts := make([]string, 0, len(ticketNo))
	for _, r := range ticketNo {
		switch {
		case r >= '0' && r <= '9':
			parts = append(parts, digits[r-'0'])
		case r == '-' || r == ' ':
		default:
			parts = append(parts, string(r))
		}
	}
	return strings.Join(parts, ", ")
}

func toResponse(r *ticketRow) TicketResponse {
	out := TicketResponse{
		ID: r.ID, ClusterID: r.ClusterID, ClusterCode: r.ClusterCode, ClusterName: r.ClusterName,
		QueueDate: response.DateString(r.QueueDate), TicketNo: r.TicketNo, SequenceNo: r.SequenceNo, Stage: r.Stage,
		PolyclinicID: r.PolyclinicID, PolyclinicName: r.PolyclinicName, DoctorID: r.DoctorID, DoctorName: r.DoctorName,
		CounterID: r.CounterID, CounterName: r.CounterName, PatientID: r.PatientID, PatientName: r.PatientName,
		MedicalRecordNo: r.MedicalRecordNo, BookingID: r.BookingID, RegistrationID: r.RegistrationID, Priority: r.Priority,
		Status: r.Status, CallCount: r.CallCount, IssuedAt: r.IssuedAt, CalledAt: r.CalledAt, ServedAt: r.ServedAt, FinishedAt: r.FinishedAt,
	}
	end := time.Now()
	if r.CalledAt != nil {
		end = *r.CalledAt
	}
	if m := int(end.Sub(r.IssuedAt).Minutes()); m > 0 {
		out.WaitingMinutes = m
	}
	dest := stageLabel[r.Stage]
	if r.CounterName != nil {
		dest = *r.CounterName
	} else if r.PolyclinicName != nil && (r.Stage == StageNurseStation || r.Stage == StageDoctor) {
		dest = dest + " " + *r.PolyclinicName
	}
	out.Announcement = fmt.Sprintf("Nomor antrean %s, silakan menuju %s", spell(r.TicketNo), dest)
	return out
}

func (s *service) row(ctx context.Context, repo Repository, id int64) (*TicketResponse, error) {
	r, err := repo.GetTicketRow(ctx, id)
	if err != nil {
		return nil, notFoundOr(err)
	}
	out := toResponse(r)
	return &out, nil
}

// ================================================================ Penerbitan

func (s *service) IssueTicket(ctx context.Context, tx *gorm.DB, in IssueInput) (*Ticket, error) {
	repo := s.repo.WithTx(tx)
	if in.Stage == "" {
		in.Stage = StageAdmisi
	}
	if _, ok := stageLetter[in.Stage]; !ok {
		return nil, response.Unprocessable("Tahap antrean tidak dikenal", map[string]string{"stage": "Tidak dikenal"})
	}
	// Tahap farmasi & kasir selalu masuk cluster masing-masing.
	switch in.Stage {
	case StagePharmacy:
		in.ClusterID, in.ClusterCode = 0, "FARMASI"
	case StageCashier:
		in.ClusterID, in.ClusterCode = 0, "KASIR"
	}
	if (in.Stage == StageNurseStation || in.Stage == StageDoctor) && in.PolyclinicID == nil {
		return nil, response.Unprocessable("Poliklinik wajib diisi untuk antrean nurse station/dokter", map[string]string{"polyclinic_id": "Wajib diisi"})
	}
	if in.ClusterID == 0 && in.ClusterCode == "" && in.PolyclinicID != nil {
		code, err := repo.PolyclinicCluster(ctx, *in.PolyclinicID)
		if err != nil {
			return nil, response.Unprocessable("Poliklinik tidak ditemukan", map[string]string{"polyclinic_id": "Tidak ditemukan"})
		}
		in.ClusterCode = code
	}
	var (
		c   *Cluster
		err error
	)
	if in.ClusterID > 0 {
		c, err = repo.GetCluster(ctx, in.ClusterID)
	} else {
		c, err = repo.GetClusterByCode(ctx, strings.ToUpper(in.ClusterCode))
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Cluster antrean tidak ditemukan/aktif", map[string]string{"cluster_code": "Tidak ditemukan"})
		}
		return nil, err
	}
	today := response.Today()
	// Nomor urut per poli hanya untuk tahap nurse station & dokter; tahap lain satu urutan per cluster.
	var poli int64
	if in.PolyclinicID != nil && (in.Stage == StageNurseStation || in.Stage == StageDoctor) {
		poli = *in.PolyclinicID
	}
	seq, err := docnumber.Next(ctx, tx, fmt.Sprintf("Q:%d:%s:%d", c.ID, in.Stage, poli), today.Format("20060102"))
	if err != nil {
		return nil, err
	}
	if in.Priority < 0 || in.Priority > 2 {
		in.Priority = 0
	}
	t := &Ticket{
		ClusterID: c.ID, QueueDate: today, TicketNo: fmt.Sprintf("%s%s%03d", c.Prefix, stageLetter[in.Stage], seq), SequenceNo: int(seq),
		Stage: in.Stage, PolyclinicID: in.PolyclinicID, DoctorID: in.DoctorID, PatientID: in.PatientID, BookingID: in.BookingID,
		RegistrationID: in.RegistrationID, Priority: in.Priority, Status: "MENUNGGU", IssuedAt: time.Now(),
	}
	if err := repo.CreateTicket(ctx, t); err != nil {
		return nil, err
	}
	if in.RegistrationID != nil {
		if st, ok := regStatusWaiting[in.Stage]; ok {
			if err := repo.SyncRegistrationStatus(ctx, *in.RegistrationID, st); err != nil {
				return nil, err
			}
		}
	}
	return t, nil
}

func (s *service) Issue(ctx context.Context, req IssueRequest) (*TicketResponse, error) {
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		t, err := s.IssueTicket(ctx, tx, IssueInput{ClusterCode: req.ClusterCode, Stage: req.Stage, PolyclinicID: req.PolyclinicID,
			DoctorID: req.DoctorID, PatientID: req.PatientID, Priority: req.Priority})
		if err != nil {
			return err
		}
		id = t.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, s.repo, id)
}

func (s *service) Get(ctx context.Context, id int64) (*TicketResponse, error) {
	return s.row(ctx, s.repo, id)
}

func (s *service) List(ctx context.Context, q TicketQuery) ([]TicketResponse, int64, error) {
	rows, total, err := s.repo.ListTickets(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]TicketResponse, len(rows))
	for i := range rows {
		out[i] = toResponse(&rows[i])
	}
	return out, total, nil
}

func (s *service) clusterResponse(ctx context.Context, c *Cluster) (ClusterResponse, error) {
	counters, err := s.repo.ListCounters(ctx, c.ID)
	if err != nil {
		return ClusterResponse{}, err
	}
	out := ClusterResponse{ID: c.ID, Code: c.Code, Name: c.Name, Prefix: c.Prefix, DisplayColor: c.DisplayColor, Counters: []CounterRef{}}
	for _, k := range counters {
		out.Counters = append(out.Counters, CounterRef{ID: k.ID, Code: k.Code, Name: k.Name})
	}
	return out, nil
}

func (s *service) Clusters(ctx context.Context) ([]ClusterResponse, error) {
	rows, err := s.repo.ListClusters(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ClusterResponse, 0, len(rows))
	for i := range rows {
		cr, err := s.clusterResponse(ctx, &rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, cr)
	}
	return out, nil
}

// Board menyusun data papan display. Nama & No. RM pasien tidak disertakan (layar publik).
func (s *service) Board(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) (*BoardResponse, error) {
	c, err := s.repo.GetCluster(ctx, clusterID)
	if err != nil {
		return nil, notFoundOr(err)
	}
	cr, err := s.clusterResponse(ctx, c)
	if err != nil {
		return nil, err
	}
	calling, err := s.repo.BoardCalling(ctx, clusterID, date, stage, polyclinicID)
	if err != nil {
		return nil, err
	}
	waiting, err := s.repo.BoardWaiting(ctx, clusterID, date, stage, polyclinicID, 30)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.BoardCounts(ctx, clusterID, date, stage, polyclinicID)
	if err != nil {
		return nil, err
	}
	strip := func(rows []ticketRow) []TicketResponse {
		out := make([]TicketResponse, len(rows))
		for i := range rows {
			out[i] = toResponse(&rows[i])
			out[i].PatientName, out[i].MedicalRecordNo, out[i].PatientID = nil, nil, nil
		}
		return out
	}
	return &BoardResponse{Cluster: cr, Date: response.DateString(date), Calling: strip(calling), Waiting: strip(waiting),
		Counts: counts, ServerTime: time.Now()}, nil
}

// ================================================================ Pemanggilan

func (s *service) CallNext(ctx context.Context, req CallNextRequest) (*TicketResponse, error) {
	var id int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		counter, err := repo.GetCounter(ctx, req.CounterID)
		if err != nil {
			return response.Unprocessable("Loket tidak ditemukan/aktif", map[string]string{"counter_id": "Tidak ditemukan"})
		}
		poli := req.PolyclinicID
		if poli == nil {
			poli = counter.PolyclinicID
		}
		if (req.Stage == StageNurseStation || req.Stage == StageDoctor) && poli == nil {
			return response.Unprocessable("Pilih poliklinik untuk memanggil antrean nurse station/dokter", map[string]string{"polyclinic_id": "Wajib diisi"})
		}
		t, err := repo.NextWaiting(ctx, counter.ClusterID, response.Today(), req.Stage, poli)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.NewError(404, "Tidak ada antrean yang menunggu")
			}
			return err
		}
		now := time.Now()
		if err := repo.UpdateTicket(ctx, t.ID, map[string]any{
			"status": "DIPANGGIL", "counter_id": counter.ID, "called_at": now, "call_count": t.CallCount + 1,
		}); err != nil {
			return err
		}
		id = t.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, s.repo, id)
}

// transition mengunci tiket, memvalidasi status asal, lalu memperbarui field.
func (s *service) transition(ctx context.Context, id int64, from []string, build func(t *Ticket) (map[string]any, error)) (*TicketResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		t, err := repo.GetTicket(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		ok := false
		for _, f := range from {
			if t.Status == f {
				ok = true
				break
			}
		}
		if !ok {
			return response.Conflict(fmt.Sprintf("Tiket %s berstatus %s; aksi tidak dapat dilakukan", t.TicketNo, t.Status))
		}
		if response.DateString(t.QueueDate) != response.DateString(response.Today()) && t.Status != "DILAYANI" {
			return response.Conflict("Tiket bukan antrean hari ini")
		}
		fields, err := build(t)
		if err != nil {
			return err
		}
		if err := repo.UpdateTicket(ctx, id, fields); err != nil {
			return err
		}
		if t.RegistrationID != nil && fields["status"] == "DILAYANI" {
			if st, ok := regStatusServing[t.Stage]; ok {
				return repo.SyncRegistrationStatus(ctx, *t.RegistrationID, st)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, s.repo, id)
}

func (s *service) Recall(ctx context.Context, id int64, counterID *int64) (*TicketResponse, error) {
	return s.transition(ctx, id, []string{"DIPANGGIL", "DILEWATI", "MENUNGGU"}, func(t *Ticket) (map[string]any, error) {
		fields := map[string]any{"status": "DIPANGGIL", "called_at": time.Now(), "call_count": t.CallCount + 1}
		if counterID != nil {
			c, err := s.repo.GetCounter(ctx, *counterID)
			if err != nil || c.ClusterID != t.ClusterID {
				return nil, response.Unprocessable("Loket tidak sesuai cluster tiket", map[string]string{"counter_id": "Tidak sesuai"})
			}
			fields["counter_id"] = c.ID
		} else if t.CounterID == nil {
			return nil, response.Unprocessable("Pilih loket pemanggil", map[string]string{"counter_id": "Wajib diisi"})
		}
		return fields, nil
	})
}

func (s *service) Serve(ctx context.Context, id int64) (*TicketResponse, error) {
	return s.transition(ctx, id, []string{"DIPANGGIL"}, func(*Ticket) (map[string]any, error) {
		return map[string]any{"status": "DILAYANI", "served_at": time.Now()}, nil
	})
}

func (s *service) Skip(ctx context.Context, id int64) (*TicketResponse, error) {
	return s.transition(ctx, id, []string{"DIPANGGIL"}, func(*Ticket) (map[string]any, error) {
		return map[string]any{"status": "DILEWATI"}, nil
	})
}

func (s *service) Finish(ctx context.Context, id int64) (*TicketResponse, error) {
	return s.transition(ctx, id, []string{"DIPANGGIL", "DILAYANI"}, func(t *Ticket) (map[string]any, error) {
		now := time.Now()
		fields := map[string]any{"status": "SELESAI", "finished_at": now}
		if t.ServedAt == nil {
			fields["served_at"] = now
		}
		return fields, nil
	})
}

func (s *service) Cancel(ctx context.Context, id int64) (*TicketResponse, error) {
	return s.transition(ctx, id, []string{"MENUNGGU", "DIPANGGIL", "DILEWATI"}, func(*Ticket) (map[string]any, error) {
		return map[string]any{"status": "BATAL", "finished_at": time.Now()}, nil
	})
}

// Advance menutup tiket saat ini dan menerbitkan tiket tahap berikutnya dengan prioritas & data kunjungan yang sama.
func (s *service) Advance(ctx context.Context, id int64, req AdvanceRequest) (*TicketResponse, error) {
	order := map[string]int{StageAdmisi: 0, StageNurseStation: 1, StageDoctor: 2, StagePharmacy: 3, StageCashier: 4}
	var newID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		t, err := repo.GetTicket(ctx, id, true)
		if err != nil {
			return notFoundOr(err)
		}
		if t.Status != "DIPANGGIL" && t.Status != "DILAYANI" && t.Status != "SELESAI" {
			return response.Conflict(fmt.Sprintf("Tiket %s berstatus %s; panggil/layani terlebih dahulu", t.TicketNo, t.Status))
		}
		if order[req.NextStage] <= order[t.Stage] {
			return response.Unprocessable("Tahap berikutnya harus setelah tahap saat ini", map[string]string{"next_stage": "Tidak valid"})
		}
		if t.Status != "SELESAI" {
			now := time.Now()
			fields := map[string]any{"status": "SELESAI", "finished_at": now}
			if t.ServedAt == nil {
				fields["served_at"] = now
			}
			if err := repo.UpdateTicket(ctx, t.ID, fields); err != nil {
				return err
			}
		}
		if t.RegistrationID != nil {
			if open, err := repo.OpenTicketForRegistration(ctx, *t.RegistrationID, req.NextStage); err == nil && open != nil {
				return response.Conflict(fmt.Sprintf("Kunjungan ini sudah memiliki antrean %s (%s)", req.NextStage, open.TicketNo))
			} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		poli, doctor := t.PolyclinicID, t.DoctorID
		if req.PolyclinicID != nil {
			poli = req.PolyclinicID
		}
		if req.DoctorID != nil {
			doctor = req.DoctorID
		}
		in := IssueInput{Stage: req.NextStage, PolyclinicID: poli, DoctorID: doctor, PatientID: t.PatientID, BookingID: t.BookingID,
			RegistrationID: t.RegistrationID, Priority: t.Priority}
		if req.NextStage == StageNurseStation || req.NextStage == StageDoctor {
			if req.PolyclinicID == nil {
				in.ClusterID = t.ClusterID
			}
		}
		nt, err := s.IssueTicket(ctx, tx, in)
		if err != nil {
			return err
		}
		newID = nt.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.row(ctx, s.repo, newID)
}
