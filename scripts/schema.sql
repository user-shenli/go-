-- 任务调度平台数据库表结构

CREATE DATABASE IF NOT EXISTS task_scheduler DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE task_scheduler;

-- 任务表
CREATE TABLE IF NOT EXISTS `tasks` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '任务ID',
    `task_id` VARCHAR(64) UNIQUE NOT NULL COMMENT '任务唯一标识',
    `name` VARCHAR(255) NOT NULL COMMENT '任务名称',
    `type` VARCHAR(32) NOT NULL COMMENT '任务类型: cron, delay, immediate',
    `cron_expr` VARCHAR(128) DEFAULT NULL COMMENT 'Cron表达式',
    `delay_seconds` INT DEFAULT 0 COMMENT '延时秒数',
    `params` TEXT COMMENT '任务参数(JSON)',
    `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT '任务状态: pending, running, paused, completed, failed',
    `retry_count` INT DEFAULT 0 COMMENT '当前重试次数',
    `max_retry` INT DEFAULT 3 COMMENT '最大重试次数',
    `priority` INT DEFAULT 0 COMMENT '优先级',
    `timeout` INT DEFAULT 300 COMMENT '超时时间(秒)',
    `executed_node` VARCHAR(128) DEFAULT NULL COMMENT '执行节点',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `next_run_time` TIMESTAMP NULL COMMENT '下次执行时间',
    INDEX idx_status (`status`),
    INDEX idx_type (`type`),
    INDEX idx_next_run_time (`next_run_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务表';

-- 任务执行日志表
CREATE TABLE IF NOT EXISTS `task_logs` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '日志ID',
    `task_id` VARCHAR(64) NOT NULL COMMENT '任务ID',
    `execution_id` VARCHAR(64) NOT NULL COMMENT '执行ID',
    `node_id` VARCHAR(128) NOT NULL COMMENT '执行节点',
    `status` VARCHAR(32) NOT NULL COMMENT '执行状态: success, failed, timeout',
    `start_time` TIMESTAMP NULL COMMENT '开始时间',
    `end_time` TIMESTAMP NULL COMMENT '结束时间',
    `duration_ms` BIGINT DEFAULT 0 COMMENT '执行耗时(毫秒)',
    `error_msg` TEXT COMMENT '错误信息',
    `retry_count` INT DEFAULT 0 COMMENT '重试次数',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_task_id (`task_id`),
    INDEX idx_execution_id (`execution_id`),
    INDEX idx_status (`status`),
    INDEX idx_created_at (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务执行日志表';

-- DAG 任务依赖关系表
CREATE TABLE IF NOT EXISTS `task_dependencies` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT 'ID',
    `parent_task_id` VARCHAR(64) NOT NULL COMMENT '父任务ID',
    `child_task_id` VARCHAR(64) NOT NULL COMMENT '子任务ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_dependency (`parent_task_id`, `child_task_id`),
    INDEX idx_parent (`parent_task_id`),
    INDEX idx_child (`child_task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务依赖关系表';

-- 死信队列表
CREATE TABLE IF NOT EXISTS `dead_letter_queue` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT 'ID',
    `task_id` VARCHAR(64) NOT NULL COMMENT '任务ID',
    `execution_id` VARCHAR(64) NOT NULL COMMENT '执行ID',
    `error_msg` TEXT COMMENT '失败原因',
    `retry_count` INT DEFAULT 0 COMMENT '已重试次数',
    `task_data` TEXT COMMENT '任务数据(JSON)',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_task_id (`task_id`),
    INDEX idx_created_at (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='死信队列表';

-- 节点心跳表
CREATE TABLE IF NOT EXISTS `node_heartbeat` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT 'ID',
    `node_id` VARCHAR(128) UNIQUE NOT NULL COMMENT '节点ID',
    `ip` VARCHAR(64) NOT NULL COMMENT '节点IP',
    `status` VARCHAR(32) NOT NULL DEFAULT 'active' COMMENT '节点状态: active, inactive',
    `is_leader` TINYINT(1) DEFAULT 0 COMMENT '是否为Leader节点',
    `last_heartbeat` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后心跳时间',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_status (`status`),
    INDEX idx_last_heartbeat (`last_heartbeat`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='节点心跳表';
