package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"example.com/platform/bootup/pkg/constantx"
	"example.com/platform/bootup/util/slicex"
)

// 泛型切片类型，实现 driver.Valuer 和 sql.Scanner
type Slice[T constantx.Comparable] []T

func (s Slice[T]) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	return json.Marshal(slicex.Unique(s))
}

func (s *Slice[T]) Scan(value interface{}) error {
	if value == nil {
		*s = []T{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, s)
}
