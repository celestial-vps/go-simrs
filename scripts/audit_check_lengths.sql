-- Mencari nilai literal pada CHECK constraint yang lebih panjang dari panjang kolom VARCHAR-nya
-- (nilai seperti itu lolos CHECK tetapi gagal disimpan: "value too long for type character varying").
WITH c AS (
    SELECT conrelid::regclass::text AS tbl, pg_get_constraintdef(oid) AS def
    FROM pg_constraint
    WHERE contype = 'c' AND connamespace = current_schema()::regnamespace
), lits AS (
    SELECT tbl, def, (regexp_matches(def, '''([^'']+)''', 'g'))[1] AS lit FROM c
), cols AS (
    SELECT tbl, lit, (regexp_match(def, '\(+\s*"?(\w+)"?'))[1] AS col FROM lits
)
SELECT DISTINCT cols.tbl, cols.col, cols.lit, length(cols.lit) AS lit_len, ic.character_maximum_length AS col_len
FROM cols
JOIN information_schema.columns ic
  ON ic.table_schema = current_schema() AND ic.table_name = cols.tbl AND ic.column_name = cols.col
WHERE ic.character_maximum_length IS NOT NULL AND length(cols.lit) > ic.character_maximum_length
ORDER BY 1, 2, 3;
