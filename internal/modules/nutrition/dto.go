package nutrition

import "time"

// WardRow bangsal rawat inap dengan jumlah pasien & order diet aktif.
type WardRow struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	WardClass   string `json:"ward_class"`
	Patients    int    `json:"patients"`
	WithDiet    int    `json:"with_diet"`
	WithoutDiet int    `json:"without_diet"`
}

// PatientRow pasien rawat inap + diet aktif.
type PatientRow struct {
	RegistrationID   int64      `json:"registration_id"`
	AdmissionID      int64      `json:"admission_id"`
	AdmissionNo      string     `json:"admission_no"`
	PatientID        int64      `json:"patient_id"`
	MedicalRecordNo  string     `json:"medical_record_no"`
	PatientName      string     `json:"patient_name"`
	Gender           string     `json:"gender"`
	BirthDate        time.Time  `json:"birth_date"`
	AllergySummary   *string    `json:"allergy_summary"`
	WardID           int64      `json:"ward_id"`
	WardName         string     `json:"ward_name"`
	BedCode          string     `json:"bed_code"`
	DPJPName         *string    `json:"dpjp_name"`
	DiagnosisOnAdmit *string    `json:"diagnosis_on_admit"`
	AdmittedAt       time.Time  `json:"admitted_at"`
	DietOrderID      *int64     `json:"diet_order_id"`
	DietTypeID       *int64     `json:"diet_type_id"`
	DietCode         *string    `json:"diet_code"`
	DietName         *string    `json:"diet_name"`
	Texture          *string    `json:"texture"`
	FoodAllergies    *string    `json:"food_allergies"`
	DietStartDate    *time.Time `json:"diet_start_date"`
	DietEndDate      *time.Time `json:"diet_end_date"`
	OrderedByName    *string    `json:"ordered_by_name"`
}

// DietOrderRequest order diet baru (menggantikan order aktif).
type DietOrderRequest struct {
	RegistrationID int64   `json:"registration_id" binding:"required,min=1"`
	DietTypeID     int64   `json:"diet_type_id" binding:"required,min=1"`
	Texture        string  `json:"texture" binding:"required,oneof=BIASA LUNAK SARING CAIR ENTERAL_NGT PUASA"`
	FoodAllergies  *string `json:"food_allergies" binding:"omitempty,max=255"`
	StartDate      *string `json:"start_date"`
	EndDate        *string `json:"end_date"`
}

// StopRequest menghentikan order diet.
type StopRequest struct {
	Status string `json:"status" binding:"required,oneof=SELESAI BATAL"`
}

// DietOrderRow riwayat order diet.
type DietOrderRow struct {
	ID            int64      `json:"id"`
	DietTypeID    int64      `json:"diet_type_id"`
	DietCode      string     `json:"diet_code"`
	DietName      string     `json:"diet_name"`
	Texture       string     `json:"texture"`
	FoodAllergies *string    `json:"food_allergies"`
	StartDate     time.Time  `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	Status        string     `json:"status"`
	OrderedByName *string    `json:"ordered_by_name"`
	CreatedAt     time.Time  `json:"created_at"`
}

// GenerateRequest pembuatan jadwal saji untuk satu tanggal.
type GenerateRequest struct {
	Date string `json:"date" binding:"required"`
}

// GenerateResult hasil pembuatan jadwal saji.
type GenerateResult struct {
	Date    string `json:"date"`
	Orders  int    `json:"orders"`
	Created int    `json:"created"`
	Skipped int    `json:"skipped_existing"`
	Fasting int    `json:"fasting"`
}

// MealQuery filter daftar saji.
type MealQuery struct {
	Date     time.Time
	MealTime string
	WardID   int64
	Status   string
}

// MealRow satu porsi saji.
type MealRow struct {
	ID              int64      `json:"id"`
	DietOrderID     int64      `json:"diet_order_id"`
	ServiceDate     time.Time  `json:"service_date"`
	MealTime        string     `json:"meal_time"`
	MenuText        *string    `json:"menu_text"`
	PortionEatenPct *int16     `json:"portion_eaten_pct"`
	Status          string     `json:"status"`
	DeliveredByName *string    `json:"delivered_by_name"`
	DeliveredAt     *time.Time `json:"delivered_at"`
	RegistrationID  int64      `json:"registration_id"`
	MedicalRecordNo string     `json:"medical_record_no"`
	PatientName     string     `json:"patient_name"`
	WardName        *string    `json:"ward_name"`
	BedCode         *string    `json:"bed_code"`
	DietCode        string     `json:"diet_code"`
	DietName        string     `json:"diet_name"`
	Texture         string     `json:"texture"`
	FoodAllergies   *string    `json:"food_allergies"`
}

// ProductionRow rekap porsi dapur per diet & tekstur.
type ProductionRow struct {
	MealTime string `json:"meal_time"`
	DietCode string `json:"diet_code"`
	DietName string `json:"diet_name"`
	Texture  string `json:"texture"`
	Portions int    `json:"portions"`
}

// MealList daftar saji + rekap produksi.
type MealList struct {
	Items      []MealRow       `json:"items"`
	Production []ProductionRow `json:"production"`
	ByStatus   map[string]int  `json:"by_status"`
}

// MealUpdate perubahan status/porsi satu saji.
type MealUpdate struct {
	Status          *string `json:"status" binding:"omitempty,oneof=DIJADWALKAN DISIAPKAN DIANTAR DITOLAK TIDAK_DIMAKAN"`
	PortionEatenPct *int16  `json:"portion_eaten_pct" binding:"omitempty,min=0,max=100"`
	MenuText        *string `json:"menu_text" binding:"omitempty,max=255"`
}

// BulkStatusRequest perubahan status banyak saji sekaligus.
type BulkStatusRequest struct {
	IDs    []int64 `json:"ids" binding:"required,min=1,max=500"`
	Status string  `json:"status" binding:"required,oneof=DISIAPKAN DIANTAR"`
}
