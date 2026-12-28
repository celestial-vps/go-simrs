DELETE FROM asset_categories WHERE code IN ('GEDUNG','ALKES','NONMEDIS','KENDARAAN','INVENTARIS','SOFTWARE');
DELETE FROM auto_journal_rule_lines;
DELETE FROM auto_journal_rules;
DELETE FROM bank_accounts WHERE code IN ('KAS-BESAR','KAS-KECIL','KAS-KASIR','KAS-KANTIN','KAS-PARKIR','BANK-OPS','BANK-KELUAR','BANK-PNP');
DELETE FROM fiscal_periods WHERE fiscal_year IN (2026, 2027);
DELETE FROM cost_centers WHERE code LIKE 'CC-%';
UPDATE coa_accounts SET parent_id = NULL;
DELETE FROM coa_accounts;
