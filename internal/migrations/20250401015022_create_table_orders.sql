-- +goose Up
-- +goose StatementBegin
CREATE TABLE `orders`
(
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `order_number` varchar(64) NOT NULL COMMENT '订单号',
  `user_id` bigint(20) NOT NULL COMMENT '用户id',
  `item_ids` varchar(255) NOT NULL COMMENT '项目id列表, 无意义仅作demo使用',
  `amount` bigint(20) NOT NULL COMMENT '订单金额',
  `voucher_id` bigint(20) unsigned NOT NULL COMMENT '优惠券id',
  `voucher_amount` bigint(20) NOT NULL COMMENT '优惠券金额',
  `pay_amount` bigint(20) NOT NULL COMMENT '支付金额',
  `status` varchar(255) NOT NULL COMMENT '订单状态',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_number` (`order_number`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE `orders`;
-- +goose StatementEnd
