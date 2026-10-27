package velo

import "time"

// ValuerPresent reports whether the result of a database/sql/driver Valuer
// is present. It takes the two results of Value. An error, nil, and the zero
// value of a basic type or time.Time are absent, as go-playground's required
// checks the result of a registered ValidateValuerType function. A value of
// another type is present.
func ValuerPresent(value any, err error) bool {
	if err != nil {
		return false
	}
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case []byte:
		// go-playground checks a slice only for nil.
		return v != nil
	case bool:
		return v
	case int64:
		return v != 0
	case float64:
		return v != 0
	case time.Time:
		// go-playground checks every field of the struct, as == does.
		return v != (time.Time{}) //nolint:revive // Equal would ignore the location.
	case int:
		return v != 0
	case int8:
		return v != 0
	case int16:
		return v != 0
	case int32:
		return v != 0
	case uint:
		return v != 0
	case uint8:
		return v != 0
	case uint16:
		return v != 0
	case uint32:
		return v != 0
	case uint64:
		return v != 0
	case float32:
		return v != 0
	}
	return true
}
