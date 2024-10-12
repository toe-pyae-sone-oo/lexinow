package jsonutil

import (
	"encoding/json"
	"fmt"
)

func SafeMarshal(a any) string {
	if a == nil {
		return "nil"
	}

	data, err := json.Marshal(a)
	if err != nil {
		return fmt.Sprintf("failed to marshal: %T, err: %v", a, err)
	}

	return string(data)
}
