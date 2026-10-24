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
	} {
		if got := ValuerPresent(tc.value, tc.err); got != tc.want {
			t.Errorf("ValuerPresent(%#v, %v) = %t", tc.value, tc.err, got)
		}
	}
}
