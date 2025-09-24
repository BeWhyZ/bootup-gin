package util

import (
	"fmt"
	"strings"
)

func StringifyMap(incoming map[string]interface{}) map[string]string {
	r := make(map[string]string, len(incoming))
	for k, v := range incoming {
		k = strings.TrimPrefix(k, "grpcgateway-")
		r[k] = fmt.Sprintf("%v", v)
	}

	return r
}
