BEGIN;
CREATE TABLE roles (name text PRIMARY KEY);
CREATE TABLE permissions (code text PRIMARY KEY);
CREATE TABLE role_permissions (
 role text REFERENCES roles, permission text REFERENCES permissions,
 PRIMARY KEY(role,permission)
);
CREATE TABLE user_roles (
 user_id uuid REFERENCES users, role text REFERENCES roles,
 PRIMARY KEY(user_id,role)
);
INSERT INTO roles VALUES ('setter'),('reviewer'),('integrity_reviewer'),('coordinator'),('super_admin'),('prize_approver');
INSERT INTO permissions VALUES ('problem.author'),('problem.review'),('integrity.review'),('event.manage'),
 ('role.manage'),('audit.read'),('conflict.read'),('prize.approve');
INSERT INTO role_permissions VALUES
 ('setter','problem.author'),('reviewer','problem.review'),('integrity_reviewer','integrity.review'),
 ('coordinator','event.manage'),('coordinator','conflict.read'),('super_admin','role.manage'),
 ('super_admin','audit.read'),('prize_approver','conflict.read'),('prize_approver','prize.approve');
COMMIT;
