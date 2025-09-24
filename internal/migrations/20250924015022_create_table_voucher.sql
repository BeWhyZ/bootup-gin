-- +goose Up
-- +goose StatementBegin
CREATE TABLE `voucher`
(
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `voucher_id` varchar(64) NOT NULL COMMENT '优惠券id',
  `user_id` bigint(20) unsigned NOT NULL COMMENT '用户id',
  `order_id` bigint(20) unsigned NOT NULL COMMENT '订单id',
  `amount` bigint(20) NOT NULL COMMENT '优惠券金额',
  `status` tinyint(4) NOT NULL COMMENT '优惠券状态: 0-不可用，1: 可用， 2:已使用，3:已过期, 4: 正在使用中-已生成订单未支付',
  `valid_time_sec` bigint(20) unsigned NOT NULL COMMENT '有效期 /秒',
  `consume_at_sec` bigint(20) unsigned NOT NULL COMMENT '使用时间 /秒',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_voucher_id` (`voucher_id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE `voucher`;
-- +goose StatementEnd
