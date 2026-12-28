package doctor_schedule

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint jadwal praktik & lookup front office.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	perm := middleware.RequirePermission
	foView := middleware.RequireAnyPermission("jadwal_dokter.view", "booking.view", "registrasi.view", "antrean.view", "adt.view", "customer_care.view")

	v1.GET("/front-office/doctors", foView, ctrl.LookupDoctors)
	v1.GET("/front-office/polyclinics", foView, ctrl.LookupPolyclinics)

	g := v1.Group("/doctor-schedules")
	g.GET("", perm("jadwal_dokter.view"), ctrl.ListSchedules)
	g.GET("/availability", foView, ctrl.Availability)
	g.GET("/:id", perm("jadwal_dokter.view"), ctrl.GetSchedule)
	g.POST("", perm("jadwal_dokter.create"), ctrl.CreateSchedule)
	g.PUT("/:id", perm("jadwal_dokter.update"), ctrl.UpdateSchedule)
	g.DELETE("/:id", perm("jadwal_dokter.delete"), ctrl.DeleteSchedule)

	e := v1.Group("/doctor-schedule-exceptions")
	e.GET("", foView, ctrl.ListExceptions)
	e.POST("", perm("jadwal_dokter.update"), ctrl.CreateException)
	e.DELETE("/:id", perm("jadwal_dokter.update"), ctrl.DeleteException)
}
