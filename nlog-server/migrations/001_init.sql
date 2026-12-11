-- 001_init.sql —— nlog v0.1 初始化（与 PRD 5.2 一致；export_tasks 较 PRD 增加 completed_count 进度字段）

CREATE TABLE IF NOT EXISTS `users` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '用户ID',
  `nickname`        VARCHAR(50)      NOT NULL                      COMMENT '昵称',
  `email`           VARCHAR(255)     NOT NULL                      COMMENT '邮箱',
  `password_hash`   VARCHAR(255)     NOT NULL                      COMMENT 'bcrypt密码哈希',
  `avatar_url`      VARCHAR(500)     DEFAULT ''                    COMMENT '头像URL',
  `status`          TINYINT          NOT NULL DEFAULT 1            COMMENT '状态:1正常 2禁用',
  `last_login_at`   DATETIME         DEFAULT NULL                  COMMENT '最后登录时间',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`      DATETIME         DEFAULT NULL                  COMMENT '软删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_status_created` (`status`, `created_at`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

CREATE TABLE IF NOT EXISTS `notebooks` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '目录ID',
  `user_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '所属用户ID',
  `parent_id`       BIGINT UNSIGNED  NOT NULL DEFAULT 0            COMMENT '父目录ID，0表示根级目录',
  `name`            VARCHAR(50)      NOT NULL                      COMMENT '目录名称',
  `sort_order`      INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '排序权重，越小越靠前',
  `note_count`      INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '该目录下的笔记数量（冗余计数）',
  `status`          TINYINT          NOT NULL DEFAULT 1            COMMENT '状态:1正常 2回收站',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`      DATETIME         DEFAULT NULL                  COMMENT '移入回收站时间(NULL=未删除)',
  PRIMARY KEY (`id`),
  KEY `idx_user_parent_status` (`user_id`, `parent_id`, `status`),
  KEY `idx_user_name` (`user_id`, `name`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='笔记目录表';

CREATE TABLE IF NOT EXISTS `notes` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '笔记ID',
  `user_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '所属用户ID',
  `notebook_id`     BIGINT UNSIGNED  NOT NULL DEFAULT 0            COMMENT '所属目录ID，0表示未分类',
  `title`           VARCHAR(200)     NOT NULL DEFAULT ''           COMMENT '笔记标题',
  `content`         TEXT             NOT NULL                      COMMENT '笔记内容(Markdown)',
  `content_html`    MEDIUMTEXT       NOT NULL                      COMMENT '渲染后的HTML(缓存)',
  `summary`         VARCHAR(200)     DEFAULT ''                    COMMENT '内容摘要(前100字符)',
  `is_knowledge`    TINYINT          NOT NULL DEFAULT 0            COMMENT '是否启用为知识库:0否 1是',
  `index_status`    VARCHAR(20)      NOT NULL DEFAULT 'idle'       COMMENT '索引状态:idle/indexing/done/failed',
  `chunk_count`     INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '分块数量',
  `status`          TINYINT          NOT NULL DEFAULT 1            COMMENT '状态:1正常 2回收站',
  `version`         INT UNSIGNED     NOT NULL DEFAULT 1            COMMENT '乐观锁版本号',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`      DATETIME         DEFAULT NULL                  COMMENT '移入回收站时间(NULL=未删除)',
  PRIMARY KEY (`id`),
  KEY `idx_user_notebook_status_updated` (`user_id`, `notebook_id`, `status`, `updated_at`),
  KEY `idx_user_knowledge` (`user_id`, `is_knowledge`, `index_status`),
  KEY `idx_user_title` (`user_id`, `title`),
  KEY `idx_deleted_at` (`deleted_at`),
  FULLTEXT KEY `ft_title_content` (`title`, `content`) WITH PARSER ngram
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='笔记表';

CREATE TABLE IF NOT EXISTS `note_chunks` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '分块ID',
  `note_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '所属笔记ID',
  `user_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '所属用户ID',
  `chunk_index`     INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '分块序号',
  `content`         TEXT             NOT NULL                      COMMENT '分块文本内容',
  `token_count`     INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT 'Token数量',
  `vector_id`       VARCHAR(128)     NOT NULL DEFAULT ''           COMMENT '向量库中的向量ID',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_note_id` (`note_id`),
  KEY `idx_user_id` (`user_id`),
  UNIQUE KEY `uk_vector_id` (`vector_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='笔记分块表（知识库向量索引映射，v0.1 未启用）';

CREATE TABLE IF NOT EXISTS `refresh_tokens` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '记录ID',
  `user_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '用户ID',
  `token_id`        VARCHAR(64)      NOT NULL                      COMMENT 'Token唯一标识',
  `token_hash`      VARCHAR(255)     NOT NULL                      COMMENT 'refresh_token哈希(SHA-256)',
  `device_info`     VARCHAR(255)     DEFAULT ''                    COMMENT '设备信息',
  `expires_at`      DATETIME         NOT NULL                      COMMENT '过期时间',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_token_id` (`token_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='刷新令牌表';

CREATE TABLE IF NOT EXISTS `export_tasks` (
  `id`              BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT       COMMENT '任务ID',
  `task_no`         VARCHAR(64)      NOT NULL                      COMMENT '任务唯一编号(UUID)',
  `user_id`         BIGINT UNSIGNED  NOT NULL                      COMMENT '所属用户ID',
  `scope`           VARCHAR(20)      NOT NULL                      COMMENT '导出范围:selected/notebook/all',
  `format`          VARCHAR(10)      NOT NULL                      COMMENT '导出格式:md/html/json',
  `notebook_id`     BIGINT UNSIGNED  NOT NULL DEFAULT 0            COMMENT '范围对应目录ID(scope=notebook时有效)',
  `note_ids`        TEXT             DEFAULT NULL                  COMMENT '选中笔记ID列表(JSON数组,scope=selected时有效)',
  `total_count`     INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '待导出笔记总数',
  `completed_count` INT UNSIGNED     NOT NULL DEFAULT 0            COMMENT '已处理笔记数（进度展示，较PRD新增字段）',
  `status`          VARCHAR(20)      NOT NULL DEFAULT 'pending'    COMMENT '状态:pending/processing/done/failed',
  `file_name`       VARCHAR(255)     DEFAULT ''                    COMMENT '导出文件名',
  `file_path`       VARCHAR(500)     DEFAULT ''                    COMMENT '导出文件存储路径',
  `file_size`       BIGINT UNSIGNED  NOT NULL DEFAULT 0            COMMENT '文件大小(字节)',
  `error_msg`       VARCHAR(500)     DEFAULT ''                    COMMENT '失败原因',
  `expires_at`      DATETIME         DEFAULT NULL                  COMMENT '下载链接过期时间',
  `created_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`      DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_no` (`task_no`),
  KEY `idx_user_created` (`user_id`, `created_at`),
  KEY `idx_status` (`status`),
  KEY `idx_expires_at` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='笔记导出任务表';
