package queue

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rs-simrs/go-simrs/pkg/response"
)

// Repository adalah akses data modul queue.
type Repository interface {
	WithTx(tx *gorm.DB) Repository

	ListClusters(ctx context.Context) ([]Cluster, error)
	GetCluster(ctx context.Context, id int64) (*Cluster, error)
	GetClusterByCode(ctx context.Context, code string) (*Cluster, error)
	ListCounters(ctx context.Context, clusterID int64) ([]Counter, error)
	GetCounter(ctx context.Context, id int64) (*Counter, error)
	PolyclinicCluster(ctx context.Context, polyclinicID int64) (string, error)

	CreateTicket(ctx context.Context, t *Ticket) error
	GetTicket(ctx context.Context, id int64, lock bool) (*Ticket, error)
	GetTicketRow(ctx context.Context, id int64) (*ticketRow, error)
	ListTickets(ctx context.Context, q TicketQuery) ([]ticketRow, int64, error)
	NextWaiting(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID *int64) (*Ticket, error)
	UpdateTicket(ctx context.Context, id int64, fields map[string]any) error
	OpenTicketForRegistration(ctx context.Context, registrationID int64, stage string) (*Ticket, error)

	BoardCalling(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) ([]ticketRow, error)
	BoardWaiting(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64, limit int) ([]ticketRow, error)
	BoardCounts(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) (map[string]int, error)

	SyncRegistrationStatus(ctx context.Context, registrationID int64, status string) error
}

type repository struct{ db *gorm.DB }

// NewRepository membuat Repository berbasis GORM.
func NewRepository(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithTx(tx *gorm.DB) Repository { return &repository{db: tx} }

func day(t time.Time) string { return t.Format("2006-01-02") }

// ---------------------------------------------------------------- Cluster & loket

func (r *repository) ListClusters(ctx context.Context) ([]Cluster, error) {
	var rows []Cluster
	err := r.db.WithContext(ctx).Where("is_active").Order("id").Find(&rows).Error
	return rows, err
}

func (r *repository) GetCluster(ctx context.Context, id int64) (*Cluster, error) {
	var c Cluster
	if err := r.db.WithContext(ctx).Where("is_active").First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) GetClusterByCode(ctx context.Context, code string) (*Cluster, error) {
	var c Cluster
	if err := r.db.WithContext(ctx).Where("code = ? AND is_active", code).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) ListCounters(ctx context.Context, clusterID int64) ([]Counter, error) {
	tx := r.db.WithContext(ctx).Where("is_active")
	if clusterID > 0 {
		tx = tx.Where("cluster_id = ?", clusterID)
	}
	var rows []Counter
	err := tx.Order("cluster_id, code").Find(&rows).Error
	return rows, err
}

func (r *repository) GetCounter(ctx context.Context, id int64) (*Counter, error) {
	var c Counter
	if err := r.db.WithContext(ctx).Where("is_active").First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repository) PolyclinicCluster(ctx context.Context, polyclinicID int64) (string, error) {
	var code string
	res := r.db.WithContext(ctx).Raw("SELECT queue_cluster FROM polyclinics WHERE id = ? AND deleted_at IS NULL", polyclinicID).Scan(&code)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 0 {
		return "", gorm.ErrRecordNotFound
	}
	return code, nil
}

// ---------------------------------------------------------------- Tiket

func (r *repository) CreateTicket(ctx context.Context, t *Ticket) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *repository) GetTicket(ctx context.Context, id int64, lock bool) (*Ticket, error) {
	tx := r.db.WithContext(ctx)
	if lock {
		tx = tx.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var t Ticket
	if err := tx.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repository) baseRows(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("queue_tickets t").
		Select(`t.*, c.code AS cluster_code, c.name AS cluster_name, qc.name AS counter_name, pl.name AS polyclinic_name,
			NULLIF(trim(concat_ws(' ', e.front_title, e.full_name, e.back_title)), '') AS doctor_name,
			p.full_name AS patient_name, p.medical_record_no`).
		Joins("JOIN queue_clusters c ON c.id = t.cluster_id").
		Joins("LEFT JOIN queue_counters qc ON qc.id = t.counter_id").
		Joins("LEFT JOIN polyclinics pl ON pl.id = t.polyclinic_id").
		Joins("LEFT JOIN doctors d ON d.id = t.doctor_id").
		Joins("LEFT JOIN employees e ON e.id = d.employee_id").
		Joins("LEFT JOIN patients p ON p.id = t.patient_id")
}

func (r *repository) GetTicketRow(ctx context.Context, id int64) (*ticketRow, error) {
	var rows []ticketRow
	if err := r.baseRows(ctx).Where("t.id = ?", id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &rows[0], nil
}

func filterBoard(tx *gorm.DB, clusterID int64, date time.Time, stage string, polyclinicID int64) *gorm.DB {
	tx = tx.Where("t.queue_date = ?", day(date))
	if clusterID > 0 {
		tx = tx.Where("t.cluster_id = ?", clusterID)
	}
	if stage != "" {
		tx = tx.Where("t.stage = ?", stage)
	}
	if polyclinicID > 0 {
		tx = tx.Where("t.polyclinic_id = ?", polyclinicID)
	}
	return tx
}

func (r *repository) ListTickets(ctx context.Context, q TicketQuery) ([]ticketRow, int64, error) {
	count := filterBoard(r.db.WithContext(ctx).Table("queue_tickets t").
		Joins("LEFT JOIN patients p ON p.id = t.patient_id"), q.ClusterID, q.Date, q.Stage, q.PolyclinicID)
	list := filterBoard(r.baseRows(ctx), q.ClusterID, q.Date, q.Stage, q.PolyclinicID)
	if q.Status != "" {
		count = count.Where("t.status = ?", q.Status)
		list = list.Where("t.status = ?", q.Status)
	}
	if q.Search != "" {
		like := response.LikePattern(q.Search)
		cond := "lower(t.ticket_no) LIKE ? OR lower(coalesce(p.full_name,'')) LIKE ? OR coalesce(p.medical_record_no,'') LIKE ?"
		count = count.Where(cond, like, like, like)
		list = list.Where(cond, like, like, like)
	}
	var total int64
	if err := count.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ticketRow
	err := list.Order("t.stage, t.priority DESC, t.sequence_no").Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Scan(&rows).Error
	return rows, total, err
}

// NextWaiting mengambil tiket MENUNGGU berikutnya (prioritas tertinggi lalu nomor urut terkecil) dan menguncinya.
// SKIP LOCKED membuat dua loket yang memanggil bersamaan tidak mendapatkan tiket yang sama.
func (r *repository) NextWaiting(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID *int64) (*Ticket, error) {
	tx := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("cluster_id = ? AND queue_date = ? AND stage = ? AND status = 'MENUNGGU'", clusterID, day(date), stage)
	if polyclinicID != nil {
		tx = tx.Where("polyclinic_id = ?", *polyclinicID)
	}
	var t Ticket
	if err := tx.Order("priority DESC, sequence_no ASC").First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repository) UpdateTicket(ctx context.Context, id int64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&Ticket{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) OpenTicketForRegistration(ctx context.Context, registrationID int64, stage string) (*Ticket, error) {
	var t Ticket
	err := r.db.WithContext(ctx).
		Where("registration_id = ? AND stage = ? AND status IN ('MENUNGGU','DIPANGGIL','DILAYANI','DILEWATI')", registrationID, stage).
		Order("id DESC").First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ---------------------------------------------------------------- Papan display

func (r *repository) BoardCalling(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) ([]ticketRow, error) {
	var rows []ticketRow
	err := filterBoard(r.baseRows(ctx), clusterID, date, stage, polyclinicID).
		Where("t.status IN ('DIPANGGIL','DILAYANI') AND t.counter_id IS NOT NULL").
		Where(`t.id = (SELECT t2.id FROM queue_tickets t2 WHERE t2.counter_id = t.counter_id AND t2.queue_date = t.queue_date
			AND t2.status IN ('DIPANGGIL','DILAYANI') ORDER BY t2.called_at DESC NULLS LAST, t2.id DESC LIMIT 1)`).
		Order("t.called_at DESC").Scan(&rows).Error
	return rows, err
}

func (r *repository) BoardWaiting(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64, limit int) ([]ticketRow, error) {
	var rows []ticketRow
	err := filterBoard(r.baseRows(ctx), clusterID, date, stage, polyclinicID).
		Where("t.status = 'MENUNGGU'").Order("t.priority DESC, t.sequence_no").Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *repository) BoardCounts(ctx context.Context, clusterID int64, date time.Time, stage string, polyclinicID int64) (map[string]int, error) {
	type row struct {
		Status string
		N      int
	}
	var rows []row
	err := filterBoard(r.db.WithContext(ctx).Table("queue_tickets t"), clusterID, date, stage, polyclinicID).
		Select("t.status, count(*) AS n").Group("t.status").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := map[string]int{"MENUNGGU": 0, "DIPANGGIL": 0, "DILAYANI": 0, "DILEWATI": 0, "SELESAI": 0, "BATAL": 0}
	for _, r := range rows {
		out[r.Status] = r.N
	}
	return out, nil
}

// SyncRegistrationStatus memperbarui status kunjungan mengikuti tahapan antrean (tidak menyentuh kunjungan yang sudah ditutup).
func (r *repository) SyncRegistrationStatus(ctx context.Context, registrationID int64, status string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE registrations SET status = ?
		WHERE id = ? AND deleted_at IS NULL AND status NOT IN ('SELESAI','BATAL','PULANG','DIRAWAT')`, status, registrationID).Error
}
