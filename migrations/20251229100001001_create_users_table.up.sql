-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    -- 基本信息
    username VARCHAR(50) NULL UNIQUE COMMENT '用户名（可选）',
    email VARCHAR(255) NULL UNIQUE COMMENT '邮箱（可选，OAuth用户可能没有）',
    email_verified_at TIMESTAMP NULL COMMENT '邮箱验证时间',
    password_hash VARCHAR(255) NULL COMMENT '密码哈希（OAuth用户可能没有）',

    -- 用户资料
    display_name VARCHAR(100) NULL COMMENT '显示名称',
    avatar_url VARCHAR(500) NULL COMMENT '头像URL',

    -- 状态
    status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=正常, 2=待验证',

    -- 时间戳
    last_login_at TIMESTAMP NULL COMMENT '最后登录时间',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL COMMENT '软删除时间',

    -- 索引
    INDEX idx_users_email (email),
    INDEX idx_users_status (status),
    INDEX idx_users_created_at (created_at),
    INDEX idx_users_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';
