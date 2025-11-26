package converter

import (
	"fmt"
	"strconv"
)

// StringToInt64 将string转换为int64
func StringToInt64(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty string")
	}
	return strconv.ParseInt(s, 10, 64)
}

func StringToInt64AllowEmpty(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

// Int64ToString 将int64转换为string
func Int64ToString(i int64) string {
	return strconv.FormatInt(i, 10)
}

// StringPtrToInt64Ptr 将*string转换为*int64
func StringPtrToInt64Ptr(s *string) (*int64, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	i, err := StringToInt64(*s)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// Int64PtrToStringPtr 将*int64转换为*string
func Int64PtrToStringPtr(i *int64) *string {
	if i == nil {
		return nil
	}
	s := Int64ToString(*i)
	return &s
}
