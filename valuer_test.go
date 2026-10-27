package velo

import (
	"errors"
	"testing"
	"time"
)

func TestValuerPresent(t *testing.T) {
	type named string
	for _, tc := range []struct {
		value any
		err   error
		want  bool
	}{
		{nil, nil, false}, {"", nil, false}, {"a", nil, true}, {"a", errors.New("x"), false},
		{[]byte(nil), nil, false}, {[]byte{}, nil, true}, {false, nil, false}, {true, nil, true},
		{int64(0), nil, false}, {int64(-1), nil, true}, {0.0, nil, false}, {0.5, nil, true},
		{time.Time{}, nil, false}, {time.Unix(0, 0), nil, true}, {0, nil, false}, {uint8(1), nil, true},
		{float32(0), nil, false}, {named(""), nil, true},
		{int8(0), nil, false}, {int8(1), nil, true}, {int16(0), nil, false}, {int16(1), nil, true},
		{int32(0), nil, false}, {int32(1), nil, true}, {uint(0), nil, false}, {uint(1), nil, true},
		{uint16(0), nil, false}, {uint16(1), nil, true}, {uint32(0), nil, false}, {uint32(1), nil, true},
		{uint64(0), nil, false}, {uint64(1), nil, true}, {int(1), nil, true}, {uint8(0), nil, false},
		{float32(0.5), nil, true}, {int64(0), errors.New("x"), false},
	} {
		if got := ValuerPresent(tc.value, tc.err); got != tc.want {
			t.Errorf("ValuerPresent(%#v, %v) = %t", tc.value, tc.err, got)
		}
	}
}
