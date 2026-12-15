-- 002_api_tokens.sql —— 用户级 API Token（MCP 鉴权用）
-- 明文 token 仅创建时返回一次（nlog_ + 32字节hex随机），库中只存 sha256 hex（64字符）。

CREATE TABLE IF NOT EXISTS `api_tokens` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT            COMMENT '令牌ID',
  `user_id`      BIGINT UNSIGNED NOT NULL                           COMMENT '所属用户ID',
  `name`         VARCHAR(64)     NOT NULL                           COMMENT '令牌名称',
  `token_hash`   CHAR(64)        NOT NULL UNIQUE                    COMMENT '明文token的sha256 hex',
  `expires_at`   DATETIME        NOT NULL                           COMMENT '过期时间',
  `last_used_at` DATETIME        DEFAULT NULL                       COMMENT '最后使用时间',
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_api_tokens_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='API令牌表';
