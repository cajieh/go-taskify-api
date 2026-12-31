DELETE FROM roles WHERE name IN ('user', 'admin');
DELETE FROM permissions WHERE (resource, action) IN (
    ('profile', 'read'), ('profile', 'write'),
    ('task', 'read'), ('task', 'write'), ('task', 'delete'),
    ('user', 'read'), ('user', 'write'), ('user', 'delete')
);
