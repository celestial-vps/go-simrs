package emr_clinical

import (
	"github.com/gin-gonic/gin"

	"github.com/rs-simrs/go-simrs/internal/middleware"
)

// RegisterRoutes mendaftarkan endpoint RME.
func RegisterRoutes(v1 *gin.RouterGroup, ctrl *Controller) {
	anyOf := middleware.RequireAnyPermission
	view := anyOf("rme.view", "igd.view", "ranap.view", "icu.view")
	write := anyOf("rme.create", "rme.update", "igd.create", "ranap.create", "icu.create")

	g := v1.Group("/emr")
	g.GET("/worklist", view, ctrl.Worklist)
	g.GET("/templates", view, ctrl.Templates)
	g.GET("/icd10", view, ctrl.ICD10)
	g.GET("/icd9", view, ctrl.ICD9)
	g.GET("/drugs", view, ctrl.Drugs)
	g.GET("/supervisions", middleware.RequirePermission("rme.verify"), ctrl.Supervisions)
	g.POST("/supervisions/:supervisionId/verify", middleware.RequirePermission("rme.verify"), ctrl.Verify)
	g.GET("/consults/inbox", view, ctrl.ConsultInbox)
	g.POST("/consults/:consultId/answer", write, ctrl.AnswerConsult)
	g.PUT("/cppt/:cpptId", write, ctrl.UpdateCPPT)
	g.POST("/cppt/:cpptId/sign", anyOf("rme.sign", "rme.create", "ranap.create"), ctrl.SignCPPT)
	g.POST("/prescriptions/:rxId/cancel", write, ctrl.CancelPrescription)

	p := g.Group("/patients/:id")
	p.GET("/allergies", view, ctrl.Allergies)
	p.POST("/allergies", write, ctrl.AddAllergy)
	p.DELETE("/allergies/:allergyId", write, ctrl.DeleteAllergy)

	r := g.Group("/registrations/:id")
	r.GET("/context", view, ctrl.Context)
	r.GET("/vitals", view, ctrl.Vitals)
	r.POST("/vitals", write, ctrl.AddVital)
	r.GET("/assessments", view, ctrl.Assessments)
	r.POST("/assessments", write, ctrl.SaveAssessment)
	r.GET("/cppt", view, ctrl.CPPTs)
	r.POST("/cppt", write, ctrl.AddCPPT)
	r.GET("/diagnoses", view, ctrl.Diagnoses)
	r.POST("/diagnoses", write, ctrl.AddDiagnosis)
	r.DELETE("/diagnoses/:itemId", write, ctrl.DeleteDiagnosis)
	r.GET("/procedures", view, ctrl.Procedures)
	r.POST("/procedures", write, ctrl.AddProcedure)
	r.POST("/procedures/:itemId/cancel", write, ctrl.CancelProcedure)
	r.GET("/odontogram", view, ctrl.Odontogram)
	r.POST("/odontogram", write, ctrl.SaveOdontogram)
	r.GET("/refraction", view, ctrl.Refraction)
	r.PUT("/refraction", write, ctrl.SaveRefraction)
	r.GET("/growth", view, ctrl.Growth)
	r.POST("/growth", write, ctrl.AddGrowth)
	r.GET("/partograph", view, ctrl.Partograph)
	r.POST("/partograph", write, ctrl.AddPartograph)
	r.GET("/consults", view, ctrl.Consults)
	r.POST("/consults", write, ctrl.RequestConsult)
	r.GET("/letters", view, ctrl.Letters)
	r.POST("/letters", write, ctrl.CreateLetter)
	r.GET("/prescriptions", view, ctrl.Prescriptions)
	r.POST("/prescriptions", write, ctrl.CreatePrescription)
	r.POST("/prescriptions/check", write, ctrl.CheckRx)
	r.GET("/resume", view, ctrl.Resume)
	r.PUT("/resume", write, ctrl.SaveResume)
	r.POST("/start-nurse", write, ctrl.StartNurse)
	r.POST("/nurse-done", write, ctrl.NurseDone)
	r.POST("/start-exam", write, ctrl.StartExam)
	r.POST("/finish-exam", write, ctrl.FinishExam)
}
