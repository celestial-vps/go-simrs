// Command smoke4b: smoke test end-to-end Fase 4B terhadap binary API asli (SEMENTARA, hapus setelah dipakai).
// Menjalankan miniredis + API, lalu menguji alur PPDS, CDSS, WHO SSC, bank darah, dan gizi lewat HTTP
// serta memverifikasi status di database.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alicebob/miniredis/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	base = "http://127.0.0.1:18089/api/v1"
	dsn  = "postgres://verify@localhost:54399/simrs_test?sslmode=disable"
	pwd  = "Admin@12345"
)

var (
	db      *sql.DB
	pass    int
	fail    int
	samples = filepath.Join(os.TempDir(), "smoke4b-samples")
)

type env struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    json.RawMessage   `json:"data"`
	Errors  map[string]string `json:"errors"`
}

type obj = map[string]any

func check(name string, ok bool, detail string) {
	if ok {
		pass++
		fmt.Printf("  PASS  %s\n", name)
		return
	}
	fail++
	fmt.Printf("  FAIL  %s -- %s\n", name, detail)
}

func call(tok, method, path string, body any) (int, env) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, env{Message: err.Error()}
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var e env
	_ = json.Unmarshal(raw, &e)
	if e.Message == "" && res.StatusCode >= 400 {
		e.Message = string(raw)
	}
	return res.StatusCode, e
}

// save menyimpan contoh respons untuk pencocokan field dengan interface TypeScript.
func save(name string, data json.RawMessage) {
	_ = os.WriteFile(filepath.Join(samples, name+".json"), data, 0o644)
}

func decode[T any](raw json.RawMessage) T {
	var v T
	_ = json.Unmarshal(raw, &v)
	return v
}

func num(m obj, k string) int64 {
	switch v := m[k].(type) {
	case float64:
		return int64(v)
	case string:
		var n int64
		fmt.Sscan(v, &n)
		return n
	}
	return 0
}

func str(m obj, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func one[T any](q string, args ...any) T {
	var v T
	if err := db.QueryRow(q, args...).Scan(&v); err != nil {
		fmt.Printf("  (query gagal: %v | %s)\n", err, q)
	}
	return v
}

func login(user string) string {
	st, e := call("", "POST", "/auth/login", obj{"username": user, "password": pwd})
	if st != 200 {
		fmt.Printf("login %s gagal: %d %s\n", user, st, e.Message)
		os.Exit(1)
	}
	return str(decode[obj](e.Data), "access_token")
}

func msg(st int, e env) string {
	return fmt.Sprintf("HTTP %d: %s %v", st, e.Message, e.Errors)
}

func main() {
	_ = os.MkdirAll(samples, 0o755)
	var err error
	if db, err = sql.Open("pgx", dsn); err != nil {
		panic(err)
	}
	mr, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	defer mr.Close()

	api := exec.Command(filepath.Join(os.TempDir(), "simrs-api.exe"))
	api.Dir = os.TempDir()
	api.Env = append(os.Environ(),
		"APP_ENV=local", "APP_PORT=18089", "DB_HOST=localhost", "DB_PORT=54399", "DB_USER=verify", "DB_PASSWORD=", "DB_NAME=simrs_test",
		"REDIS_ADDR="+mr.Addr(), "JWT_ACCESS_SECRET=smoke-access-secret-0123456789abcdef0123", "JWT_REFRESH_SECRET=smoke-refresh-secret-0123456789abcdef012",
		"UPLOAD_DIR="+filepath.Join(os.TempDir(), "smoke4b-upload"), "PACS_VIEWER_URL=http://pacs.local/viewer?StudyInstanceUIDs={uid}")
	logf, _ := os.Create(filepath.Join(os.TempDir(), "smoke4b-api.log"))
	api.Stdout, api.Stderr = logf, logf
	if err := api.Start(); err != nil {
		panic(err)
	}
	defer func() { _ = api.Process.Kill() }()
	for i := 0; i < 60; i++ {
		if r, err := http.Get("http://127.0.0.1:18089/health"); err == nil && r.StatusCode == 200 {
			r.Body.Close()
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	dpjp, ppds, nurse, analis, gizi := login("superadmin"), login("smk_ppds"), login("smk_perawat"), login("smk_analis"), login("smk_gizi")
	rj := one[int64]("SELECT id FROM registrations WHERE registration_no='SMK-RJ-0001'")
	ri := one[int64]("SELECT id FROM registrations WHERE registration_no='SMK-RI-0001'")
	patient := one[int64]("SELECT id FROM patients WHERE medical_record_no='SMK-000001'")
	dpjpDoc := one[int64]("SELECT d.id FROM doctors d JOIN employees e ON e.id=d.employee_id WHERE e.employee_no='SMK-DPJP'")
	anesDoc := one[int64]("SELECT d.id FROM doctors d JOIN employees e ON e.id=d.employee_id WHERE e.employee_no='SMK-ANES'")
	analisEmp := one[int64]("SELECT id FROM employees WHERE employee_no='SMK-ANALIS'")
	drug := func(code string) int64 { return one[int64]("SELECT id FROM drug_items WHERE code=$1", code) }

	alur1(dpjp, ppds, rj)
	alur2(dpjp, nurse, rj, patient, drug)
	alur3(dpjp, nurse, ri, dpjpDoc, anesDoc)
	alur4(dpjp, nurse, analis, ri, analisEmp)
	alur5(gizi, nurse, ri)

	fmt.Printf("\nHASIL: %d PASS, %d FAIL (log API: %s, sampel JSON: %s)\n", pass, fail, logf.Name(), samples)
	if fail > 0 {
		os.Exit(1)
	}
}

// ---------------------------------------------------------------- Alur 1: supervisi PPDS
func alur1(dpjp, ppds string, rj int64) {
	fmt.Println("\n== Alur 1: Supervisi PPDS")
	st, e := call(ppds, "GET", fmt.Sprintf("/emr/registrations/%d/context", rj), nil)
	ctx := decode[obj](e.Data)
	staff, _ := ctx["staff"].(obj)
	check("context PPDS: is_trainee=true", st == 200 && staff["is_trainee"] == true, msg(st, e))
	save("emr_context", e.Data)

	st, e = call(ppds, "POST", fmt.Sprintf("/emr/registrations/%d/cppt", rj), obj{"entry_type": "CPPT", "subjective": "Nyeri perut kanan atas 2 hari",
		"objective": "Murphy sign (+)", "assessment": "Suspek kolesistitis", "plan": "USG abdomen, analgetik", "draft": false})
	cppt := decode[obj](e.Data)
	check("PPDS buat CPPT -> otomatis DRAFT", st == 201 && str(cppt, "status") == "DRAFT", msg(st, e)+" status="+str(cppt, "status"))
	cpptID := num(cppt, "id")

	st, e = call(ppds, "POST", fmt.Sprintf("/emr/registrations/%d/prescriptions", rj), obj{"rx_type": "RAWAT_JALAN",
		"items": []obj{{"drug_id": one[int64]("SELECT id FROM drug_items WHERE code='OBT-PCT500'"), "qty": 10, "frequency": "3x1", "route": "ORAL", "duration_days": 3}}})
	rx := decode[obj](e.Data)
	check("PPDS buat e-Resep -> DRAFT", st == 201 && str(rx, "status") == "DRAFT", msg(st, e))
	rxID := num(rx, "id")

	st, e = call(ppds, "POST", fmt.Sprintf("/emr/cppt/%d/sign", cpptID), nil)
	check("PPDS tidak boleh tanda tangan CPPT sendiri (403/409)", st == 403 || st == 409, msg(st, e))

	st, e = call(dpjp, "GET", "/emr/supervisions?status=MENUNGGU&per_page=50", nil)
	rows := decode[[]obj](e.Data)
	save("emr_supervisions", e.Data)
	var supC, supR int64
	for _, r := range rows {
		if num(r, "cppt_entry_id") == cpptID {
			supC = num(r, "id")
		}
		if num(r, "prescription_id") == rxID {
			supR = num(r, "id")
		}
	}
	check("DPJP melihat 2 antrean supervisi (CPPT & resep)", supC > 0 && supR > 0, fmt.Sprintf("rows=%d cppt=%d rx=%d %s", len(rows), supC, supR, msg(st, e)))

	st, e = call(ppds, "POST", fmt.Sprintf("/emr/supervisions/%d/verify", supC), obj{"decision": "DISETUJUI"})
	check("PPDS tidak boleh memverifikasi (403)", st == 403, msg(st, e))

	st, e = call(dpjp, "POST", fmt.Sprintf("/emr/supervisions/%d/verify", supC), obj{"decision": "DISETUJUI", "notes": "Koreksi asesmen",
		"assessment": "Kolesistitis akut (K81.0)", "plan": "USG abdomen, antibiotik empiris, konsul bedah"})
	check("DPJP koreksi A/P & setujui CPPT", st == 200, msg(st, e))
	stt, a, p, hash := "", "", "", ""
	_ = db.QueryRow("SELECT status, coalesce(assessment,''), coalesce(plan,''), coalesce(signature_hash,'') FROM cppt_entries WHERE id=$1", cpptID).Scan(&stt, &a, &p, &hash)
	check("DB: CPPT FINAL + A/P terkoreksi + hash TTE", stt == "FINAL" && strings.Contains(a, "K81.0") && strings.Contains(p, "antibiotik") && len(hash) == 64,
		fmt.Sprintf("status=%s a=%q hash=%d", stt, a, len(hash)))
	check("DB: supervisi CPPT DISETUJUI + verified_by",
		one[string]("SELECT status FROM trainee_supervisions WHERE id=$1", supC) == "DISETUJUI" && one[int64]("SELECT coalesce(verified_by,0) FROM trainee_supervisions WHERE id=$1", supC) > 0, "")

	st, e = call(dpjp, "POST", fmt.Sprintf("/emr/supervisions/%d/verify", supR), obj{"decision": "DISETUJUI"})
	check("DPJP setujui e-Resep PPDS", st == 200, msg(st, e))
	check("DB: resep DIORDER atas nama DPJP",
		one[string]("SELECT status FROM prescriptions WHERE id=$1", rxID) == "DIORDER" &&
			one[int64]("SELECT doctor_id FROM prescriptions WHERE id=$1", rxID) == one[int64]("SELECT doctor_id FROM registrations WHERE id=$1", rj), "")

	st, e = call(dpjp, "POST", fmt.Sprintf("/emr/supervisions/%d/verify", supC), obj{"decision": "DISETUJUI"})
	check("Verifikasi ulang ditolak (409)", st == 409, msg(st, e))
}

// ---------------------------------------------------------------- Alur 2: e-Resep & CDSS
func alur2(dpjp, nurse string, rj, patient int64, drug func(string) int64) {
	fmt.Println("\n== Alur 2: e-Resep & CDSS")
	amx := drug("OBT-AMX500")
	st, e := call(nurse, "POST", fmt.Sprintf("/emr/patients/%d/allergies", patient), obj{"allergen_type": "OBAT", "drug_id": amx, "allergen_name": "Amoxicillin",
		"reaction": "Urtikaria", "severity": "BERAT"})
	check("Perawat catat alergi Amoxicillin", st == 201 || st == 200, msg(st, e))
	check("DB: patients.allergy_summary diperbarui", strings.Contains(one[string]("SELECT coalesce(allergy_summary,'') FROM patients WHERE id=$1", patient), "Amoxicillin"), "")

	item := func(code string) obj { return obj{"drug_id": drug(code), "qty": 10, "frequency": "3x1", "route": "ORAL"} }
	path := fmt.Sprintf("/emr/registrations/%d/prescriptions", rj)

	has := func(alerts []obj, typ string, blocking bool) bool {
		for _, a := range alerts {
			if str(a, "type") == typ && a["blocking"] == blocking {
				return true
			}
		}
		return false
	}

	st, e = call(dpjp, "POST", path+"/check", obj{"items": []obj{item("OBT-AMX500")}})
	al := decode[[]obj](e.Data)
	check("CDSS: ALERGI (blocking) untuk Amoxicillin", st == 200 && has(al, "ALERGI", true), msg(st, e))

	st, e = call(dpjp, "POST", path+"/check", obj{"items": []obj{item("OBT-IBU400"), item("OBT-WRF2")}})
	al = decode[[]obj](e.Data)
	check("CDSS: INTERAKSI MAJOR (blocking) Ibuprofen + Warfarin", st == 200 && has(al, "INTERAKSI", true), msg(st, e))
	check("CDSS: HIGH_ALERT (non-blocking) Warfarin", has(al, "HIGH_ALERT", false), fmt.Sprint(al))

	st, e = call(dpjp, "POST", path+"/check", obj{"items": []obj{item("OBT-AML10"), item("OBT-SIM20")}})
	al = decode[[]obj](e.Data)
	check("CDSS: interaksi MODERATE tidak memblokir", st == 200 && has(al, "INTERAKSI", false) && !has(al, "INTERAKSI", true), fmt.Sprint(al))

	st, e = call(dpjp, "POST", path+"/check", obj{"items": []obj{item("OBT-AML5"), item("OBT-AML10")}})
	al = decode[[]obj](e.Data)
	check("CDSS: DUPLIKASI terapi (Amlodipine 5 mg + 10 mg)", st == 200 && has(al, "DUPLIKASI", false), fmt.Sprint(al))

	st, e = call(dpjp, "POST", path, obj{"items": []obj{item("OBT-AMX500")}})
	check("Kirim resep alergi tanpa override -> 409 + field override_reason", st == 409 && e.Errors["override_reason"] != "", msg(st, e))

	st, e = call(dpjp, "POST", path, obj{"items": []obj{item("OBT-AMX500")}, "override_reason": "Uji provokasi di bawah pengawasan, premedikasi"})
	rx := decode[obj](e.Data)
	save("emr_prescription", e.Data)
	check("Kirim resep dengan override -> 201 DIORDER", st == 201 && str(rx, "status") == "DIORDER", msg(st, e))
	check("DB: alasan override & cdss_alerts tersimpan",
		one[string]("SELECT coalesce(cdss_override_reason,'') FROM prescriptions WHERE id=$1", num(rx, "id")) != "" &&
			one[string]("SELECT coalesce(cdss_alerts::text,'') FROM prescriptions WHERE id=$1", num(rx, "id")) != "", "")
}

// ---------------------------------------------------------------- Alur 3: WHO Surgical Safety Checklist
func alur3(dpjp, nurse string, ri, dpjpDoc, anesDoc int64) {
	fmt.Println("\n== Alur 3: Jadwal OK & WHO Safety Checklist")
	room := one[int64]("SELECT id FROM operating_rooms WHERE code='OK-1'")
	start := time.Now().Add(2 * time.Hour).Truncate(time.Minute)
	body := obj{"registration_id": ri, "operating_room_id": room, "procedure_name": "Kolesistektomi laparoskopik", "surgery_class": "BESAR",
		"urgency": "ELEKTIF", "planned_start": start.Format(time.RFC3339), "planned_end": start.Add(2 * time.Hour).Format(time.RFC3339),
		"operator_id": dpjpDoc, "anesthesiologist_id": anesDoc, "pre_diagnosis": "Kolelitiasis simptomatik"}
	st, e := call(dpjp, "POST", "/ok/schedules", body)
	d := decode[obj](e.Data)
	save("ok_schedule_detail", e.Data)
	id := num(d, "id")
	check("Buat jadwal operasi -> TERJADWAL", st == 201 && str(d, "status") == "TERJADWAL", msg(st, e))
	team, _ := d["team"].([]any)
	check("Operator & anestesi otomatis masuk tim", len(team) == 2, fmt.Sprintf("team=%d", len(team)))

	body["planned_start"] = start.Add(time.Hour).Format(time.RFC3339)
	body["planned_end"] = start.Add(3 * time.Hour).Format(time.RFC3339)
	st, e = call(dpjp, "POST", "/ok/schedules", body)
	check("Jadwal bentrok kamar/operator ditolak (409)", st == 409, msg(st, e))

	st, e = call(dpjp, "GET", "/ok/checklist-template", nil)
	tpl := decode[[]obj](e.Data)
	answers := func(phase string, override map[string]string) obj {
		out := obj{}
		for _, p := range tpl {
			if str(p, "phase") != phase {
				continue
			}
			for _, it := range p["items"].([]any) {
				k := str(it.(obj), "key")
				out[k] = "YA"
				if v, ok := override[k]; ok {
					out[k] = v
				}
			}
		}
		return out
	}
	ssc := func(phase string, ans obj, complete bool) (int, env) {
		return call(nurse, "PUT", fmt.Sprintf("/ok/schedules/%d/checklists/%s", id, phase), obj{"answers": ans, "complete": complete})
	}

	st, e = ssc("TIME_OUT", answers("TIME_OUT", nil), true)
	check("Time Out sebelum Sign In ditolak (409)", st == 409, msg(st, e))
	st, e = ssc("SIGN_OUT", answers("SIGN_OUT", nil), true)
	check("Sign Out saat TERJADWAL ditolak (409)", st == 409, msg(st, e))
	st, e = ssc("SIGN_IN", answers("SIGN_IN", map[string]string{"pulse_oximeter": "NA"}), true)
	check("Sign In dengan N/A pada butir wajib ditolak (422)", st == 422, msg(st, e))
	st, e = ssc("SIGN_IN", answers("SIGN_IN", map[string]string{"site_marked": "NA"}), true)
	check("Sign In lengkap & terkunci", st == 200, msg(st, e))
	st, e = ssc("SIGN_IN", answers("SIGN_IN", nil), false)
	check("Sign In terkunci tidak bisa diubah (409)", st == 409, msg(st, e))

	status := func(s string, reason any) (int, env) {
		return call(dpjp, "POST", fmt.Sprintf("/ok/schedules/%d/status", id), obj{"status": s, "reason": reason})
	}
	st, e = status("BERLANGSUNG", nil)
	check("TERJADWAL -> BERLANGSUNG (lompat) ditolak (409)", st == 409, msg(st, e))
	st, e = status("PRA_OP", nil)
	check("Status -> PRA_OP", st == 200, msg(st, e))
	st, e = status("BERLANGSUNG", nil)
	check("Mulai operasi sebelum Time Out ditolak (409)", st == 409, msg(st, e))
	st, e = ssc("TIME_OUT", answers("TIME_OUT", map[string]string{"team_introduced": "TIDAK"}), true)
	check("Time Out dengan jawaban TIDAK ditolak (422)", st == 422, msg(st, e))
	st, e = ssc("TIME_OUT", answers("TIME_OUT", nil), true)
	check("Time Out lengkap", st == 200, msg(st, e))
	st, e = status("BERLANGSUNG", nil)
	check("Mulai operasi (BERLANGSUNG)", st == 200, msg(st, e))
	st, e = status("SELESAI", nil)
	check("Selesai sebelum Sign Out ditolak (409)", st == 409, msg(st, e))
	st, e = ssc("SIGN_OUT", answers("SIGN_OUT", map[string]string{"specimen_labelled": "NA"}), true)
	check("Sign Out lengkap", st == 200, msg(st, e))

	rep := obj{"procedure_performed": "Kolesistektomi laparoskopik 4 port", "findings": "Kandung empedu hidrops, batu multipel", "blood_loss_ml": 50, "specimen_sent": true}
	st, e = call(dpjp, "PUT", fmt.Sprintf("/ok/schedules/%d/report", id), rep)
	check("Laporan: spesimen dikirim tanpa keterangan ditolak (422)", st == 422, msg(st, e))
	rep["specimen_description"] = "Kandung empedu utuh ke PA"
	st, e = call(dpjp, "PUT", fmt.Sprintf("/ok/schedules/%d/report", id), rep)
	check("Simpan draf laporan operasi", st == 200, msg(st, e))
	st, e = call(dpjp, "POST", fmt.Sprintf("/ok/schedules/%d/report/sign", id), nil)
	check("Tanda tangan tanpa diagnosis pasca bedah ditolak (422)", st == 422, msg(st, e))
	rep["post_diagnosis"] = "Kolesistitis kronis eksaserbasi akut"
	call(dpjp, "PUT", fmt.Sprintf("/ok/schedules/%d/report", id), rep)
	st, e = call(dpjp, "POST", fmt.Sprintf("/ok/schedules/%d/report/sign", id), nil)
	d = decode[obj](e.Data)
	r, _ := d["report"].(obj)
	check("Laporan ditandatangani -> FINAL + hash", st == 200 && str(r, "status") == "FINAL" && len(str(r, "signature_hash")) == 64, msg(st, e))
	st, e = call(dpjp, "PUT", fmt.Sprintf("/ok/schedules/%d/report", id), rep)
	check("Laporan FINAL tidak bisa diubah (409)", st == 409, msg(st, e))

	imp := obj{"implant_name": "Klip hemostatik Ti", "manufacturer": "Medtech", "serial_number": "SMK-SN-001", "lot_number": "L01"}
	st, e = call(nurse, "POST", fmt.Sprintf("/ok/schedules/%d/implants", id), imp)
	check("Catat implan", st == 201, msg(st, e))
	st, e = call(nurse, "POST", fmt.Sprintf("/ok/schedules/%d/implants", id), imp)
	check("Nomor seri implan ganda ditolak (409)", st == 409, msg(st, e))
	st, e = status("SELESAI", nil)
	d = decode[obj](e.Data)
	check("Operasi SELESAI + checklist 3/3", st == 200 && num(d, "checklist_done") == 3, msg(st, e))
	st, e = call(dpjp, "GET", "/ok/implants?search=SMK-SN", nil)
	check("Pelacakan implan berdasarkan no. seri", st == 200 && len(decode[[]obj](e.Data)) == 1, msg(st, e))
}

// ---------------------------------------------------------------- Alur 4: Bank darah & crossmatch
func alur4(dpjp, nurse, analis string, ri, analisEmp int64) {
	fmt.Println("\n== Alur 4: Bank darah & crossmatch")
	st, e := call(analis, "GET", "/emr/worklist?mode=ALL", nil)
	check("(Konfirmasi) analis tanpa rme.view ditolak di /emr/worklist (403)", st == 403, msg(st, e))
	st, e = call(analis, "GET", "/lab/patients?search=smoke", nil)
	pts := decode[[]obj](e.Data)
	save("lab_patients", e.Data)
	found := false
	for _, p := range pts {
		if num(p, "registration_id") == ri {
			found = true
		}
	}
	check("Analis cari pasien rawat inap (masuk 3 hari lalu) via /lab/patients", st == 200 && found, msg(st, e))

	today := time.Now()
	bag := func(no, abo string, days int) (int, env) {
		return call(analis, "POST", "/blood/bags", obj{"bag_no": no, "abo_group": abo, "rhesus": "+", "component": "PRC", "volume_ml": 250,
			"collected_date": today.AddDate(0, 0, -2).Format("2006-01-02"), "expiry_date": today.AddDate(0, 0, days).Format("2006-01-02"),
			"screening": obj{"HIV": "NR", "HBSAG": "NR", "HCV": "NR", "SIFILIS": "NR"}})
	}
	st, e = call(analis, "POST", "/blood/bags", obj{"bag_no": "SMK-BAG-R", "abo_group": "O", "rhesus": "+", "component": "PRC", "volume_ml": 250,
		"collected_date": today.Format("2006-01-02"), "expiry_date": today.AddDate(0, 0, 30).Format("2006-01-02"),
		"screening": obj{"HIV": "R", "HBSAG": "NR", "HCV": "NR", "SIFILIS": "NR"}})
	check("Kantong reaktif IMLTD ditolak masuk stok (422)", st == 422, msg(st, e))
	st1, _ := bag("SMK-BAG-O30", "O", 30)
	st2, _ := bag("SMK-BAG-O10", "O", 10)
	st3, _ := bag("SMK-BAG-A20", "A", 20)
	check("Terima 3 kantong PRC (O+ ED30, O+ ED10, A+ ED20)", st1 == 201 && st2 == 201 && st3 == 201, fmt.Sprint(st1, st2, st3))

	st, e = call(nurse, "POST", "/blood/requests", obj{"registration_id": ri, "component": "PRC", "qty_bags": 1, "urgency": "URGENT",
		"indication": "Anemia pasca operasi", "hb_value": 7.2, "patient_abo": "O", "patient_rhesus": "+"})
	req := decode[obj](e.Data)
	save("blood_request_detail", e.Data)
	reqID := num(req, "id")
	check("Perawat ajukan permintaan darah", st == 201 && str(req, "status") == "DIAJUKAN", msg(st, e))

	st, e = call(analis, "GET", fmt.Sprintf("/blood/requests/%d/compatible", reqID), nil)
	comp := decode[[]obj](e.Data)
	save("blood_compatible", e.Data)
	first := ""
	if len(comp) > 0 {
		first = str(comp[0], "bag_no")
	}
	onlyO := true
	for _, b := range comp {
		if str(b, "abo_group") != "O" {
			onlyO = false
		}
	}
	check("Kantong kompatibel hanya O (pasien O+) dan FEFO: ED terdekat dulu", st == 200 && first == "SMK-BAG-O10" && onlyO, fmt.Sprintf("first=%s n=%d %s", first, len(comp), msg(st, e)))

	bagID := func(no string) int64 { return one[int64]("SELECT id FROM blood_bags WHERE bag_no=$1", no) }
	xm := func(no, major string) (int, env) {
		return call(analis, "POST", fmt.Sprintf("/blood/requests/%d/crossmatch", reqID), obj{"blood_bag_id": bagID(no), "major_result": major, "minor_result": "COMPATIBLE", "auto_control": "NEGATIF"})
	}
	st, e = xm("SMK-BAG-A20", "COMPATIBLE")
	check("Crossmatch kantong A+ untuk pasien O+ ditolak (409)", st == 409, msg(st, e))
	st, e = xm("SMK-BAG-O30", "INCOMPATIBLE")
	check("Crossmatch inkompatibel tercatat, kantong tetap TERSEDIA", st == 200 && one[string]("SELECT status FROM blood_bags WHERE bag_no='SMK-BAG-O30'") == "TERSEDIA", msg(st, e))
	st, e = xm("SMK-BAG-O10", "COMPATIBLE")
	d := decode[obj](e.Data)
	check("Crossmatch compatible -> permintaan SIAP, kantong DICADANGKAN", st == 200 && str(d, "status") == "SIAP" &&
		one[string]("SELECT status FROM blood_bags WHERE bag_no='SMK-BAG-O10'") == "DICADANGKAN", msg(st, e)+" status="+str(d, "status"))

	st, e = call(analis, "POST", fmt.Sprintf("/blood/requests/%d/issue", reqID), obj{"blood_bag_ids": []int64{bagID("SMK-BAG-O30")}})
	check("Keluarkan kantong inkompatibel ditolak (409)", st == 409, msg(st, e))
	st, e = call(analis, "POST", fmt.Sprintf("/blood/requests/%d/issue", reqID), obj{"blood_bag_ids": []int64{bagID("SMK-BAG-O10")}})
	d = decode[obj](e.Data)
	check("Keluarkan kantong -> DIKELUARKAN", st == 200 && str(d, "status") == "DIKELUARKAN", msg(st, e)+" status="+str(d, "status"))

	before := one[float64]("SELECT coalesce(sum(volume_ml),0) FROM fluid_balance_entries WHERE registration_id=$1 AND fluid_type='TRANSFUSI' AND deleted_at IS NULL", ri)
	nurseEmp := one[int64]("SELECT id FROM employees WHERE employee_no='SMK-NURSE'")
	tx := obj{"blood_bag_id": bagID("SMK-BAG-O10"), "started_at": time.Now().Add(-90 * time.Minute).Format(time.RFC3339),
		"ended_at": time.Now().Add(-10 * time.Minute).Format(time.RFC3339), "volume_given_ml": 250, "reaction": "Tidak ada", "verified_by": nurseEmp}
	st, e = call(nurse, "POST", fmt.Sprintf("/blood/requests/%d/transfusions", reqID), tx)
	check("Verifikator kedua = pemberi ditolak (422)", st == 422, msg(st, e))
	tx["verified_by"] = analisEmp
	st, e = call(nurse, "POST", fmt.Sprintf("/blood/requests/%d/transfusions", reqID), tx)
	d = decode[obj](e.Data)
	check("Catat transfusi -> permintaan SELESAI, kantong DITRANSFUSIKAN", st == 201 && str(d, "status") == "SELESAI" &&
		one[string]("SELECT status FROM blood_bags WHERE bag_no='SMK-BAG-O10'") == "DITRANSFUSIKAN", msg(st, e)+" status="+str(d, "status"))
	after := one[float64]("SELECT coalesce(sum(volume_ml),0) FROM fluid_balance_entries WHERE registration_id=$1 AND fluid_type='TRANSFUSI' AND deleted_at IS NULL", ri)
	check("DB: 250 mL transfusi otomatis masuk balans cairan (INTAKE)", after-before == 250, fmt.Sprintf("before=%v after=%v", before, after))
	st, e = call(nurse, "GET", fmt.Sprintf("/icu/registrations/%d/fluids", ri), nil)
	fs := decode[obj](e.Data)
	check("API balans cairan menampilkan entri TRANSFUSI", st == 200 && strings.Contains(string(e.Data), "TRANSFUSI") && fs["entries"] != nil, msg(st, e))
	save("icu_fluids", e.Data)
	st, e = call(analis, "GET", "/blood/stock", nil)
	check("Rekap stok tersedia", st == 200, msg(st, e))
	save("blood_stock", e.Data)
}

// ---------------------------------------------------------------- Alur 5: Gizi
func alur5(gizi, nurse string, ri int64) {
	fmt.Println("\n== Alur 5: Gizi")
	dt := func(code string) int64 { return one[int64]("SELECT id FROM diet_types WHERE code=$1", code) }
	st, e := call(nurse, "POST", "/gizi/diet-orders", obj{"registration_id": ri, "diet_type_id": dt("BIASA"), "texture": "BIASA"})
	check("Perawat (ranap.create) order diet awal", st == 201, msg(st, e))
	st, e = call(gizi, "POST", "/gizi/diet-orders", obj{"registration_id": ri, "diet_type_id": dt("LAMBUNG"), "texture": "LUNAK", "food_allergies": "Udang"})
	p := decode[obj](e.Data)
	save("gizi_patient", e.Data)
	check("Ahli gizi ganti diet -> diet aktif Lambung/Lunak", st == 201 && str(p, "diet_code") == "LAMBUNG" && str(p, "texture") == "LUNAK", msg(st, e))
	check("DB: hanya 1 order diet AKTIF", one[int64]("SELECT count(*) FROM patient_diet_orders WHERE registration_id=$1 AND status='AKTIF'", ri) == 1, "")
	st, e = call(gizi, "POST", "/gizi/diet-orders", obj{"registration_id": ri, "diet_type_id": dt("PUASA"), "texture": "LUNAK"})
	check("Diet PUASA dengan tekstur bukan PUASA ditolak (422)", st == 422, msg(st, e))

	today := time.Now().Format("2006-01-02")
	st, e = call(gizi, "POST", "/gizi/meals/generate", obj{"date": today})
	g := decode[obj](e.Data)
	check("Buat jadwal saji hari ini -> 5 porsi", st == 200 && num(g, "created") == 5, msg(st, e)+fmt.Sprint(g))
	st, e = call(gizi, "POST", "/gizi/meals/generate", obj{"date": today})
	g = decode[obj](e.Data)
	check("Generate ulang idempoten (0 baru, 5 dilewati)", st == 200 && num(g, "created") == 0 && num(g, "skipped_existing") == 5, fmt.Sprint(g))

	st, e = call(gizi, "GET", "/gizi/meals?date="+today, nil)
	ml := decode[obj](e.Data)
	save("gizi_meals", e.Data)
	items, _ := ml["items"].([]any)
	var ids []int64
	for _, it := range items {
		m := it.(obj)
		if num(m, "registration_id") == ri {
			ids = append(ids, num(m, "id"))
		}
	}
	prod, _ := ml["production"].([]any)
	check("Daftar saji + rekap produksi dapur", st == 200 && len(ids) == 5 && len(prod) > 0, fmt.Sprintf("ids=%d prod=%d %s", len(ids), len(prod), msg(st, e)))

	st, e = call(gizi, "POST", "/gizi/meals/bulk-status", obj{"ids": ids, "status": "DIANTAR"})
	check("Lompat DIJADWALKAN -> DIANTAR massal dilewati (0 diubah)", st == 200 && num(decode[obj](e.Data), "updated") == 0, msg(st, e))
	st, e = call(gizi, "POST", "/gizi/meals/bulk-status", obj{"ids": ids, "status": "DISIAPKAN"})
	check("Tandai 5 porsi DISIAPKAN massal", st == 200 && num(decode[obj](e.Data), "updated") == 5, msg(st, e))
	st, e = call(gizi, "POST", "/gizi/meals/bulk-status", obj{"ids": ids, "status": "DIANTAR"})
	check("Tandai 5 porsi DIANTAR massal", st == 200 && num(decode[obj](e.Data), "updated") == 5, msg(st, e))
	check("DB: delivered_by & delivered_at terisi", one[int64]("SELECT count(*) FROM meal_services WHERE id = ANY($1) AND delivered_by IS NOT NULL AND delivered_at IS NOT NULL", ids) == 5, "")

	st, e = call(nurse, "PATCH", fmt.Sprintf("/gizi/meals/%d", ids[0]), obj{"portion_eaten_pct": 50})
	check("Perawat catat sisa makanan 50%", st == 200 && num(decode[obj](e.Data), "portion_eaten_pct") == 50, msg(st, e))
	st, e = call(nurse, "PATCH", fmt.Sprintf("/gizi/meals/%d", ids[1]), obj{"portion_eaten_pct": 0})
	check("Porsi 0% -> status TIDAK_DIMAKAN", st == 200 && str(decode[obj](e.Data), "status") == "TIDAK_DIMAKAN", msg(st, e))
	st, e = call(gizi, "PATCH", fmt.Sprintf("/gizi/meals/%d", ids[2]), obj{"status": "DISIAPKAN"})
	check("Mundur DIANTAR -> DISIAPKAN ditolak (409)", st == 409, msg(st, e))
	st, e = call(gizi, "GET", "/gizi/patients", nil)
	save("gizi_patients", e.Data)
	check("Daftar pasien gizi menampilkan diet aktif", st == 200 && strings.Contains(string(e.Data), "LAMBUNG"), msg(st, e))
}
