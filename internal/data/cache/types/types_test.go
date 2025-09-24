package types

import (
	"testing"
	"time"

	"example.com/platform/bootup/env/global"
)

func TestKey(t *testing.T) {
	// 设置测试用的 AppName
	global.AppName = "testapp"

	tests := []struct {
		name     string
		keys     []interface{}
		expected string
	}{
		{
			name:     "empty keys",
			keys:     []interface{}{},
			expected: "testapp",
		},
		{
			name:     "single string key",
			keys:     []interface{}{"dashboard"},
			expected: "testapp:dashboard",
		},
		{
			name:     "multiple keys",
			keys:     []interface{}{"dashboard", 12345, "user"},
			expected: "testapp:dashboard_12345_user",
		},

		{
			name:     "with different types",
			keys:     []interface{}{123, true, 45.67, time.Unix(1640995200, 0).UTC()},
			expected: "testapp:123_true_45.67_2022-01-01 00:00:00 +0000 UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Key(tt.keys...)
			if result != tt.expected {
				t.Errorf("Key(%v) = %s, want %s", tt.keys, result, tt.expected)
			}
		})
	}
}

func TestKeyWithPrefix(t *testing.T) {
	global.AppName = "testapp"

	tests := []struct {
		name     string
		prefix   string
		keys     []interface{}
		expected string
	}{
		{
			name:     "with prefix",
			prefix:   "cache",
			keys:     []interface{}{"dashboard", 123},
			expected: "testapp:cache_dashboard_123",
		},
		{
			name:     "empty prefix",
			prefix:   "",
			keys:     []interface{}{"dashboard", 123},
			expected: "testapp:dashboard_123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := KeyWithPrefix(tt.prefix, tt.keys...)
			if result != tt.expected {
				t.Errorf("KeyWithPrefix(%s, %v) = %s, want %s", tt.prefix, tt.keys, result, tt.expected)
			}
		})
	}
}

func TestKeyWithTTL(t *testing.T) {
	global.AppName = "testapp"

	result := KeyWithTTL(3600, "session", 12345)
	expected := "testapp:session_12345_ttl_3600"

	if result != expected {
		t.Errorf("KeyWithTTL(3600, session, 12345) = %s, want %s", result, expected)
	}
}

// 性能基准测试
func BenchmarkKey(b *testing.B) {
	global.AppName = "testapp"
	keys := []interface{}{"dashboard", 12345, "user", "profile", true}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Key(keys...)
	}
}

func BenchmarkKeyWithManyTypes(b *testing.B) {
	global.AppName = "testapp"
	keys := []interface{}{
		"string",
		123,
		45.67,
		true,
		time.Now(),
		[]byte("bytes"),
		map[string]string{"key": "value"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Key(keys...)
	}
}
