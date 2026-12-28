package nutrition

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/rs-simrs/go-simrs/pkg/clinical"
	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Service adalah logika bisnis instalasi gizi.
type Service interface {
	DietTypes(ctx context.Context) ([]DietType, error)
	Wards(ctx context.Context) ([]WardRow, error)
	Patients(ctx context.Context, wardID int64, search string) ([]PatientRow, error)
	History(ctx context.Context, registrationID int64) ([]DietOrderRow, error)
	Order(ctx context.Context, req DietOrderRequest, userID int64) (*PatientRow, error)
	Stop(ctx context.Context, id int64, status string) (*PatientRow, error)
	Generate(ctx context.Context, date time.Time) (*GenerateResult, error)
	Meals(ctx context.Context, q MealQuery) (*MealList, error)
	UpdateMeal(ctx context.Context, id int64, req MealUpdate, userID int64) (*MealRow, error)
	BulkStatus(ctx context.Context, req BulkStatusRequest, userID int64) (int, error)
}

type service struct {
	db   *gorm.DB
	repo Repository
}

// NewService membuat Service.
func NewService(db *gorm.DB, repo Repository) Service { return &service{db: db, repo: repo} }

// mealTimesFor: waktu saji per tekstur (enteral via NGT 6x pemberian, puasa tidak disajikan).
func mealTimesFor(texture string) []string {
	switch texture {
	case "PUASA":
		return nil
	case "ENTERAL_NGT":
		return []string{"PAGI", "SNACK_1", "SIANG", "SNACK_2", "SORE", "MALAM"}
	}
	return []string{"PAGI", "SNACK_1", "SIANG", "SNACK_2", "MALAM"}
}

var textureLabel = map[string]string{"BIASA": "Biasa", "LUNAK": "Lunak", "SARING": "Saring", "CAIR": "Cair", "ENTERAL_NGT": "Enteral (NGT)", "PUASA": "Puasa"}

func (s *service) DietTypes(ctx context.Context) ([]DietType, error) {
	rows, err := s.repo.DietTypes(ctx)
	if rows == nil {
		rows = []DietType{}
	}
	return rows, err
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

func (s *service) History(ctx context.Context, registrationID int64) ([]DietOrderRow, error) {
	rows, err := s.repo.History(ctx, registrationID)
	if rows == nil {
		rows = []DietOrderRow{}
	}
	return rows, err
}

func (s *service) patient(ctx context.Context, registrationID int64) (*PatientRow, error) {
	rows, err := s.repo.Patients(ctx, 0, "", registrationID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.NewError(404, "Pasien tidak sedang dirawat inap")
	}
	return &rows[0], nil
}

// Order membuat order diet baru; order aktif sebelumnya otomatis diselesaikan sehari sebelum tanggal mulai
// dan jadwal saji yang belum diproses dapur dihapus.
func (s *service) Order(ctx context.Context, req DietOrderRequest, userID int64) (*PatientRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	start := response.Today()
	if req.StartDate != nil && strings.TrimSpace(*req.StartDate) != "" {
		if start, err = response.ParseDate("start_date", *req.StartDate); err != nil {
			return nil, err
		}
	}
	if start.Before(response.Today()) {
		return nil, response.Unprocessable("Tanggal mulai tidak boleh di masa lalu", map[string]string{"start_date": "Tidak valid"})
	}
	end, err := response.ParseOptionalDate("end_date", req.EndDate)
	if err != nil {
		return nil, err
	}
	if end != nil && end.Before(start) {
		return nil, response.Unprocessable("Tanggal selesai harus ≥ tanggal mulai", map[string]string{"end_date": "Tidak valid"})
	}
	dt, err := s.repo.GetDietType(ctx, req.DietTypeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.Unprocessable("Jenis diet tidak ditemukan", map[string]string{"diet_type_id": "Tidak ditemukan"})
		}
		return nil, err
	}
	if (dt.Code == "PUASA") != (req.Texture == "PUASA") {
		return nil, response.Unprocessable("Diet puasa harus bertekstur PUASA (dan sebaliknya)", map[string]string{"texture": "Tidak sesuai jenis diet"})
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		reg, err := clinical.GetRegistration(ctx, tx, req.RegistrationID, true)
		if err != nil {
			return err
		}
		adm, err := repo.ActiveAdmission(ctx, reg.ID)
		if err != nil {
			return err
		}
		if adm == nil {
			return response.Conflict("Order diet hanya untuk pasien rawat inap aktif")
		}
		active, err := repo.ActiveOrders(ctx, reg.ID)
		if err != nil {
			return err
		}
		for i := range active {
			o := &active[i]
			prevEnd := start.AddDate(0, 0, -1)
			if prevEnd.Before(o.StartDate) {
				// order lama belum berjalan (mulai sama/sesudah order baru): batalkan
				o.Status, o.EndDate = "BATAL", &o.StartDate
			} else {
				o.Status, o.EndDate = "SELESAI", &prevEnd
			}
			if err := repo.SaveOrder(ctx, o); err != nil {
				return err
			}
			if err := repo.CancelFutureMeals(ctx, o.ID, start); err != nil {
				return err
			}
		}
		allergies := clinical.Clean(req.FoodAllergies)
		o := &DietOrder{RegistrationID: reg.ID, AdmissionID: adm, PatientID: reg.PatientID, DietTypeID: dt.ID, Texture: req.Texture,
			FoodAllergies: allergies, StartDate: start, EndDate: end, OrderedBy: &st.EmployeeID, Status: "AKTIF"}
		return repo.SaveOrder(ctx, o)
	})
	if err != nil {
		return nil, err
	}
	return s.patient(ctx, req.RegistrationID)
}

func (s *service) Stop(ctx context.Context, id int64, status string) (*PatientRow, error) {
	var regID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		o, err := repo.GetOrder(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if o.Status != "AKTIF" {
			return response.Conflict("Order diet berstatus " + o.Status)
		}
		regID = o.RegistrationID
		today := response.Today()
		o.Status, o.EndDate = status, &today
		if err := repo.SaveOrder(ctx, o); err != nil {
			return err
		}
		return repo.CancelFutureMeals(ctx, o.ID, today.AddDate(0, 0, 1))
	})
	if err != nil {
		return nil, err
	}
	p, err := s.patient(ctx, regID)
	if err != nil {
		var appErr *response.AppError
		if errors.As(err, &appErr) && appErr.Status == 404 {
			return &PatientRow{RegistrationID: regID}, nil
		}
		return nil, err
	}
	return p, nil
}

// Generate membuat jadwal saji tanggal tertentu untuk semua order aktif pasien yang masih dirawat (idempoten).
func (s *service) Generate(ctx context.Context, date time.Time) (*GenerateResult, error) {
	if date.Before(response.Today()) {
		return nil, response.Unprocessable("Tidak dapat membuat jadwal untuk tanggal lampau", map[string]string{"date": "Tidak valid"})
	}
	if date.After(response.Today().AddDate(0, 0, 7)) {
		return nil, response.Unprocessable("Jadwal saji maksimal 7 hari ke depan", map[string]string{"date": "Terlalu jauh"})
	}
	out := &GenerateResult{Date: date.Format("2006-01-02")}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		orders, err := repo.OrdersForDate(ctx, date)
		if err != nil {
			return err
		}
		out.Orders = len(orders)
		for _, o := range orders {
			times := mealTimesFor(o.Texture)
			if len(times) == 0 {
				out.Fasting++
				continue
			}
			for _, t := range times {
				menu := o.DietName + " - " + textureLabel[o.Texture]
				if strings.HasPrefix(t, "SNACK") {
					menu = "Selingan " + o.DietName
				}
				ok, err := repo.InsertMeal(ctx, &Meal{DietOrderID: o.ID, ServiceDate: date, MealTime: t, MenuText: &menu, Status: "DIJADWALKAN"})
				if err != nil {
					return err
				}
				if ok {
					out.Created++
				} else {
					out.Skipped++
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *service) Meals(ctx context.Context, q MealQuery) (*MealList, error) {
	rows, err := s.repo.Meals(ctx, q)
	if err != nil {
		return nil, err
	}
	out := &MealList{Items: rows, Production: []ProductionRow{}, ByStatus: map[string]int{}}
	if out.Items == nil {
		out.Items = []MealRow{}
	}
	idx := map[string]int{}
	for _, m := range out.Items {
		out.ByStatus[m.Status]++
		if m.Status == "DITOLAK" {
			continue
		}
		k := m.MealTime + "|" + m.DietCode + "|" + m.Texture
		if i, ok := idx[k]; ok {
			out.Production[i].Portions++
			continue
		}
		idx[k] = len(out.Production)
		out.Production = append(out.Production, ProductionRow{MealTime: m.MealTime, DietCode: m.DietCode, DietName: m.DietName, Texture: m.Texture, Portions: 1})
	}
	return out, nil
}

var mealFlow = map[string][]string{
	"DIJADWALKAN": {"DISIAPKAN", "DITOLAK"},
	"DISIAPKAN":   {"DIANTAR", "DITOLAK"},
	"DIANTAR":     {"TIDAK_DIMAKAN", "DITOLAK"},
}

func canMove(from, to string) bool {
	for _, x := range mealFlow[from] {
		if x == to {
			return true
		}
	}
	return false
}

func (s *service) mealRow(ctx context.Context, m *Meal) (*MealRow, error) {
	rows, err := s.repo.Meals(ctx, MealQuery{Date: m.ServiceDate, MealTime: m.MealTime})
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == m.ID {
			return &rows[i], nil
		}
	}
	return nil, response.ErrNotFound
}

func (s *service) UpdateMeal(ctx context.Context, id int64, req MealUpdate, userID int64) (*MealRow, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	var saved *Meal
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		m, err := repo.GetMeal(ctx, id, true)
		if err != nil {
			return clinical.NotFoundOr(err)
		}
		if req.Status != nil && *req.Status != m.Status {
			if !canMove(m.Status, *req.Status) {
				return response.Conflict("Perubahan status " + m.Status + " → " + *req.Status + " tidak diizinkan")
			}
			m.Status = *req.Status
			if m.Status == "DIANTAR" {
				now := time.Now()
				m.DeliveredAt, m.DeliveredBy = &now, &st.EmployeeID
			}
			if m.Status == "TIDAK_DIMAKAN" {
				zero := int16(0)
				m.PortionEatenPct = &zero
			}
		}
		if req.PortionEatenPct != nil {
			if m.Status != "DIANTAR" && m.Status != "TIDAK_DIMAKAN" {
				return response.Conflict("Sisa makanan dicatat setelah makanan diantar")
			}
			m.PortionEatenPct = req.PortionEatenPct
			if *req.PortionEatenPct == 0 {
				m.Status = "TIDAK_DIMAKAN"
			} else if m.Status == "TIDAK_DIMAKAN" {
				m.Status = "DIANTAR"
			}
		}
		if req.MenuText != nil {
			if m.Status != "DIJADWALKAN" && m.Status != "DISIAPKAN" {
				return response.Conflict("Menu tidak dapat diubah setelah diantar")
			}
			m.MenuText = clinical.Clean(req.MenuText)
		}
		if err := repo.SaveMeal(ctx, m); err != nil {
			return err
		}
		saved = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.mealRow(ctx, saved)
}

func (s *service) BulkStatus(ctx context.Context, req BulkStatusRequest, userID int64) (int, error) {
	st, err := clinical.CurrentStaff(ctx, s.db, userID)
	if err != nil {
		return 0, err
	}
	n := 0
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		for _, id := range req.IDs {
			m, err := repo.GetMeal(ctx, id, true)
			if err != nil {
				return clinical.NotFoundOr(err)
			}
			if m.Status == req.Status {
				continue
			}
			if !canMove(m.Status, req.Status) {
				continue // lewati porsi yang sudah melewati tahap ini / ditolak
			}
			m.Status = req.Status
			if req.Status == "DIANTAR" {
				now := time.Now()
				m.DeliveredAt, m.DeliveredBy = &now, &st.EmployeeID
			}
			if err := repo.SaveMeal(ctx, m); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
