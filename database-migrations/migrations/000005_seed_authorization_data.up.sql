INSERT INTO roles (name) VALUES ('user'), ('admin');
INSERT INTO permissions (resource, action) VALUES
    ('profile', 'read'), ('profile', 'write'),
    ('task', 'read'), ('task', 'write'), ('task', 'delete'),
    ('user', 'read'), ('user', 'write'), ('user', 'delete');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'admin'
   OR (r.name = 'user' AND p.resource IN ('task', 'profile') AND p.action IN ('read', 'write'));

-- Migration 000001 created the administrator. Never grant admin by username.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r
    ON r.name = CASE WHEN u.id = 'bd006d41-aded-4040-9934-2ba4e909ef9a'
                     THEN 'admin' ELSE 'user' END;
