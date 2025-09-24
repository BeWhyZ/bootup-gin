package slicex

import "example.com/platform/bootup/pkg/constantx"

// EqualInt64Slices 判断两个 []int64 切片是否一模一样
func EqualInt64Slices(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// NewNextItemMap return the map of next item, the key is the current item, and the value is the next item after the current item.
func NewNextItemMap(arr []string) map[string]string {
	// 初始化结果 map
	nextMap := make(map[string]string, len(arr))

	// 遍历数组，构建 map
	for i := 0; i < len(arr)-1; i++ {
		nextMap[arr[i]] = arr[i+1]
	}

	// 最后一个元素没有下一个字符串，可以设置为空字符串或不设置
	if len(arr) > 0 {
		nextMap[arr[len(arr)-1]] = "" // 或者直接省略这行
	}

	return nextMap
}

// Unique stable
func Unique[T constantx.Comparable](s []T) []T {
	if len(s) == 0 {
		return s
	}
	// 创建一个 map 来存储唯一的元素
	uniqueMap := make(map[T]struct{})
	// 创建一个切片来存储结果
	var result []T

	// 遍历原始切片
	for _, v := range s {
		// 如果元素不在 map 中，则添加到结果切片和 map 中
		if _, exists := uniqueMap[v]; !exists {
			result = append(result, v)
			uniqueMap[v] = struct{}{}
		}
	}
	return result
}

func SliceToMap[T constantx.Comparable](s []T) map[T]struct{} {
	m := make(map[T]struct{}, len(s))
	for _, v := range s {
		m[v] = struct{}{}
	}
	return m
}
