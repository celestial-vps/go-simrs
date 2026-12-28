// Command api menjalankan REST API SIMRS (Gin + GORM + Redis).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/config"
	"github.com/rs-simrs/go-simrs/internal/middleware"
	"github.com/rs-simrs/go-simrs/internal/modules/adt"
	"github.com/rs-simrs/go-simrs/internal/modules/attachment"
	"github.com/rs-simrs/go-simrs/internal/modules/auth"
	"github.com/rs-simrs/go-simrs/internal/modules/booking"
	"github.com/rs-simrs/go-simrs/internal/modules/critical_care"
	"github.com/rs-simrs/go-simrs/internal/modules/customer_care"
	"github.com/rs-simrs/go-simrs/internal/modules/doctor_salary"
	"github.com/rs-simrs/go-simrs/internal/modules/doctor_schedule"
	"github.com/rs-simrs/go-simrs/internal/modules/emergency"
	"github.com/rs-simrs/go-simrs/internal/modules/emr_clinical"
	"github.com/rs-simrs/go-simrs/internal/modules/hris_employee"
	"github.com/rs-simrs/go-simrs/internal/modules/hris_shift"
	"github.com/rs-simrs/go-simrs/internal/modules/laboratory"
	"github.com/rs-simrs/go-simrs/internal/modules/nutrition"
	"github.com/rs-simrs/go-simrs/internal/modules/patient"
	"github.com/rs-simrs/go-simrs/internal/modules/queue"
	"github.com/rs-simrs/go-simrs/internal/modules/radiology"
	"github.com/rs-simrs/go-simrs/internal/modules/registration"
	"github.com/rs-simrs/go-simrs/internal/modules/surgery"
	"github.com/rs-simrs/go-simrs/internal/modules/user_rbac"
	"github.com/rs-simrs/go-simrs/pkg/accounting_engine"
	"github.com/rs-simrs/go-simrs/pkg/jwt"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}

	db, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	rdb, err := config.NewRedis(cfg)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()

	jwtManager, err := jwt.NewManager(jwt.Config{
		AccessSecret: cfg.JWTAccessSecret, RefreshSecret: cfg.JWTRefreshSecret,
		AccessTTL: cfg.JWTAccessTTL, RefreshTTL: cfg.JWTRefreshTTL, Issuer: "simrs",
	})
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}
	sessions := jwt.NewSessionStore(rdb)

	// Auto-Journal Engine dipakai bersama oleh modul keuangan (Fase 3+).
	_ = accounting_engine.New(db)

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(
		middleware.RequestID(),
		middleware.Recovery(),
		middleware.Logger(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSOrigins),
	)

	router.GET("/health", func(c *gin.Context) {
		sqlDB, _ := db.DB()
		dbErr := sqlDB.PingContext(c.Request.Context())
		redisErr := rdb.Ping(c.Request.Context()).Err()
		status := http.StatusOK
		if dbErr != nil || redisErr != nil {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, gin.H{"status": map[bool]string{true: "ok", false: "degraded"}[status == http.StatusOK],
			"database": dbErr == nil, "redis": redisErr == nil})
	})

	v1 := router.Group("/api/v1")
	authMW := middleware.AuthMiddleware(jwtManager, sessions)

	// Modul auth (login/refresh publik; sisanya butuh sesi)
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, jwtManager, sessions)
	auth.RegisterRoutes(v1, auth.NewController(authSvc), authMW)

	// Seluruh modul bisnis berada di balik AuthMiddleware + AuditMiddleware
	protected := v1.Group("", authMW, middleware.AuditMiddleware(db))
	rbacRepo := user_rbac.NewRepository(db)
	rbacSvc := user_rbac.NewService(db, rbacRepo, sessions)
	user_rbac.RegisterRoutes(protected, user_rbac.NewController(rbacSvc))

	// Fase 3: HRIS, kredensial, shift & presensi, gaji dokter & remunerasi
	employeeSvc := hris_employee.NewService(db, hris_employee.NewRepository(db))
	hris_employee.RegisterRoutes(protected, hris_employee.NewController(employeeSvc))

	shiftSvc := hris_shift.NewService(db, hris_shift.NewRepository(db), employeeSvc)
	hris_shift.RegisterRoutes(protected, hris_shift.NewController(shiftSvc))

	salarySvc := doctor_salary.NewService(db, doctor_salary.NewRepository(db))
	doctor_salary.RegisterRoutes(protected, doctor_salary.NewController(salarySvc))

	// Fase 4A: Front Office & ADT
	attachmentSvc, err := attachment.NewService(attachment.NewRepository(db), cfg.UploadDir)
	if err != nil {
		log.Fatalf("attachment: %v", err)
	}
	attachment.RegisterRoutes(protected, attachment.NewController(attachmentSvc))

	patientSvc := patient.NewService(db, patient.NewRepository(db))
	patient.RegisterRoutes(protected, patient.NewController(patientSvc))

	scheduleSvc := doctor_schedule.NewService(db, doctor_schedule.NewRepository(db))
	doctor_schedule.RegisterRoutes(protected, doctor_schedule.NewController(scheduleSvc))

	queueSvc := queue.NewService(db, queue.NewRepository(db))
	queue.RegisterRoutes(protected, queue.NewController(queueSvc))

	bookingSvc := booking.NewService(db, booking.NewRepository(db), scheduleSvc, queueSvc)
	booking.RegisterRoutes(protected, booking.NewController(bookingSvc))

	registrationSvc := registration.NewService(db, registration.NewRepository(db), scheduleSvc, queueSvc)
	registration.RegisterRoutes(protected, registration.NewController(registrationSvc))

	adtSvc := adt.NewService(db, adt.NewRepository(db), registrationSvc)
	adt.RegisterRoutes(protected, adt.NewController(adtSvc))

	customerCareSvc := customer_care.NewService(db, customer_care.NewRepository(db))
	customer_care.RegisterRoutes(protected, customer_care.NewController(customerCareSvc))

	// Fase 4B: pelayanan medis (RME poli, IGD, ranap/ICU) & penunjang (IBS, lab + bank darah, radiologi, gizi)
	emrSvc := emr_clinical.NewService(db, emr_clinical.NewRepository(db), queueSvc)
	emr_clinical.RegisterRoutes(protected, emr_clinical.NewController(emrSvc))
	emergency.RegisterRoutes(protected, emergency.NewController(emergency.NewService(db, emergency.NewRepository(db))))
	critical_care.RegisterRoutes(protected, critical_care.NewController(critical_care.NewService(db, critical_care.NewRepository(db))))
	surgery.RegisterRoutes(protected, surgery.NewController(surgery.NewService(db, surgery.NewRepository(db))))
	laboratory.RegisterRoutes(protected, laboratory.NewController(laboratory.NewService(db, laboratory.NewRepository(db))))
	radiology.RegisterRoutes(protected, radiology.NewController(radiology.NewService(db, radiology.NewRepository(db), cfg.PacsViewerURL)))
	nutrition.RegisterRoutes(protected, nutrition.NewController(nutrition.NewService(db, nutrition.NewRepository(db))))

	// Job harian: tandai izin kedaluwarsa & blokir jadwal praktik dokter yang STR/SIP-nya mati.
	jobCtx, stopJobs := context.WithCancel(context.Background())
	defer stopJobs()
	go runDaily(jobCtx, "credential-expiry", func(ctx context.Context) error {
		res, err := employeeSvc.RunExpiryCheck(ctx)
		if err == nil {
			log.Printf("credential-expiry: %d jadwal diblokir, %d izin berstatus kedaluwarsa", res.BlockedSchedules, res.ExpiredMarked)
		}
		return err
	})
	// Job harian: booking yang tanggalnya lewat tanpa check-in ditandai TIDAK_HADIR (mengembalikan kuota laporan).
	go runDaily(jobCtx, "booking-no-show", func(ctx context.Context) error {
		res, err := bookingSvc.MarkNoShow(ctx)
		if err == nil && res.Marked > 0 {
			log.Printf("booking-no-show: %d booking ditandai tidak hadir", res.Marked)
		}
		return err
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("SIMRS API berjalan di http://localhost:%s (env=%s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("mematikan server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown paksa: %v", err)
	}
}

// runDaily menjalankan fn saat start lalu setiap hari pukul 00:05 waktu lokal sampai ctx dibatalkan.
func runDaily(ctx context.Context, name string, fn func(context.Context) error) {
	run := func() {
		c, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if err := fn(c); err != nil {
			log.Printf("%s: gagal: %v", name, err)
		}
	}
	run()
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 0, 5, 0, 0, time.Local).AddDate(0, 0, 1)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			run()
		}
	}
}
