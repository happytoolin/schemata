package rules

import "time"

type DurationWindow struct {
	Value time.Duration `json:"value" velo:"min=500ms,max=1500ms" validate:"min=500ms,max=1500ms"`
}

type DurationExact struct {
	Value time.Duration `json:"value" velo:"eq=9223372036854775807" validate:"eq=9223372036854775807"`
}

type DurationSequence struct {
	Start  *time.Duration  `json:"start" velo:"required" validate:"required"`
	End    *time.Duration  `json:"end" velo:"required,gtefield=Start" validate:"required,gtefield=Start"`
	Values []time.Duration `json:"values" velo:"min=1,unique,dive,gte=0" validate:"min=1,unique,dive,gte=0"`
}
