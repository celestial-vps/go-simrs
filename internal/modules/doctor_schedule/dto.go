package doctor_schedule

import "time"

// Kategori kuota.
const (
	CategoryJKN       = "JKN"
	CategoryInsurance = "ASURANSI"
	CategoryGeneral   = "UMUM"
)

// PayerCategory memetakan payer_type ke kategori kuota jadwal.
func PayerCategory(payerType string) string {
	switch payerType {
	case "BPJS":
		return CategoryJKN
	case "ASURANSI", "KORPORAT", "TPA":
		return CategoryInsurance
	default:
		return CategoryGeneral
	}
}

// ScheduleQuery adalah filter daftar jadwal.
type ScheduleQuery struct {
	PolyclinicID int64
	DoctorID     int64
	DayOfWeek    int
	Active       *bool
	Search       string
	Page         int
	PerPage      int
}

// ScheduleRequest dipakai untuk create/update jadwal.
type ScheduleRequest struct {
	DoctorID       int64   `json:"doctor_id" binding:"required,gt=0"`
	PolyclinicID   int64   `json:"polyclinic_id" binding:"required,gt=0"`
	DayOfWeek      int16   `json:"day_of_week" binding:"required,min=1,max=7"`
	SessionNo      int16   `json:"session_no" binding:"omitempty,min=1,max=9"`
	StartTime      string  `json:"start_time" binding:"required"`
	EndTime        string  `json:"end_time" binding:"required"`
	QuotaJKN       int     `json:"quota_jkn" binding:"min=0,max=500"`
	QuotaGeneral   int     `json:"quota_general" binding:"min=0,max=500"`
	QuotaInsurance int     `json:"quota_insurance" binding:"min=0,max=500"`
	QuotaOnlinePct *int16  `json:"quota_online_pct" binding:"omitempty,min=0,max=100"`
	RoomName       *string `json:"room_name" binding:"omitempty,max=60"`
	ValidFrom      string  `json:"valid_from" binding:"required"`
	ValidTo        *string `json:"valid_to"`
	IsActive       *bool   `json:"is_active"`
}

// RefBrief ringkasan referensi.
type RefBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ScheduleResponse adalah representasi jadwal.
type ScheduleResponse struct {
	ID             int64     `json:"id"`
	Doctor         RefBrief  `json:"doctor"`
	Polyclinic     RefBrief  `json:"polyclinic"`
	DayOfWeek      int16     `json:"day_of_week"`
	DayName        string    `json:"day_name"`
	SessionNo      int16     `json:"session_no"`
	StartTime      string    `json:"start_time"`
	EndTime        string    `json:"end_time"`
	QuotaJKN       int       `json:"quota_jkn"`
	QuotaGeneral   int       `json:"quota_general"`
	QuotaInsurance int       `json:"quota_insurance"`
	QuotaTotal     int       `json:"quota_total"`
	QuotaOnlinePct int16     `json:"quota_online_pct"`
	RoomName       *string   `json:"room_name"`
	ValidFrom      string    `json:"valid_from"`
	ValidTo        *string   `json:"valid_to"`
	IsActive       bool      `json:"is_active"`
	BlockedReason  *string   `json:"blocked_reason"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ExceptionRequest mencatat pengecualian jadwal pada tanggal tertentu.
type ExceptionRequest struct {
	DoctorID            int64   `json:"doctor_id" binding:"required,gt=0"`
	ScheduleID          *int64  `json:"schedule_id"` // kosong = seluruh sesi dokter pada tanggal tsb.
	ExceptionDate       string  `json:"exception_date" binding:"required"`
	ExceptionType       string  `json:"exception_type" binding:"required,oneof=LIBUR CUTI SEMINAR OPERASI PENGGANTI TAMBAHAN"`
	ReplacementDoctorID *int64  `json:"replacement_doctor_id"`
	Reason              *string `json:"reason" binding:"omitempty,max=255"`
}

// ExceptionResponse adalah pengecualian jadwal.
type ExceptionResponse struct {
	ID             int64     `json:"id"`
	Doctor         RefBrief  `json:"doctor"`
	ScheduleID     *int64    `json:"schedule_id"`
	ScheduleLabel  *string   `json:"schedule_label"`
	ExceptionDate  string    `json:"exception_date"`
	ExceptionType  string    `json:"exception_type"`
	Replacement    *RefBrief `json:"replacement"`
	Reason         *string   `json:"reason"`
	ActiveBookings int64     `json:"active_bookings"`
	CreatedAt      time.Time `json:"created_at"`
}

// AvailabilityQuery adalah filter ketersediaan sesi.
type AvailabilityQuery struct {
	Date         time.Time
	PolyclinicID int64
	DoctorID     int64
	ScheduleID   int64
	PayerType    string
}

// QuotaInfo adalah pemakaian kuota satu kategori.
type QuotaInfo struct {
	Category    string `json:"category"`
	Quota       int    `json:"quota"`
	Used        int    `json:"used"`
	Remaining   int    `json:"remaining"`
	OnlineQuota int    `json:"online_quota"`
	OnlineUsed  int    `json:"online_used"`
}

// SessionAvailability adalah ketersediaan satu sesi praktik pada satu tanggal.
type SessionAvailability struct {
	ScheduleID        int64       `json:"schedule_id"`
	Date              string      `json:"date"`
	Doctor            RefBrief    `json:"doctor"`
	ActingDoctor      RefBrief    `json:"acting_doctor"` // dokter pengganti bila ada
	Polyclinic        RefBrief    `json:"polyclinic"`
	QueueCluster      string      `json:"queue_cluster"`
	SessionNo         int16       `json:"session_no"`
	StartTime         string      `json:"start_time"`
	EndTime           string      `json:"end_time"`
	RoomName          *string     `json:"room_name"`
	AvgServiceMinutes int         `json:"avg_service_minutes"`
	Quotas            []QuotaInfo `json:"quotas"`
	TotalUsed         int         `json:"total_used"`
	Available         bool        `json:"available"`
	UnavailableReason *string     `json:"unavailable_reason"`
	EstimatedNextTime string      `json:"estimated_next_time"`
}

// Quota mengembalikan info kuota untuk satu kategori.
func (a *SessionAvailability) Quota(category string) QuotaInfo {
	for _, q := range a.Quotas {
		if q.Category == category {
			return q
		}
	}
	return QuotaInfo{Category: category}
}

// DoctorLookup adalah item lookup dokter.
type DoctorLookup struct {
	ID               int64   `json:"id"`
	EmployeeID       int64   `json:"employee_id"`
	Name             string  `json:"name"`
	EmployeeNo       string  `json:"employee_no"`
	Specialization   *string `json:"specialization"`
	MainPolyclinicID *int64  `json:"main_polyclinic_id"`
}

// PolyclinicLookup adalah item lookup poliklinik.
type PolyclinicLookup struct {
	ID                int64  `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Category          string `json:"category"`
	QueueCluster      string `json:"queue_cluster"`
	AvgServiceMinutes int    `json:"avg_service_minutes"`
	IsExecutive       bool   `json:"is_executive"`
}
