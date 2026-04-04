-- 创建数据库（如需要）
-- CREATE DATABASE IF NOT EXISTS jhi CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- USE jhi;

-- 用户表
CREATE TABLE IF NOT EXISTS `user` (
                                      `id`            BIGINT UNSIGNED     PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',

                                      `created_time`  BIGINT              NOT NULL DEFAULT 0 COMMENT '创建时间(毫秒时间戳)',
                                      `updated_time`  BIGINT              NOT NULL DEFAULT 0 COMMENT '更新时间(毫秒时间戳)',

                                      `username`      VARCHAR(255)        NOT NULL COMMENT '用户名',
    `password`      VARCHAR(255)        NOT NULL COMMENT '密码',
    `email`         VARCHAR(255)        DEFAULT NULL COMMENT '邮箱',
    `phone`         VARCHAR(20)         DEFAULT NULL COMMENT '手机号',
    `role`          TINYINT             NOT NULL DEFAULT 0 COMMENT '权限等级: 0-普通用户 1-管理员',

    `avatar`        VARCHAR(255)        DEFAULT NULL COMMENT '头像URL',
    `bio`           VARCHAR(500)        DEFAULT NULL COMMENT '个人简介',

    `client_ip`     VARCHAR(50)         DEFAULT NULL COMMENT '客户端IP',
    `client_port`   VARCHAR(20)         DEFAULT NULL COMMENT '客户端端口',
    `device_info`   VARCHAR(255)        DEFAULT NULL COMMENT '设备信息',
    `login_time`    BIGINT              DEFAULT NULL COMMENT '登录时间(毫秒时间戳)',
    `heartbeat_time` BIGINT             DEFAULT NULL COMMENT '心跳时间(毫秒时间戳)',
    `login_out_time` BIGINT             DEFAULT NULL COMMENT '登出时间(毫秒时间戳)',
    `is_logout`     TINYINT(1)          NOT NULL DEFAULT 0 COMMENT '是否登出: 0-在线 1-已登出',

    UNIQUE KEY `uk_username` (`username`),
    UNIQUE KEY `uk_email` (`email`),
    KEY `idx_phone` (`phone`),
    KEY `idx_role` (`role`),
    KEY `idx_created_time` (`created_time`)

    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';