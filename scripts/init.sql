CREATE DATABASE IF NOT EXISTS web_demo DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE web_demo;

-- 初始角色
INSERT INTO roles (name, description, permissions, created_at, updated_at) VALUES
('admin', '超级管理员', '[{"resource":"*","action":"*"}]', NOW(), NOW()),
('user', '普通用户', '[{"resource":"/api/v1/users","action":"GET"}]', NOW(), NOW());

-- 初始管理员 密码: admin123 (bcrypt hash)
INSERT INTO users (username, password, nickname, role_id, status, created_at, updated_at) VALUES
('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '管理员', 1, 1, NOW(), NOW());
