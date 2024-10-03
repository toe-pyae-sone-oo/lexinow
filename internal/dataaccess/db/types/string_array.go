package types

import (
	"context"
	"errors"
	"gorm.io/gorm/schema"
	"reflect"
	"strings"
)

var (
	_ schema.SerializerInterface = (*StringArray)(nil)
)

type StringArray []string

func (s *StringArray) Scan(_ context.Context, _ *schema.Field, _ reflect.Value, dbValue interface{}) error {
	arr := make([]string, 0)

	if dbValue == nil {
		return nil
	}

	var srcInStr string
	switch v := dbValue.(type) {
	case string:
		srcInStr = v

	case []byte:
		srcInStr = string(v)

	default:
		return errors.New("unexpected type")
	}

	for _, e := range strings.Split(srcInStr, ",") {
		e = strings.TrimSpace(e)
		arr = append(arr, e)
	}

	*s = arr
	return nil
}

// Value function is intentionally define as StringArray (without pointer *StringArray).
// Otherwise, gorm does not work.
func (s StringArray) Value(_ context.Context, _ *schema.Field, _ reflect.Value, _ interface{}) (interface{}, error) {
	if s == nil {
		return "", nil
	}

	return strings.Join(s, ","), nil
}
