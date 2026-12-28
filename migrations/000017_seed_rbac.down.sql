DELETE FROM users WHERE username = 'superadmin';
DELETE FROM menus;
DELETE FROM role_permissions;
DELETE FROM permissions;
DELETE FROM roles WHERE is_system = TRUE;
