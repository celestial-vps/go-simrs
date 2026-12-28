-- =============================================================================
-- 000022 : Pelengkap Fase 4A (Front Office & ADT)
-- =============================================================================

-- Satu pasien hanya boleh punya satu booking aktif per poli per tanggal.
CREATE UNIQUE INDEX uq_bookings_patient_active ON bookings (patient_id, booking_date, polyclinic_id)
    WHERE patient_id IS NOT NULL AND deleted_at IS NULL AND status IN ('DIBOOKING','CHECK_IN');

-- Pemanggilan antrean berikutnya (urut prioritas lalu nomor urut).
CREATE INDEX idx_queue_tickets_next ON queue_tickets (cluster_id, queue_date, stage, polyclinic_id, priority DESC, sequence_no)
    WHERE status = 'MENUNGGU';

-- Kuota jadwal dihitung per jadwal & tanggal.
CREATE INDEX idx_bookings_schedule_date ON bookings (schedule_id, booking_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_registrations_schedule ON registrations (schedule_id, registration_at) WHERE deleted_at IS NULL;

-- Satu admisi aktif per pasien.
CREATE UNIQUE INDEX uq_admissions_patient_active ON admissions (patient_id)
    WHERE deleted_at IS NULL AND status IN ('DIRAWAT','PERSIAPAN_PULANG');

-- Satu rencana pulang per admisi.
CREATE UNIQUE INDEX uq_discharge_plans_admission ON discharge_plans (admission_id);
