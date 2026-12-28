package critical_care

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis perawatan intensif.
type Service interface {
	Wards(ctx context.Context) ([]WardRow, error)
	Patients(ctx context.Context, wardID int64, search string) ([]PatientRow, error)
	Patient(ctx context.Context, registrationID int64) (*PatientRow, error)
	Flowsheets(ctx context.Context, registrationID int64, from, to *time.Time) ([]FlowsheetRow, error)
	SaveFlowsheet(ctx context.Context, registrationID int64, req FlowsheetRequest, userID int64) (*FlowsheetRow, error)
	DeleteFlowsheet(ctx context.Context, id int64) error
	Fluids(ctx context.Context, registrationID int64, date *time.Time) (*FluidSummary, error)
	AddFluid(ctx context.Context, registrationID int64, req FluidRequest, userID int64) (*FluidSummary, error)
	DeleteFluid(ctx context.Context, id int64) (int64, error)
	Ventilators(ctx context.Context, registrationID int64) ([]VentilatorRow, error)
	AddVentilator(ctx context.Context, registrationID int64, req VentilatorRequest, userID int64) (*VentilatorRow, error)
	Scores(ctx context.Context, registrationID int64, scoreType string) ([]ScoreRow, error)
	AddScore(ctx context.Context, registrationID int64, req ScoreRequest, userID int64) (*ScoreRow, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

func rawJSON(s *string) json.RawMessage {
	if s == nil || *s == "" {
		return nil
	}
	return json.RawMessage(*s)
}

// jsonArray memvalidasi input JSON (array/objek) dan mengembalikan teksnya; nil bila kosong.
func jsonArray(field string, raw json.RawMessage) (*string, error) {
	v := strings.TrimSpace(string(raw))
	if v == "" || v == "null" {
		return nil, nil
	}
	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, response.Unprocessable("Format JSON tidak valid", map[string]string{field: "Harus berupa JSON"})
	}
	switch probe.(type) {
	case []any, map[string]any:
	default:
		return nil, response.Unprocessable("Format JSON tidak valid", map[string]string{field: "Harus berupa array/objek"})
	}
	return &v, nil
}

func (s *service) openRegistration(ctx context.Context, tx *gorm.DB, id int64, lock bool) (*clinical.Registration, error) {
	reg, err := clinical.GetRegistration(ctx, tx, id, lock)
	if err != nil {
		return nil, err
	}
	if err := reg.EnsureOpen(); err != nil {
		return nil, err
	}
	return reg, nil
}

func (s *service) Wards(ctx context.Context) ([]WardRow, error) {
	rows, err := s.repo.Wards(ctx)
	if rows == nil {
		rows = []WardRow{}
	}
	return rows, err
}

func (s *service) Patients(ctx context.Context, wardID int64, search string) ([]PatientRow, error) {
	rows, err := s.repo.Patients(ctx, wardID, strings.TrimSpace(search), 0)
	if rows == nil {
		rows = []PatientRow{}
	}
	return rows, err
}

func (s *service) Patient(ctx context.Context, registrationID int64) (*PatientRow, error) {
	rows, err := s.repo.Patients(ctx, 0, "", registrationID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.NewError(404, "Pasien tidak sedang dirawat (tidak ada admisi aktif dengan bed)")
	}
	return &rows[0], nil
}

// ---------------------------------------------------------------- flowsheet

func (s *service) Flowsheets(ctx context.Context, registrationID int64, from, to *time.Time) ([]FlowsheetRow, error) {
	end := time.Now().Add(time.Hour)
	if to != nil {
		end = *to
	}
	start := end.Add(-24 * time.Hour)
	if from != nil {
		start = *from
	}
	if end.Sub(start) > 7*24*time.Hour {
		return nil, response.BadRequest("Rentang flowsheet maksimal 7 hari")
	}
	rows, err := s.repo.Flowsheets(ctx, registrationID, start, end)
	if rows == nil {
		rows = []FlowsheetRow{}
	}
	return rows, err
}

func computeMAP(sbp, dbp *int16) *int16 {
	if sbp == nil || dbp == nil {
		return nil
	}
	v := int16(math.Round((float64(*sbp) + 2*float64(*dbp)) / 3))
	return &v
}

// SaveFlowsheet menyimpan pengamatan pada jam berjalan; field yang dikirim menimpa, yang kosong dipertahankan,
// sehingga beberapa perawat dapat melengkapi baris jam yang sama.
func (s *service) SaveFlowsheet(ctx context.Context, registrationID int64, req FlowsheetRequest, userID int64) (*FlowsheetRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("recorded_at", req.RecordedAt)
	if err != nil {
		return nil, err
	}
	at = at.Truncate(time.Hour)
	if at.After(time.Now()) {
		return nil, response.Unprocessable("Waktu pencatatan tidak boleh di masa depan", map[string]string{"recorded_at": "Melebihi jam sekarang"})
	}
	if req.Systolic != nil && req.Diastolic != nil && *req.Diastolic >= *req.Systolic {
		return nil, response.Unprocessable("Diastolik harus lebih kecil dari sistolik", map[string]string{"diastolic": "Harus < sistolik"})
	}
	inotropes, err := jsonArray("inotropes", req.Inotropes)
	if err != nil {
		return nil, err
	}
	infusions, err := jsonArray("infusions", req.Infusions)
	if err != nil {
		return nil, err
	}
	var savedAt time.Time
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		f, err := repo.FlowsheetAt(ctx, reg.ID, at)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if f == nil {
			f = &Flowsheet{RegistrationID: reg.ID, PatientID: reg.PatientID, RecordedAt: at}
		} else if f.DeletedAt.Valid {
			// baris jam ini pernah dihapus: mulai ulang dari kosong
			f = &Flowsheet{ID: f.ID, RegistrationID: reg.ID, PatientID: reg.PatientID, RecordedAt: at, CreatedAt: f.CreatedAt}
		}
		if f.AdmissionID == nil {
			if f.AdmissionID, err = repo.ActiveAdmissionID(ctx, reg.ID); err != nil {
				return err
			}
		}
		merge16 := func(dst **int16, v *int16) {
			if v != nil {
				*dst = v
			}
		}
		merge16(&f.HeartRate, req.HeartRate)
		merge16(&f.Systolic, req.Systolic)
		merge16(&f.Diastolic, req.Diastolic)
		merge16(&f.RespiratoryRate, req.RespiratoryRate)
		merge16(&f.SpO2, req.SpO2)
		merge16(&f.GCSTotal, req.GCSTotal)
		merge16(&f.RassScore, req.RassScore)
		merge16(&f.PainScore, req.PainScore)
		if req.TemperatureC != nil {
			f.TemperatureC = req.TemperatureC
		}
		if req.CvpCmh2o != nil {
			f.CvpCmh2o = req.CvpCmh2o
		}
		if inotropes != nil {
			f.Inotropes = inotropes
		}
		if infusions != nil {
			f.Infusions = infusions
		}
		if n := clinical.Clean(req.NursingNotes); n != nil {
			f.NursingNotes = n
		}
		if f.Systolic != nil && f.Diastolic != nil && *f.Diastolic >= *f.Systolic {
			return response.Unprocessable("Diastolik harus lebih kecil dari sistolik", map[string]string{"diastolic": "Harus < sistolik"})
		}
		f.MapMmhg = computeMAP(f.Systolic, f.Diastolic)
		f.RecordedBy = &st.EmployeeID
		f.DeletedAt = gorm.DeletedAt{}
		savedAt = f.RecordedAt
		return repo.SaveFlowsheet(ctx, f)
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Flowsheets(ctx, registrationID, savedAt, savedAt)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.ErrNotFound
	}
	return &rows[0], nil
}

func (s *service) DeleteFlowsheet(ctx context.Context, id int64) error {
	if _, err := s.repo.GetFlowsheet(ctx, id); err != nil {
		return clinical.NotFoundOr(err)
	}
	return s.repo.DeleteFlowsheet(ctx, id)
}

// ---------------------------------------------------------------- balans cairan

func (s *service) Fluids(ctx context.Context, registrationID int64, date *time.Time) (*FluidSummary, error) {
	reg, err := clinical.GetRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	// Hari balans mengikuti zona Asia/Jakarta (sama dengan view v_fluid_balance_daily).
	loc, lerr := time.LoadLocation("Asia/Jakarta")
	if lerr != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	d := time.Now().In(loc)
	if date != nil {
		d = *date
	}
	from := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
	out := &FluidSummary{Entries: []FluidRow{}, Daily: []FluidDay{}, Cumulative: decimal.Zero}
	if out.Entries, err = s.repo.Fluids(ctx, reg.ID, from, from.AddDate(0, 0, 1)); err != nil {
		return nil, err
	}
	if out.Entries == nil {
		out.Entries = []FluidRow{}
	}
	if out.Daily, err = s.repo.FluidDaily(ctx, reg.ID); err != nil {
		return nil, err
	}
	if out.Daily == nil {
		out.Daily = []FluidDay{}
	}
	for _, day := range out.Daily {
		out.Cumulative = out.Cumulative.Add(day.BalanceMl)
	}
	weight, err := s.repo.LatestWeight(ctx, reg.PatientID)
	if err != nil {
		return nil, err
	}
	if weight != nil && weight.IsPositive() {
		urine, err := s.repo.UrineSince(ctx, reg.ID, time.Now().Add(-6*time.Hour))
		if err != nil {
			return nil, err
		}
		rate := urine.Div(*weight).Div(decimal.NewFromInt(6)).Round(2)
		out.UrineRate6h = &rate
	}
	return out, nil
}

func (s *service) AddFluid(ctx context.Context, registrationID int64, req FluidRequest, userID int64) (*FluidSummary, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("recorded_at", req.RecordedAt)
	if err != nil {
		return nil, err
	}
	if at.After(time.Now().Add(5 * time.Minute)) {
		return nil, response.Unprocessable("Waktu pencatatan tidak boleh di masa depan", map[string]string{"recorded_at": "Melebihi waktu sekarang"})
	}
	if !req.VolumeMl.IsPositive() || req.VolumeMl.GreaterThan(decimal.NewFromInt(10000)) {
		return nil, response.Unprocessable("Volume tidak valid", map[string]string{"volume_ml": "Harus 0 < volume ≤ 10000 mL"})
	}
	intakeTypes := map[string]bool{"INFUS": true, "OBAT_IV": true, "ORAL": true, "NGT": true, "TRANSFUSI": true}
	if (req.Direction == "INTAKE") != intakeTypes[req.FluidType] {
		return nil, response.Unprocessable("Jenis cairan tidak sesuai arah", map[string]string{"fluid_type": fmt.Sprintf("%s bukan jenis %s", req.FluidType, req.Direction)})
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	f := &Fluid{RegistrationID: reg.ID, PatientID: reg.PatientID, RecordedAt: at, Direction: req.Direction, FluidType: req.FluidType,
		Description: clinical.Clean(req.Description), VolumeMl: req.VolumeMl.Round(1), RecordedBy: &st.EmployeeID}
	if err := s.repo.CreateFluid(ctx, f); err != nil {
		return nil, err
	}
	return s.Fluids(ctx, reg.ID, &at)
}

func (s *service) DeleteFluid(ctx context.Context, id int64) (int64, error) {
	f, err := s.repo.GetFluid(ctx, id)
	if err != nil {
		return 0, clinical.NotFoundOr(err)
	}
	return f.RegistrationID, s.repo.DeleteFluid(ctx, id)
}

// ---------------------------------------------------------------- ventilator

func decorateVent(v *VentilatorRow) {
	v.Alerts = []string{}
	if v.AbgPo2 != nil && v.Fio2Pct != nil && *v.Fio2Pct > 0 {
		pf := v.AbgPo2.Div(decimal.NewFromInt(int64(*v.Fio2Pct)).Div(decimal.NewFromInt(100))).Round(0)
		v.PFRatio = &pf
		switch {
		case pf.LessThanOrEqual(decimal.NewFromInt(100)):
			v.Alerts = append(v.Alerts, "ARDS berat (P/F ≤ 100)")
		case pf.LessThanOrEqual(decimal.NewFromInt(200)):
			v.Alerts = append(v.Alerts, "ARDS sedang (P/F ≤ 200)")
		case pf.LessThanOrEqual(decimal.NewFromInt(300)):
			v.Alerts = append(v.Alerts, "ARDS ringan (P/F ≤ 300)")
		}
	}
	if v.PlateauPressure != nil && v.PlateauPressure.GreaterThan(decimal.NewFromInt(30)) {
		v.Alerts = append(v.Alerts, "Tekanan plateau > 30 cmH2O (risiko barotrauma)")
	}
	if v.CuffPressure != nil && (v.CuffPressure.LessThan(decimal.NewFromInt(20)) || v.CuffPressure.GreaterThan(decimal.NewFromInt(30))) {
		v.Alerts = append(v.Alerts, "Tekanan cuff di luar 20–30 cmH2O")
	}
	if v.AbgPh != nil {
		switch {
		case v.AbgPh.LessThan(decimal.RequireFromString("7.35")):
			v.Alerts = append(v.Alerts, "Asidemia (pH < 7,35)")
		case v.AbgPh.GreaterThan(decimal.RequireFromString("7.45")):
			v.Alerts = append(v.Alerts, "Alkalemia (pH > 7,45)")
		}
	}
}

func (s *service) Ventilators(ctx context.Context, registrationID int64) ([]VentilatorRow, error) {
	rows, err := s.repo.Ventilators(ctx, registrationID, 200)
	if rows == nil {
		rows = []VentilatorRow{}
	}
	for i := range rows {
		decorateVent(&rows[i])
	}
	return rows, err
}

func (s *service) AddVentilator(ctx context.Context, registrationID int64, req VentilatorRequest, userID int64) (*VentilatorRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("recorded_at", req.RecordedAt)
	if err != nil {
		return nil, err
	}
	if req.AbgPh != nil && (req.AbgPh.LessThan(decimal.RequireFromString("6.5")) || req.AbgPh.GreaterThan(decimal.RequireFromString("8"))) {
		return nil, response.Unprocessable("pH AGD tidak valid", map[string]string{"abg_ph": "Rentang 6,5–8,0"})
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := s.openRegistration(ctx, tx, registrationID, true)
		if err != nil {
			return err
		}
		v := &Ventilator{RegistrationID: reg.ID, PatientID: reg.PatientID, RecordedAt: at, Mode: strings.ToUpper(strings.TrimSpace(req.Mode)),
			Fio2Pct: req.Fio2Pct, PeepCmh2o: req.PeepCmh2o, TidalVolumeMl: req.TidalVolumeMl, RrSet: req.RrSet, RrTotal: req.RrTotal,
			PressureSupport: req.PressureSupport, PeakPressure: req.PeakPressure, PlateauPressure: req.PlateauPressure, MinuteVolume: req.MinuteVolume,
			EttSize: clinical.Clean(req.EttSize), EttDepthCm: req.EttDepthCm, CuffPressure: req.CuffPressure,
			AbgPh: req.AbgPh, AbgPco2: req.AbgPco2, AbgPo2: req.AbgPo2, AbgHco3: req.AbgHco3, AbgBe: req.AbgBe, RecordedBy: &st.EmployeeID}
		first, err := repo.FirstVentilatorAt(ctx, reg.ID)
		if err != nil {
			return err
		}
		day := 1
		if first != nil && at.After(*first) {
			day = int(at.Sub(*first).Hours()/24) + 1
		}
		v.VentDay = &day
		if err := repo.CreateVentilator(ctx, v); err != nil {
			return err
		}
		id = v.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.Ventilators(ctx, registrationID, 50)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == id {
			decorateVent(&rows[i])
			return &rows[i], nil
		}
	}
	return nil, response.ErrNotFound
}

// ---------------------------------------------------------------- skor klinis

// componentRange adalah batas nilai komponen yang wajib untuk skor tertentu.
var componentRange = map[string]map[string][2]int{
	"GCS":     {"eye": {1, 4}, "verbal": {1, 5}, "motor": {1, 6}},
	"APGAR":   {"appearance": {0, 2}, "pulse": {0, 2}, "grimace": {0, 2}, "activity": {0, 2}, "respiration": {0, 2}},
	"RASS":    {"rass": {-5, 4}},
	"CAM_ICU": {"feature1": {0, 1}, "feature2": {0, 1}, "feature3": {0, 1}, "feature4": {0, 1}},
	"CURB65":  {"confusion": {0, 1}, "urea": {0, 1}, "respiratory_rate": {0, 1}, "blood_pressure": {0, 1}, "age65": {0, 1}},
	"NRS":     {"pain": {0, 10}},
	"SOFA":    {"respiration": {0, 4}, "coagulation": {0, 4}, "liver": {0, 4}, "cardiovascular": {0, 4}, "cns": {0, 4}, "renal": {0, 4}},
	"ALDRETE": {"activity": {0, 2}, "respiration": {0, 2}, "circulation": {0, 2}, "consciousness": {0, 2}, "oxygen_saturation": {0, 2}},
}

func validateComponents(scoreType string, comps map[string]int) error {
	if len(comps) == 0 {
		return response.Unprocessable("Komponen skor wajib diisi", map[string]string{"components": "Wajib diisi"})
	}
	fields := map[string]string{}
	if spec, ok := componentRange[scoreType]; ok {
		for k, r := range spec {
			v, has := comps[k]
			if !has {
				fields["components."+k] = "Wajib diisi"
			} else if v < r[0] || v > r[1] {
				fields["components."+k] = fmt.Sprintf("Rentang %d–%d", r[0], r[1])
			}
		}
		for k := range comps {
			if _, known := spec[k]; !known {
				fields["components."+k] = "Komponen tidak dikenal untuk " + scoreType
			}
		}
	} else {
		for k, v := range comps {
			if v < 0 || v > 100 {
				fields["components."+k] = "Rentang 0–100"
			}
		}
	}
	if len(fields) > 0 {
		return response.Unprocessable("Komponen skor tidak valid", fields)
	}
	return nil
}

// interpret mengembalikan interpretasi klinis standar untuk total skor.
func interpret(scoreType string, total int, comps map[string]int) string {
	band := func(cuts []int, labels []string) string {
		for i, c := range cuts {
			if total <= c {
				return labels[i]
			}
		}
		return labels[len(labels)-1]
	}
	switch scoreType {
	case "GCS":
		return band([]int{8, 12}, []string{"Cedera otak berat (GCS ≤ 8)", "Cedera otak sedang (GCS 9–12)", "Cedera otak ringan (GCS 13–15)"})
	case "NEWS2":
		maxSingle := 0
		for _, v := range comps {
			if v > maxSingle {
				maxSingle = v
			}
		}
		switch {
		case total >= 7:
			return "Risiko tinggi – respons darurat/tim medis reaksi cepat"
		case total >= 5:
			return "Risiko sedang – respons segera oleh dokter"
		case maxSingle >= 3:
			return "Risiko rendah-sedang – satu parameter merah, nilai segera"
		case total >= 1:
			return "Risiko rendah – monitoring tiap 4–6 jam"
		}
		return "Risiko rendah – monitoring tiap 12 jam"
	case "MEWS":
		return band([]int{2, 4}, []string{"Risiko rendah", "Risiko sedang – tingkatkan monitoring", "Risiko tinggi – panggil tim medis reaksi cepat"})
	case "PEWS":
		return band([]int{2, 4}, []string{"Risiko rendah", "Risiko sedang – evaluasi dokter", "Risiko tinggi – panggil tim reaksi cepat anak"})
	case "SOFA":
		return band([]int{1, 6, 9, 12, 14}, []string{"Tidak ada disfungsi organ bermakna", "Disfungsi organ (mortalitas < 10%)",
			"Mortalitas ±15–20%", "Mortalitas ±40–50%", "Mortalitas ±50–60%", "Mortalitas > 80%"})
	case "APACHE_II":
		return band([]int{4, 9, 14, 19, 24, 29, 34}, []string{"Prediksi mortalitas ±4%", "Prediksi mortalitas ±8%", "Prediksi mortalitas ±15%",
			"Prediksi mortalitas ±25%", "Prediksi mortalitas ±40%", "Prediksi mortalitas ±55%", "Prediksi mortalitas ±75%", "Prediksi mortalitas ±85%"})
	case "BRADEN":
		return band([]int{9, 12, 14, 18}, []string{"Risiko dekubitus sangat tinggi", "Risiko dekubitus tinggi", "Risiko dekubitus sedang",
			"Risiko dekubitus ringan", "Tidak berisiko dekubitus"})
	case "MORSE_FALL":
		return band([]int{24, 44}, []string{"Risiko jatuh rendah", "Risiko jatuh sedang", "Risiko jatuh tinggi – pasang gelang kuning"})
	case "HUMPTY_DUMPTY":
		return band([]int{11}, []string{"Risiko jatuh rendah", "Risiko jatuh tinggi – pasang gelang kuning"})
	case "BARTHEL":
		return band([]int{20, 60, 90, 99}, []string{"Ketergantungan total", "Ketergantungan berat", "Ketergantungan sedang", "Ketergantungan ringan", "Mandiri"})
	case "NRS":
		return band([]int{0, 3, 6}, []string{"Tidak nyeri", "Nyeri ringan", "Nyeri sedang", "Nyeri berat"})
	case "APGAR":
		return band([]int{3, 6}, []string{"Asfiksia berat", "Asfiksia sedang", "Normal"})
	case "CURB65":
		return band([]int{1, 2}, []string{"Risiko rendah – rawat jalan", "Risiko sedang – pertimbangkan rawat inap", "Pneumonia berat – pertimbangkan ICU"})
	case "ALDRETE":
		return band([]int{8}, []string{"Belum layak pindah ruang – lanjutkan observasi", "Layak pindah dari ruang pulih"})
	case "RASS":
		switch {
		case total >= 2:
			return "Agitasi"
		case total == 1:
			return "Gelisah"
		case total == 0:
			return "Sadar dan tenang"
		case total >= -2:
			return "Sedasi ringan"
		case total == -3:
			return "Sedasi sedang"
		}
		return "Sedasi dalam / tidak dapat dibangunkan"
	case "CAM_ICU":
		if comps["feature1"] == 1 && comps["feature2"] == 1 && (comps["feature3"] == 1 || comps["feature4"] == 1) {
			return "CAM-ICU positif – delirium"
		}
		return "CAM-ICU negatif"
	case "NUTRISCORE":
		return band([]int{1}, []string{"Tidak berisiko malnutrisi", "Berisiko malnutrisi – rujuk ahli gizi"})
	}
	return ""
}

func (s *service) Scores(ctx context.Context, registrationID int64, scoreType string) ([]ScoreRow, error) {
	rows, err := s.repo.Scores(ctx, registrationID, strings.ToUpper(strings.TrimSpace(scoreType)))
	if rows == nil {
		rows = []ScoreRow{}
	}
	return rows, err
}

func (s *service) AddScore(ctx context.Context, registrationID int64, req ScoreRequest, userID int64) (*ScoreRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	at, err := clinical.ParseTime("scored_at", req.ScoredAt)
	if err != nil {
		return nil, err
	}
	if err := validateComponents(req.ScoreType, req.Components); err != nil {
		return nil, err
	}
	total := 0
	for _, v := range req.Components {
		total += v
	}
	if req.ScoreType == "CAM_ICU" {
		// CAM-ICU bersifat positif/negatif: total 1 = delirium.
		total = 0
		if strings.HasSuffix(interpret("CAM_ICU", 0, req.Components), "delirium") {
			total = 1
		}
	}
	reg, err := s.openRegistration(ctx, s.db, registrationID, false)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(req.Components)
	comps := string(raw)
	sc := &Score{RegistrationID: reg.ID, PatientID: reg.PatientID, ScoreType: req.ScoreType, TotalScore: decimal.NewFromInt(int64(total)),
		Components: &comps, ScoredAt: at, ScoredBy: &st.EmployeeID}
	if in := interpret(req.ScoreType, total, req.Components); in != "" {
		sc.Interpretation = &in
	}
	if err := s.repo.CreateScore(ctx, sc); err != nil {
		return nil, err
	}
	row, err := s.repo.ScoreRow(ctx, sc.ID)
	return row, clinical.NotFoundOr(err)
}
