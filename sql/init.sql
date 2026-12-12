-- Mini App Database Initialization
-- 数据库名: mini_app
-- 字符集: utf8mb4

CREATE DATABASE IF NOT EXISTS `mini_app`
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE `mini_app`;

-- 用户表（GORM AutoMigrate 会自动创建，此文件用于手动建库参考）
-- CREATE TABLE IF NOT EXISTS `users` (
--   `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
--   `open_id`     VARCHAR(64)  NOT NULL COMMENT '微信openid',
--   `nickname`    VARCHAR(64)  DEFAULT '' COMMENT '昵称',
--   `avatar`      VARCHAR(512) DEFAULT '' COMMENT '头像',
--   `phone`       VARCHAR(20)  DEFAULT '' COMMENT '手机号',
--   `created_at`  DATETIME     DEFAULT CURRENT_TIMESTAMP,
--   `updated_at`  DATETIME     DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
--   `deleted_at`  DATETIME     DEFAULT NULL,
--   PRIMARY KEY (`id`),
--   UNIQUE KEY `idx_open_id` (`open_id`)
-- ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';
（内容由AI生成，仅供参考）
