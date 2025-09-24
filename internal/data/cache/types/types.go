package types

import (
	"strings"

	"github.com/spf13/cast"
	"example.com/platform/bootup/env/global"
)

type KeyFunc func(...interface{}) string

// Key 使用 cast 包构建 Redis key，支持各种类型的安全转换
func Key(keys ...interface{}) string {
	if len(keys) == 0 {
		return global.AppName
	}

	// 使用 strings.Builder 提高性能
	var builder strings.Builder
	builder.WriteString(global.AppName)
	builder.WriteString(":")

	keyParts := make([]string, 0, len(keys))
	for _, key := range keys {
		// 使用 cast 包安全转换各种类型
		str := cast.ToString(key)
		if str != "" {
			keyParts = append(keyParts, str)
		}
	}

	// 如果没有有效的 key 部分，返回默认值
	if len(keyParts) == 0 {
		panic("no valid key parts")
	} else {
		// 用下划线连接所有 key 部分
		builder.WriteString(strings.Join(keyParts, "_"))
	}

	return builder.String()
}

// KeyWithPrefix 创建带自定义前缀的 key
func KeyWithPrefix(prefix string, keys ...interface{}) string {
	if prefix == "" {
		return Key(keys...)
	}

	allKeys := make([]interface{}, 0, len(keys)+1)
	allKeys = append(allKeys, prefix)
	allKeys = append(allKeys, keys...)

	return Key(allKeys...)
}

// KeyWithTTL 创建带 TTL 信息的 key（用于调试或监控）
func KeyWithTTL(ttlSeconds int64, keys ...interface{}) string {
	allKeys := make([]interface{}, 0, len(keys)+1)
	allKeys = append(allKeys, keys...)
	allKeys = append(allKeys, "ttl", ttlSeconds)

	return Key(allKeys...)
}
