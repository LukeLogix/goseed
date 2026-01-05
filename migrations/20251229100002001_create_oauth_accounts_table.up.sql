-- OAuth 第三方登录账号表
CREATE TABLE IF NOT EXISTS oauth_accounts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    -- 关联用户
    user_id BIGINT UNSIGNED NOT NULL COMMENT '关联的用户ID',

    -- OAuth 提供商信息
    provider VARCHAR(20) NOT NULL COMMENT '提供商: google, facebook, x, apple, github, line, wechat',
    provider_user_id VARCHAR(255) NOT NULL COMMENT '提供商用户唯一ID',

    -- OAuth 凭证
    access_token TEXT NULL COMMENT 'Access Token',
    refresh_token TEXT NULL COMMENT 'Refresh Token',
    token_expires_at TIMESTAMP NULL COMMENT 'Token 过期时间',

    -- 从提供商获取的用户信息
    provider_email VARCHAR(255) NULL COMMENT '提供商返回的邮箱',
    provider_name VARCHAR(255) NULL COMMENT '提供商返回的名称',
    provider_avatar VARCHAR(500) NULL COMMENT '提供商返回的头像',
    provider_data JSON NULL COMMENT '提供商返回的原始数据',

    -- 时间戳
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 唯一约束：同一提供商的用户ID只能绑定一次
    UNIQUE KEY uk_provider_user (provider, provider_user_id),

    -- 外键约束
    CONSTRAINT fk_oauth_accounts_user_id
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    -- 索引
    INDEX idx_oauth_accounts_user_id (user_id),
    INDEX idx_oauth_accounts_provider (provider),
    INDEX idx_oauth_accounts_token_expires (token_expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='OAuth第三方登录账号表';
