package surgery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/dberr"
	"github.com/rs-simrs/go-simrs/pkg/docnumber"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis IBS.
type Service interface {
	Rooms(ctx context.Context) ([]Room, error)
	Board(ctx context.Context, date time.Time) ([]RoomBoard, error)
	Candidates(ctx context.Context, search string) ([]CandidateRow, error)
	Staff(ctx context.Context, search, role string) ([]StaffRow, error)
	ChecklistTemplate() []ChecklistPhaseDef

	Schedules(ctx context.Context, q ScheduleQuery) ([]ScheduleRow, error)
	Detail(ctx context.Context, id int64) (*ScheduleDetail, error)
	Create(ctx context.Context, req ScheduleRequest, userID int64) (*ScheduleDetail, error)
	Update(ctx context.Context, id int64, req ScheduleRequest) (*ScheduleDetail, error)
	ChangeStatus(ctx context.Context, id int64, req StatusRequest, userID int64) (*ScheduleDetail, error)
	ReplaceTeam(ctx context.Context, id int64, req TeamRequest) (*ScheduleDetail, error)

	SaveChecklist(ctx context.Context, id int64, phase string, req ChecklistRequest, userID int64) (*ScheduleDetail, error)
	SaveReport(ctx context.Context, id int64, req ReportRequest, userID int64) (*ScheduleDetail, error)
	SignReport(ctx context.Context, id int64, userID int64) (*ScheduleDetail, error)

	Implants(ctx context.Context, search string) ([]ImplantRow, error)
	AddImplant(ctx context.Context, id int64, req ImplantRequest) (*ScheduleDetail, error)
	ExplantImplant(ctx context.Context, implantID int64) (*ImplantRow, error)
	DeleteImplant(ctx context.Context, implantID int64) (int64, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// ------------------------------------------------------------ WHO Surgical Safety Checklist

var phaseOrder = []string{"SIGN_IN", "TIME_OUT", "SIGN_OUT"}

var checklistTemplate = []ChecklistPhaseDef{
	{Phase: "SIGN_IN", Title: "Sign In", Description: "Sebelum induksi anestesi (minimal perawat & dokter anestesi)", Items: []ChecklistItemDef{
		{Key: "identity_confirmed", Label: "Pasien telah mengonfirmasi identitas, lokasi operasi, prosedur, dan persetujuan tindakan (informed consent)"},
		{Key: "site_marked", Label: "Lokasi operasi telah ditandai", AllowNA: true},
		{Key: "anesthesia_check", Label: "Pemeriksaan mesin anestesi dan obat-obatan lengkap"},
		{Key: "pulse_oximeter", Label: "Pulse oksimeter terpasang pada pasien dan berfungsi"},
		{Key: "allergy_checked", Label: "Riwayat alergi pasien telah diperiksa dan dikomunikasikan"},
		{Key: "airway_risk", Label: "Risiko kesulitan jalan napas/aspirasi dinilai; alat dan bantuan tersedia bila berisiko"},
		{Key: "blood_loss_risk", Label: "Risiko perdarahan >500 mL (7 mL/kg pada anak) dinilai; akses IV dan cairan/darah tersedia bila berisiko"},
	}},
	{Phase: "TIME_OUT", Title: "Time Out", Description: "Sebelum insisi kulit (perawat, dokter anestesi, dan operator)", Items: []ChecklistItemDef{
		{Key: "team_introduced", Label: "Seluruh anggota tim telah memperkenalkan nama dan perannya"},
		{Key: "confirm_patient", Label: "Operator, anestesi, dan perawat mengonfirmasi nama pasien, prosedur, dan lokasi insisi"},
		{Key: "antibiotic_prophylaxis", Label: "Antibiotik profilaksis telah diberikan dalam 60 menit terakhir", AllowNA: true},
		{Key: "surgeon_review", Label: "Operator: langkah kritis/tak terduga, lama operasi, dan antisipasi kehilangan darah telah disampaikan"},
		{Key: "anesthesia_review", Label: "Anestesi: kekhawatiran khusus terkait pasien telah disampaikan"},
		{Key: "nursing_review", Label: "Perawat: sterilitas (termasuk hasil indikator) terkonfirmasi; masalah peralatan telah disampaikan"},
		{Key: "imaging_displayed", Label: "Pencitraan penting telah ditampilkan", AllowNA: true},
	}},
	{Phase: "SIGN_OUT", Title: "Sign Out", Description: "Sebelum pasien meninggalkan kamar operasi", Items: []ChecklistItemDef{
		{Key: "procedure_recorded", Label: "Perawat mengonfirmasi secara lisan nama prosedur yang dicatat"},
		{Key: "counts_correct", Label: "Jumlah instrumen, kasa, dan jarum sesuai (lengkap)"},
		{Key: "specimen_labelled", Label: "Spesimen telah diberi label (termasuk nama pasien)", AllowNA: true},
		{Key: "equipment_problems", Label: "Masalah peralatan yang perlu ditangani telah dicatat"},
		{Key: "recovery_review", Label: "Operator, anestesi, dan perawat meninjau perhatian utama untuk pemulihan dan tata laksana pasien"},
	}},
}

func phaseDef(phase string) (*ChecklistPhaseDef, int) {
	for i := range checklistTemplate {
		if checklistTemplate[i].Phase == phase {
			return &checklistTemplate[i], i
		}
	}
	return nil, -1
}

func (s *service) ChecklistTemplate() []ChecklistPhaseDef { return checklistTemplate }

// ------------------------------------------------------------ status

// transitions: status asal -> status tujuan yang diizinkan.
var transitions = map[string][]string{
	"TERJADWAL":   {"PRA_OP", "DITUNDA", "BATAL"},
	"PRA_OP":      {"BERLANGSUNG", "DITUNDA", "BATAL"},
	"BERLANGSUNG": {"RECOVERY", "SELESAI"},
	"RECOVERY":    {"SELESAI"},
	"DITUNDA":     {"TERJADWAL", "BATAL"},
}

func allowed(from, to string) bool {
	for _, x := range transitions[from] {
		if x == to {
			return true
		}
	}
	return false
}

func (s *service) Rooms(ctx context.Context) ([]Room, error) {
	rows, err := s.repo.Rooms(ctx, false)
	if rows == nil {
		rows = []Room{}
	}
	return rows, err
}

func dayRange(d time.Time) (time.Time, time.Time) {
	start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
	return start, start.AddDate(0, 0, 1)
}

// Board: semua kamar aktif beserta jadwal pada tanggal tertentu.
func (s *service) Board(ctx context.Context, date time.Time) ([]RoomBoard, error) {
	rooms, err := s.repo.Rooms(ctx, true)
	if err != nil {
		return nil, err
	}
	from, to := dayRange(date)
	rows, err := s.repo.Schedules(ctx, ScheduleQuery{From: from, To: to})
	if err != nil {
		return nil, err
	}
	byRoom := map[int64][]ScheduleRow{}
	for _, r := range rows {
		byRoom[r.OperatingRoomID] = append(byRoom[r.OperatingRoomID], r)
	}
	out := make([]RoomBoard, 0, len(rooms))
	for _, rm := range rooms {
		b := RoomBoard{Room: rm, Schedules: byRoom[rm.ID]}
		if b.Schedules == nil {
			b.Schedules = []ScheduleRow{}
		}
		for _, sc := range b.Schedules {
			if sc.Status == "BERLANGSUNG" {
				b.InUse = true
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *service) Candidates(ctx context.Context, search string) ([]CandidateRow, error) {
	rows, err := s.repo.Candidates(ctx, strings.TrimSpace(search))
	if rows == nil {
		rows = []CandidateRow{}
	}
	return rows, err
}

func (s *service) Staff(ctx context.Context, search, role string) ([]StaffRow, error) {
	rows, err := s.repo.Staff(ctx, strings.TrimSpace(search), strings.ToUpper(role))
	if rows == nil {
		rows = []StaffRow{}
	}
	return rows, err
}

func (s *service) Schedules(ctx context.Context, q ScheduleQuery) ([]ScheduleRow, error) {
	if q.To.Sub(q.From) > 62*24*time.Hour {
		return nil, response.BadRequest("Rentang maksimal 62 hari")
	}
	q.Search = strings.TrimSpace(q.Search)
	rows, err := s.repo.Schedules(ctx, q)
	if rows == nil {
		rows = []ScheduleRow{}
	}
	return rows, err
}

func parseItems(raw string) []ChecklistItem {
	var items []ChecklistItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil || items == nil {
		return []ChecklistItem{}
	}
	return items
}

func (s *service) Detail(ctx context.Context, id int64) (*ScheduleDetail, error) {
	row, err := s.repo.ScheduleRow(ctx, id)
	if err != nil {
		return nil, clinical.NotFoundOr(err)
	}
	d := &ScheduleDetail{ScheduleRow: *row}
	if d.Team, err = s.repo.Team(ctx, id); err != nil {
		return nil, err
	}
	if d.Team == nil {
		d.Team = []TeamRow{}
	}
	lists, names, err := s.repo.Checklists(ctx, id)
	if err != nil {
		return nil, err
	}
	byPhase := map[string]Checklist{}
	for _, c := range lists {
		byPhase[c.Phase] = c
	}
	for _, def := range checklistTemplate {
		cr := ChecklistRow{Phase: def.Phase}
		if c, ok := byPhase[def.Phase]; ok {
			cr.Items, cr.IsComplete, cr.CompletedAt = parseItems(c.Items), c.IsComplete, c.CompletedAt
			if c.CompletedBy != nil {
				if n, ok := names[*c.CompletedBy]; ok {
					cr.CompletedByName = &n
				}
			}
		} else {
			cr.Items = make([]ChecklistItem, 0, len(def.Items))
			for _, it := range def.Items {
				cr.Items = append(cr.Items, ChecklistItem{Key: it.Key, Label: it.Label})
			}
		}
		d.Checklists = append(d.Checklists, cr)
	}
	if d.Report, err = s.repo.ReportRow(ctx, id); err != nil {
		return nil, err
	}
	if d.Implants, err = s.repo.Implants(ctx, id, ""); err != nil {
		return nil, err
	}
	if d.Implants == nil {
		d.Implants = []ImplantRow{}
	}
	d.NextStatuses = transitions[d.Status]
	if d.NextStatuses == nil {
		d.NextStatuses = []string{}
	}
	return d, nil
}

// ------------------------------------------------------------ jadwal

type planned struct {
	start, end time.Time
}

func parsePlan(req ScheduleRequest) (*planned, error) {
	start, err := clinical.ParseTime("planned_start", &req.PlannedStart)
	if err != nil {
		return nil, err
	}
	end, err := clinical.ParseTime("planned_end", &req.PlannedEnd)
	if err != nil {
		return nil, err
	}
	if !end.After(start) {
		return nil, response.Unprocessable("Jam selesai harus setelah jam mulai", map[string]string{"planned_end": "Harus > jam mulai"})
	}
	if end.Sub(start) > 24*time.Hour {
		return nil, response.Unprocessable("Durasi rencana operasi maksimal 24 jam", map[string]string{"planned_end": "Maksimal 24 jam"})
	}
	// Elektif tidak boleh dijadwalkan mundur; CITO/URGENT boleh dicatat sejak beberapa menit lalu.
	limit := time.Now().Add(-15 * time.Minute)
	if req.Urgency != "ELEKTIF" {
		limit = time.Now().Add(-6 * time.Hour)
	}
	if start.Before(limit) {
		return nil, response.Unprocessable("Jam mulai sudah lewat", map[string]string{"planned_start": "Tidak boleh di masa lalu"})
	}
	return &planned{start: start, end: end}, nil
}

func describeConflict(prefix string, rows []ScheduleRow) error {
	c := rows[0]
	return response.Conflict(fmt.Sprintf("%s: %s (%s, %s–%s, %s)", prefix, c.ScheduleNo, c.PatientName,
		c.PlannedStart.Local().Format("02/01 15:04"), c.PlannedEnd.Local().Format("15:04"), c.RoomCode))
}

// validateDoctors memeriksa operator & anestesi: dokter aktif, bukan PPDS/Koas (operator), STR/SIP berlaku, tidak bentrok.
func (s *service) validateDoctors(ctx context.Context, repo Repository, req ScheduleRequest, p *planned, excludeID int64) (*doctorInfo, *doctorInfo, error) {
	op, err := repo.DoctorInfo(ctx, req.OperatorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, response.Unprocessable("Operator tidak ditemukan", map[string]string{"operator_id": "Tidak ditemukan"})
		}
		return nil, nil, err
	}
	if op.EmployeeStatus != "AKTIF" {
		return nil, nil, response.Unprocessable("Operator tidak aktif", map[string]string{"operator_id": "Status pegawai " + op.EmployeeStatus})
	}
	if op.EmployeeType == "PPDS" || op.EmployeeType == "KOAS" {
		return nil, nil, response.Unprocessable("PPDS/Koas tidak dapat menjadi operator penanggung jawab", map[string]string{"operator_id": "Pilih DPJP bedah"})
	}
	ok, err := clinical.CanPractice(ctx, s.db, op.DoctorID, p.start)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		return nil, nil, response.Unprocessable("STR/SIP operator tidak berlaku pada tanggal operasi", map[string]string{"operator_id": "Izin praktik tidak berlaku"})
	}
	if c, err := repo.OperatorConflicts(ctx, op.DoctorID, p.start, p.end, excludeID); err != nil {
		return nil, nil, err
	} else if len(c) > 0 {
		return nil, nil, describeConflict("Operator sudah terjadwal pada jam tersebut", c)
	}
	var an *doctorInfo
	if req.AnesthesiologistID != nil {
		if *req.AnesthesiologistID == req.OperatorID {
			return nil, nil, response.Unprocessable("Dokter anestesi harus berbeda dari operator", map[string]string{"anesthesiologist_id": "Harus berbeda"})
		}
		an, err = repo.DoctorInfo(ctx, *req.AnesthesiologistID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, response.Unprocessable("Dokter anestesi tidak ditemukan", map[string]string{"anesthesiologist_id": "Tidak ditemukan"})
			}
			return nil, nil, err
		}
		if !an.IsAnesthesiologist {
			return nil, nil, response.Unprocessable("Dokter yang dipilih bukan dokter anestesi", map[string]string{"anesthesiologist_id": "Bukan Sp.An"})
		}
		ok, err := clinical.CanPractice(ctx, s.db, an.DoctorID, p.start)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			return nil, nil, response.Unprocessable("STR/SIP dokter anestesi tidak berlaku", map[string]string{"anesthesiologist_id": "Izin praktik tidak berlaku"})
		}
		if c, err := repo.OperatorConflicts(ctx, an.DoctorID, p.start, p.end, excludeID); err != nil {
			return nil, nil, err
		} else if len(c) > 0 {
			return nil, nil, describeConflict("Dokter anestesi sudah terjadwal pada jam tersebut", c)
		}
	}
	return op, an, nil
}

// buildTeam memastikan operator & anestesi masuk tim dan semua pegawai valid.
func (s *service) buildTeam(ctx context.Context, repo Repository, team []TeamInput, op, an *doctorInfo) ([]TeamInput, error) {
	seen := map[string]bool{}
	out := []TeamInput{}
	add := func(t TeamInput) {
		k := fmt.Sprintf("%d|%s", t.EmployeeID, t.RoleType)
		if !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
	}
	if op != nil {
		add(TeamInput{EmployeeID: op.EmployeeID, RoleType: "OPERATOR"})
	}
	if an != nil {
		add(TeamInput{EmployeeID: an.EmployeeID, RoleType: "ANESTESI"})
	}
	for _, t := range team {
		add(t)
	}
	ids := map[int64]bool{}
	for _, t := range out {
		ids[t.EmployeeID] = true
	}
	list := make([]int64, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	n, err := repo.EmployeeExists(ctx, list)
	if err != nil {
		return nil, err
	}
	if int(n) != len(list) {
		return nil, response.Unprocessable("Ada anggota tim yang tidak ditemukan/tidak aktif", map[string]string{"team": "Periksa anggota tim"})
	}
	return out, nil
}

func (s *service) Create(ctx context.Context, req ScheduleRequest, userID int64) (*ScheduleDetail, error) {
	p, err := parsePlan(req)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := clinical.GetRegistration(ctx, tx, req.RegistrationID, true)
		if err != nil {
			if errors.Is(err, response.ErrNotFound) {
				return response.Unprocessable("Registrasi tidak ditemukan", map[string]string{"registration_id": "Tidak ditemukan"})
			}
			return err
		}
		if reg.Status == "BATAL" || reg.Status == "SELESAI" || reg.Status == "PULANG" {
			return response.Conflict("Kunjungan sudah ditutup (" + reg.Status + "); buat registrasi baru")
		}
		room, err := repo.LockRoom(ctx, req.OperatingRoomID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Kamar operasi tidak ditemukan", map[string]string{"operating_room_id": "Tidak ditemukan"})
			}
			return err
		}
		if !room.IsActive {
			return response.Unprocessable("Kamar operasi tidak aktif", map[string]string{"operating_room_id": "Tidak aktif"})
		}
		if req.Icd9cmID != nil {
			if ok, err := repo.Icd9Exists(ctx, *req.Icd9cmID); err != nil {
				return err
			} else if !ok {
				return response.Unprocessable("Kode ICD-9-CM tidak ditemukan", map[string]string{"icd9cm_id": "Tidak ditemukan"})
			}
		}
		if c, err := repo.RoomConflicts(ctx, room.ID, p.start, p.end, 0); err != nil {
			return err
		} else if len(c) > 0 {
			return describeConflict("Kamar "+room.Code+" bentrok dengan jadwal", c)
		}
		op, an, err := s.validateDoctors(ctx, repo, req, p, 0)
		if err != nil {
			return err
		}
		team, err := s.buildTeam(ctx, repo, req.Team, op, an)
		if err != nil {
			return err
		}
		no, err := docnumber.Daily(ctx, tx, "OR_SCHEDULE", "OK", p.start, 4)
		if err != nil {
			return err
		}
		sc := &Schedule{ScheduleNo: no, RegistrationID: reg.ID, PatientID: reg.PatientID, OperatingRoomID: room.ID, Icd9cmID: req.Icd9cmID,
			ProcedureName: strings.TrimSpace(req.ProcedureName), SurgeryClass: req.SurgeryClass, Urgency: req.Urgency,
			PlannedStart: p.start, PlannedEnd: p.end, OperatorID: &req.OperatorID, AnesthesiologistID: req.AnesthesiologistID,
			PreDiagnosis: clinical.Clean(req.PreDiagnosis), Status: "TERJADWAL"}
		if userID > 0 {
			sc.CreatedBy = &userID
		}
		if err := repo.CreateSchedule(ctx, sc); err != nil {
			return err
		}
		id = sc.ID
		return repo.ReplaceTeam(ctx, sc.ID, team)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) Update(ctx context.Context, id int64, req ScheduleRequest) (*ScheduleDetail, error) {
	p, err := parsePlan(req)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sc.Status != "TERJADWAL" && sc.Status != "DITUNDA" {
			return response.Conflict("Jadwal hanya dapat diubah saat TERJADWAL/DITUNDA (status: " + sc.Status + ")")
		}
		if req.RegistrationID != sc.RegistrationID {
			return response.Unprocessable("Registrasi jadwal tidak dapat diganti; batalkan dan buat jadwal baru", map[string]string{"registration_id": "Tidak dapat diganti"})
		}
		room, err := repo.LockRoom(ctx, req.OperatingRoomID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Unprocessable("Kamar operasi tidak ditemukan", map[string]string{"operating_room_id": "Tidak ditemukan"})
			}
			return err
		}
		if !room.IsActive {
			return response.Unprocessable("Kamar operasi tidak aktif", map[string]string{"operating_room_id": "Tidak aktif"})
		}
		if req.Icd9cmID != nil {
			if ok, err := repo.Icd9Exists(ctx, *req.Icd9cmID); err != nil {
				return err
			} else if !ok {
				return response.Unprocessable("Kode ICD-9-CM tidak ditemukan", map[string]string{"icd9cm_id": "Tidak ditemukan"})
			}
		}
		if sc.Status == "TERJADWAL" {
			if c, err := repo.RoomConflicts(ctx, room.ID, p.start, p.end, sc.ID); err != nil {
				return err
			} else if len(c) > 0 {
				return describeConflict("Kamar "+room.Code+" bentrok dengan jadwal", c)
			}
		}
		op, an, err := s.validateDoctors(ctx, repo, req, p, sc.ID)
		if err != nil {
			return err
		}
		team, err := s.buildTeam(ctx, repo, req.Team, op, an)
		if err != nil {
			return err
		}
		sc.OperatingRoomID, sc.Icd9cmID, sc.ProcedureName = room.ID, req.Icd9cmID, strings.TrimSpace(req.ProcedureName)
		sc.SurgeryClass, sc.Urgency, sc.PlannedStart, sc.PlannedEnd = req.SurgeryClass, req.Urgency, p.start, p.end
		sc.OperatorID, sc.AnesthesiologistID, sc.PreDiagnosis = &req.OperatorID, req.AnesthesiologistID, clinical.Clean(req.PreDiagnosis)
		if err := repo.SaveSchedule(ctx, sc); err != nil {
			return err
		}
		return repo.ReplaceTeam(ctx, sc.ID, team)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) ChangeStatus(ctx context.Context, id int64, req StatusRequest, userID int64) (*ScheduleDetail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if !allowed(sc.Status, req.Status) {
			return response.Conflict(fmt.Sprintf("Perubahan status %s → %s tidak diizinkan", sc.Status, req.Status))
		}
		complete := map[string]bool{}
		lists, _, err := repo.Checklists(ctx, id)
		if err != nil {
			return err
		}
		for _, c := range lists {
			complete[c.Phase] = c.IsComplete
		}
		now := time.Now()
		switch req.Status {
		case "DITUNDA", "BATAL":
			reason := clinical.Clean(req.Reason)
			if reason == nil {
				return response.Unprocessable("Alasan wajib diisi", map[string]string{"reason": "Wajib diisi"})
			}
			sc.PostponeReason = reason
		case "TERJADWAL":
			// dari DITUNDA: jadwal (yang mungkin sudah diubah) harus tidak bentrok
			if c, err := repo.RoomConflicts(ctx, sc.OperatingRoomID, sc.PlannedStart, sc.PlannedEnd, sc.ID); err != nil {
				return err
			} else if len(c) > 0 {
				return describeConflict("Kamar bentrok dengan jadwal", c)
			}
			if sc.PlannedStart.Before(now.Add(-15 * time.Minute)) {
				return response.Conflict("Jam rencana sudah lewat; ubah jadwal terlebih dahulu")
			}
			sc.PostponeReason = nil
		case "BERLANGSUNG":
			if !complete["SIGN_IN"] || !complete["TIME_OUT"] {
				return response.Conflict("Operasi belum dapat dimulai: WHO Sign In dan Time Out wajib lengkap")
			}
			sc.ActualStart = &now
		case "RECOVERY", "SELESAI":
			if !complete["SIGN_OUT"] {
				return response.Conflict("WHO Sign Out wajib lengkap sebelum pasien keluar kamar operasi")
			}
			if sc.ActualEnd == nil {
				sc.ActualEnd = &now
			}
		}
		sc.Status = req.Status
		return repo.SaveSchedule(ctx, sc)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) ReplaceTeam(ctx context.Context, id int64, req TeamRequest) (*ScheduleDetail, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sc.Status == "SELESAI" || sc.Status == "BATAL" {
			return response.Conflict("Tim tidak dapat diubah pada jadwal " + sc.Status)
		}
		var op, an *doctorInfo
		if sc.OperatorID != nil {
			if op, err = repo.DoctorInfo(ctx, *sc.OperatorID); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if sc.AnesthesiologistID != nil {
			if an, err = repo.DoctorInfo(ctx, *sc.AnesthesiologistID); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		team, err := s.buildTeam(ctx, repo, req.Team, op, an)
		if err != nil {
			return err
		}
		return repo.ReplaceTeam(ctx, id, team)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// ------------------------------------------------------------ checklist

func (s *service) SaveChecklist(ctx context.Context, id int64, phase string, req ChecklistRequest, userID int64) (*ScheduleDetail, error) {
	phase = strings.ToUpper(phase)
	def, idx := phaseDef(phase)
	if def == nil {
		return nil, response.BadRequest("Fase checklist tidak dikenal (SIGN_IN, TIME_OUT, SIGN_OUT)")
	}
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		okStatus := map[string][]string{
			"SIGN_IN":  {"TERJADWAL", "PRA_OP"},
			"TIME_OUT": {"PRA_OP"},
			"SIGN_OUT": {"BERLANGSUNG"},
		}[phase]
		valid := false
		for _, x := range okStatus {
			if sc.Status == x {
				valid = true
			}
		}
		if !valid {
			return response.Conflict(fmt.Sprintf("%s hanya dapat diisi saat status %s (status: %s)", def.Title, strings.Join(okStatus, "/"), sc.Status))
		}
		if idx > 0 {
			prev, err := repo.GetChecklist(ctx, id, phaseOrder[idx-1], false)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if prev == nil || !prev.IsComplete {
				return response.Conflict(fmt.Sprintf("%s harus dilengkapi terlebih dahulu", strings.ReplaceAll(phaseOrder[idx-1], "_", " ")))
			}
		}
		c, err := repo.GetChecklist(ctx, id, phase, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if c == nil {
			c = &Checklist{OrScheduleID: id, Phase: phase}
		} else if c.IsComplete {
			return response.Conflict(def.Title + " sudah dikunci (lengkap)")
		}
		items := make([]ChecklistItem, 0, len(def.Items))
		missing := map[string]string{}
		for _, it := range def.Items {
			v := strings.ToUpper(strings.TrimSpace(req.Answers[it.Key]))
			switch v {
			case "", "YA", "TIDAK":
			case "NA":
				if !it.AllowNA {
					return response.Unprocessable("Butir ini tidak boleh N/A", map[string]string{"answers." + it.Key: "N/A tidak diperbolehkan"})
				}
			default:
				return response.Unprocessable("Jawaban checklist tidak valid", map[string]string{"answers." + it.Key: "YA/TIDAK/NA"})
			}
			ci := ChecklistItem{Key: it.Key, Label: it.Label, Value: v}
			if n := strings.TrimSpace(req.Notes[it.Key]); n != "" {
				ci.Note = &n
			}
			if v != "YA" && v != "NA" {
				missing["answers."+it.Key] = "Harus YA sebelum fase dikunci"
			}
			items = append(items, ci)
		}
		raw, err := json.Marshal(items)
		if err != nil {
			return err
		}
		c.Items = string(raw)
		if req.Complete {
			if len(missing) > 0 {
				return response.Unprocessable(def.Title+" belum lengkap: semua butir wajib YA (atau N/A bila diizinkan)", missing)
			}
			now := time.Now()
			c.IsComplete, c.CompletedBy, c.CompletedAt = true, &st.EmployeeID, &now
		}
		return repo.SaveChecklist(ctx, c)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// ------------------------------------------------------------ laporan operasi

func (s *service) SaveReport(ctx context.Context, id int64, req ReportRequest, userID int64) (*ScheduleDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(false); err != nil {
		return nil, err
	}
	if req.BloodLossMl != nil && req.BloodLossMl.IsNegative() {
		return nil, response.Unprocessable("Perdarahan tidak valid", map[string]string{"blood_loss_ml": "Tidak boleh negatif"})
	}
	if req.SpecimenSent && clinical.Clean(req.SpecimenDescription) == nil {
		return nil, response.Unprocessable("Keterangan spesimen wajib diisi bila spesimen dikirim", map[string]string{"specimen_description": "Wajib diisi"})
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sc.Status != "BERLANGSUNG" && sc.Status != "RECOVERY" && sc.Status != "SELESAI" {
			return response.Conflict("Laporan operasi hanya dapat dibuat setelah operasi dimulai")
		}
		rep, err := repo.GetReport(ctx, id, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if rep == nil {
			rep = &Report{OrScheduleID: id, Status: "DRAFT"}
		} else if rep.Status == "FINAL" {
			return response.Conflict("Laporan operasi sudah ditandatangani (FINAL) dan tidak dapat diubah")
		}
		rep.PostDiagnosis, rep.ProcedurePerformed = clinical.Clean(req.PostDiagnosis), strings.TrimSpace(req.ProcedurePerformed)
		rep.Findings, rep.Technique, rep.BloodLossMl = clinical.Clean(req.Findings), clinical.Clean(req.Technique), req.BloodLossMl
		rep.SpecimenSent, rep.SpecimenDescription = req.SpecimenSent, clinical.Clean(req.SpecimenDescription)
		rep.Complications, rep.PostOpOrders = clinical.Clean(req.Complications), clinical.Clean(req.PostOpOrders)
		rep.DurationMinutes = req.DurationMinutes
		if rep.DurationMinutes == nil && sc.ActualStart != nil {
			end := time.Now()
			if sc.ActualEnd != nil {
				end = *sc.ActualEnd
			}
			m := int(end.Sub(*sc.ActualStart).Minutes())
			if m < 1 {
				m = 1
			}
			rep.DurationMinutes = &m
		}
		if rep.ProcedurePerformed == "" {
			return response.Unprocessable("Prosedur yang dilakukan wajib diisi", map[string]string{"procedure_performed": "Wajib diisi"})
		}
		return repo.SaveReport(ctx, rep)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// SignReport: hanya operator jadwal (DPJP bedah) yang menandatangani; laporan menjadi FINAL dengan hash TTE.
func (s *service) SignReport(ctx context.Context, id int64, userID int64) (*ScheduleDetail, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	if err := st.RequireDoctor(true); err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sc.OperatorID == nil || *sc.OperatorID != *st.DoctorID {
			return response.NewError(403, "Laporan operasi hanya dapat ditandatangani oleh operator yang terjadwal")
		}
		rep, err := repo.GetReport(ctx, id, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Conflict("Laporan operasi belum dibuat")
			}
			return err
		}
		if rep.Status == "FINAL" {
			return response.Conflict("Laporan operasi sudah ditandatangani")
		}
		if clinical.Clean(rep.PostDiagnosis) == nil {
			return response.Unprocessable("Diagnosis pasca operasi wajib diisi sebelum tanda tangan", map[string]string{"post_diagnosis": "Wajib diisi"})
		}
		now := time.Now()
		hash, err := clinical.Sign(map[string]any{"schedule": sc.ScheduleNo, "post_dx": rep.PostDiagnosis, "procedure": rep.ProcedurePerformed,
			"findings": rep.Findings, "technique": rep.Technique, "blood_loss": rep.BloodLossMl, "complications": rep.Complications,
			"orders": rep.PostOpOrders}, st.EmployeeID, now)
		if err != nil {
			return err
		}
		rep.Status, rep.SignedBy, rep.SignedAt, rep.SignatureHash = "FINAL", st.DoctorID, &now, &hash
		return repo.SaveReport(ctx, rep)
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

// ------------------------------------------------------------ implan

func (s *service) Implants(ctx context.Context, search string) ([]ImplantRow, error) {
	search = strings.TrimSpace(search)
	if len(search) < 2 {
		return nil, response.BadRequest("Masukkan minimal 2 karakter (no. seri, lot, nama implan, pabrikan, atau pasien)")
	}
	rows, err := s.repo.Implants(ctx, 0, search)
	if rows == nil {
		rows = []ImplantRow{}
	}
	return rows, err
}

func (s *service) AddImplant(ctx context.Context, id int64, req ImplantRequest) (*ScheduleDetail, error) {
	exp, err := response.ParseOptionalDate("expiry_date", req.ExpiryDate)
	if err != nil {
		return nil, err
	}
	if exp != nil && exp.Before(response.Today()) {
		return nil, response.Unprocessable("Implan sudah kedaluwarsa dan tidak boleh dipasang", map[string]string{"expiry_date": "Kedaluwarsa"})
	}
	at, err := clinical.ParseTime("implanted_at", req.ImplantedAt)
	if err != nil {
		return nil, err
	}
	price := decimal.Zero
	if req.UnitPrice != nil {
		if req.UnitPrice.IsNegative() {
			return nil, response.Unprocessable("Harga tidak valid", map[string]string{"unit_price": "Tidak boleh negatif"})
		}
		price = req.UnitPrice.Round(2)
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		sc, err := repo.GetSchedule(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if sc.Status != "BERLANGSUNG" && sc.Status != "RECOVERY" && sc.Status != "SELESAI" {
			return response.Conflict("Implan hanya dicatat setelah operasi dimulai")
		}
		im := &Implant{OrScheduleID: id, PatientID: sc.PatientID, ImplantName: strings.TrimSpace(req.ImplantName),
			Manufacturer: clinical.Clean(req.Manufacturer), Brand: clinical.Clean(req.Brand), ModelNo: clinical.Clean(req.ModelNo),
			SerialNumber: strings.ToUpper(strings.TrimSpace(req.SerialNumber)), LotNumber: clinical.Clean(req.LotNumber),
			SizeSpec: clinical.Clean(req.SizeSpec), ExpiryDate: exp, BodySite: clinical.Clean(req.BodySite), UnitPrice: price,
			IsConsignment: req.IsConsignment, ImplantedAt: at}
		if im.SerialNumber == "" {
			return response.Unprocessable("Nomor seri wajib diisi", map[string]string{"serial_number": "Wajib diisi"})
		}
		if err := repo.CreateImplant(ctx, im); err != nil {
			if _, ok := dberr.UniqueViolation(err); ok {
				return response.Conflict("Nomor seri implan " + im.SerialNumber + " dari pabrikan yang sama sudah tercatat")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, id)
}

func (s *service) ExplantImplant(ctx context.Context, implantID int64) (*ImplantRow, error) {
	var scheduleID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		im, err := repo.GetImplant(ctx, implantID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if im.ExplantedAt != nil {
			return response.Conflict("Implan sudah tercatat dilepas")
		}
		now := time.Now()
		im.ExplantedAt = &now
		scheduleID = im.OrScheduleID
		return repo.SaveImplant(ctx, im)
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Implants(ctx, scheduleID, "")
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == implantID {
			return &rows[i], nil
		}
	}
	return nil, response.ErrNotFound
}

func (s *service) DeleteImplant(ctx context.Context, implantID int64) (int64, error) {
	var scheduleID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		im, err := repo.GetImplant(ctx, implantID, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		sc, err := repo.GetSchedule(ctx, im.OrScheduleID, true)
		if err != nil {
			return err
		}
		if sc.Status == "SELESAI" {
			return response.Conflict("Implan pada operasi yang sudah SELESAI tidak dapat dihapus; gunakan pencatatan lepas implan")
		}
		scheduleID = sc.ID
		return repo.DeleteImplant(ctx, implantID)
	})
	return scheduleID, err
}
