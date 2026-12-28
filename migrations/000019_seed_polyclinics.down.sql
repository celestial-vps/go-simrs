DELETE FROM assessment_templates;
DELETE FROM polyclinics WHERE parent_id IS NOT NULL;
DELETE FROM polyclinics;
