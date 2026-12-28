-- Kembalikan fungsi izin praktik ke versi 000004
CREATE OR REPLACE FUNCTION fn_employee_can_practice(p_employee_id BIGINT, p_date DATE DEFAULT CURRENT_DATE)
RETURNS BOOLEAN AS $$
    SELECT
        EXISTS (SELECT 1 FROM employee_credentials c
                WHERE c.employee_id = p_employee_id AND c.credential_type = 'STR' AND c.deleted_at IS NULL
                  AND c.status = 'AKTIF' AND (c.expiry_date IS NULL OR c.expiry_date >= p_date))
        AND
        EXISTS (SELECT 1 FROM employee_credentials c
                WHERE c.employee_id = p_employee_id AND c.credential_type IN ('SIP','SIK','SIPA') AND c.deleted_at IS NULL
                  AND c.status = 'AKTIF' AND (c.expiry_date IS NULL OR c.expiry_date >= p_date));
$$ LANGUAGE sql STABLE;

DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE module = 'departemen');
DELETE FROM permissions WHERE module = 'departemen';
ALTER TABLE prescription_compounds DROP COLUMN IF EXISTS recipe_id;
DROP TABLE IF EXISTS compounding_recipe_items CASCADE;
DROP TABLE IF EXISTS compounding_recipes CASCADE;
ALTER TABLE polyclinics DROP COLUMN IF EXISTS department_id;
ALTER TABLE employees DROP COLUMN IF EXISTS department_id;
DROP TABLE IF EXISTS departments CASCADE;
