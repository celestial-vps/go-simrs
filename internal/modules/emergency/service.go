package emergency

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis IGD.
type Service interface {
	Board(ctx context.Context, activeOnly bool, search string) (*BoardSummary, error)
	Triage(ctx context.Context, registrationID int64, req TriageRequest, userID int64) (*BoardItem, error)
	SeenByDoctor(ctx context.Context, registrationID, userID int64) (*BoardItem, error)
	Activations(ctx context.Context, activeOnly bool) ([]ActivationRow, error)
	Activate(ctx context.Context, req ActivationRequest, userID int64) (*ActivationRow, error)
	UpdateActivation(ctx context.Context, id int64, req ActivationUpdate) (*ActivationRow, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// targetMinutes: batas waktu tanggap dokter per warna triase (Kepmenkes 856/2009 & ESI).
func targetMinutes(color *string) int {
	if color == nil {
		return 5
	}
	switch *color {
	case "MERAH":
		return 0
	case "KUNING":
		return 30
	case "HIJAU":
		return 60
	}
	return 0
}

func decorate(it *BoardItem) {
	it.TargetMinutes = targetMinutes(it.Color)
	start := it.RegistrationAt
	if it.TriagedAt != nil {
		start = *it.TriagedAt
	}
	end := time.Now()
	if it.SeenByDoctorAt != nil {
		end = *it.SeenByDoctorAt
	}
	it.WaitingMinutes = int(math.Max(0, end.Sub(start).Minutes()))
	if it.Color != nil && *it.Color == "HITAM" {
		return
	}
	it.IsOverdue = it.SeenByDoctorAt == nil && (it.TriagedAt == nil && it.WaitingMinutes > 5 || it.TriagedAt != nil && it.WaitingMinutes > it.TargetMinutes)
}

func (s *service) Board(ctx context.Context, activeOnly bool, search string) (*BoardSummary, error) {
	rows, err := s.repo.Board(ctx, activeOnly, strings.TrimSpace(search))
	if err != nil {
		return nil, err
	}
	out := &BoardSummary{Items: []BoardItem{}, ByColor: map[string]int{"MERAH": 0, "KUNING": 0, "HIJAU": 0, "HITAM": 0}}
	sum, n := 0, 0
	for i := range rows {
		decorate(&rows[i])
		if rows[i].Color == nil {
			out.Untriaged++
		} else {
			out.ByColor[*rows[i].Color]++
		}
		if rows[i].ResponseMinutes != nil {
			sum += *rows[i].ResponseMinutes
			n++
		}
	}
	out.Items = append(out.Items, rows...)
	if n > 0 {
		out.AvgRespMin = math.Round(float64(sum)/float64(n)*10) / 10
	}
	return out, nil
}

func colorFor(level int16, doa bool) string {
	switch {
	case doa:
		return "HITAM"
	case level <= 2:
		return "MERAH"
	case level == 3:
		return "KUNING"
	default:
		return "HIJAU"
	}
}

func (s *service) item(ctx context.Context, registrationID int64) (*BoardItem, error) {
	it, err := s.repo.BoardItem(ctx, registrationID)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	decorate(it)
	return it, nil
}

func (s *service) Triage(ctx context.Context, registrationID int64, req TriageRequest, userID int64) (*BoardItem, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := clinical.GetRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		if err := reg.EnsureOpen(); err != nil {
			return err
		}
		if reg.VisitType != "IGD" && reg.VisitType != "PONEK" {
			return response.Conflict("Triase hanya untuk kunjungan IGD/PONEK")
		}
		t, err := repo.GetTriage(ctx, reg.ID, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if t == nil {
			t = &Triage{RegistrationID: reg.ID, PatientID: reg.PatientID, TriagedAt: time.Now()}
		}
		method := req.Method
		if method == "" {
			method = "ESI"
		}
		t.Method, t.Level, t.Color = method, req.Level, colorFor(req.Level, req.DeathOnArrival)
		t.ChiefComplaint, t.MechanismOfInjury, t.ArrivalMode = strings.TrimSpace(req.ChiefComplaint), clinical.Clean(req.MechanismOfInjury), clinical.Clean(req.ArrivalMode)
		t.NeedsResources, t.TriagedBy = req.NeedsResources, &st.EmployeeID
		if req.Systolic != nil || req.HeartRate != nil || req.SpO2 != nil || req.RespiratoryRate != nil || req.GCSEye != nil || req.TemperatureC != nil {
			vid, err := repo.CreateVital(ctx, reg.ID, reg.PatientID, req, st.EmployeeID)
			if err != nil {
				return err
			}
			t.VitalSignID = &vid
		}
		if err := repo.SaveTriage(ctx, t); err != nil {
			return err
		}
		if reg.Status == "TERDAFTAR" {
			return tx.Exec("UPDATE registrations SET status = 'MENUNGGU_DOKTER' WHERE id = ?", reg.ID).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.item(ctx, registrationID)
}

// SeenByDoctor mencatat waktu dokter pertama memeriksa (response time IGD).
func (s *service) SeenByDoctor(ctx context.Context, registrationID, userID int64) (*BoardItem, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(false); err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		t, err := repo.GetTriage(ctx, registrationID, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Conflict("Pasien belum ditriase")
			}
			return err
		}
		if t.SeenByDoctorAt != nil {
			return response.Conflict("Waktu tanggap dokter sudah tercatat")
		}
		now := time.Now()
		mins := int(math.Max(0, now.Sub(t.TriagedAt).Minutes()))
		t.SeenByDoctorAt, t.ResponseMinutes = &now, &mins
		if err := repo.SaveTriage(ctx, t); err != nil {
			return err
		}
		// Dokter IGD yang pertama memeriksa menjadi dokter kunjungan bila belum diisi.
		return tx.Exec(`UPDATE registrations SET status = 'DIPERIKSA_DOKTER', doctor_id = coalesce(doctor_id, ?)
			WHERE id = ? AND status IN ('TERDAFTAR','MENUNGGU_DOKTER')`, *st.DoctorID, registrationID).Error
	})
	if err != nil {
		return nil, err
	}
	return s.item(ctx, registrationID)
}

func (s *service) Activations(ctx context.Context, activeOnly bool) ([]ActivationRow, error) {
	rows, err := s.repo.Activations(ctx, activeOnly)
	if rows == nil {
		rows = []ActivationRow{}
	}
	return rows, err
}

func (s *service) Activate(ctx context.Context, req ActivationRequest, userID int64) (*ActivationRow, error) {
	a := &Activation{CodeType: req.CodeType, Location: strings.TrimSpace(req.Location), ActivatedAt: time.Now(), Notes: clinical.Clean(req.Notes)}
	if userID > 0 {
		a.ActivatedBy = &userID
	}
	if req.RegistrationID != nil {
		reg, err := clinical.GetRegistration(ctx, s.db, *req.RegistrationID, false)
		if err != nil {
			return nil, response.Unprocessable("Registrasi tidak ditemukan", map[string]string{"registration_id": "Tidak ditemukan"})
		}
		a.RegistrationID, a.PatientID = &reg.ID, &reg.PatientID
	}
	if err := s.repo.CreateActivation(ctx, a); err != nil {
		return nil, err
	}
	return s.repo.ActivationRow(ctx, a.ID)
}

func (s *service) UpdateActivation(ctx context.Context, id int64, req ActivationUpdate) (*ActivationRow, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		a, err := repo.GetActivation(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if a.EndedAt != nil {
			return response.Conflict("Aktivasi sudah diakhiri")
		}
		now := time.Now()
		fields := map[string]any{}
		if len(req.TeamMembers) > 0 && string(req.TeamMembers) != "null" {
			fields["team_members"] = string(req.TeamMembers)
		}
		if req.Notes != nil {
			fields["notes"] = clinical.Clean(req.Notes)
		}
		switch req.Action {
		case "TEAM_ARRIVED":
			if a.TeamArrivedAt != nil {
				return response.Conflict("Kedatangan tim sudah tercatat")
			}
			fields["team_arrived_at"] = now
		case "END":
			if a.TeamArrivedAt == nil {
				fields["team_arrived_at"] = now
			}
			if clinical.Clean(req.Outcome) == nil {
				return response.Unprocessable("Hasil/outcome wajib diisi saat mengakhiri kode", map[string]string{"outcome": "Wajib diisi"})
			}
			fields["ended_at"], fields["outcome"], fields["door_to_needle_minutes"] = now, clinical.Clean(req.Outcome), req.DoorToNeedleMinutes
		}
		return repo.UpdateActivation(ctx, id, fields)
	})
	if err != nil {
		return nil, err
	}
	return s.repo.ActivationRow(ctx, id)
}
