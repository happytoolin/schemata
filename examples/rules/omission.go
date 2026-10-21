package rules

import "time"

type OmitEmpty struct {
	Text     string          `json:"text" velo:"omitempty,min=2"`
	Number   int             `json:"number" velo:"omitempty,min=2"`
	Flag     bool            `json:"flag" velo:"omitempty,eq=true"`
	Duration time.Duration   `json:"duration" velo:"omitempty,min=2ns"`
	Pointer  *int            `json:"pointer" velo:"omitempty,required,min=2"`
	Values   []int           `json:"values" velo:"omitempty,required,dive,min=2"`
	Nested   *OmissionNested `json:"nested" velo:"omitempty,required"`
}

type OmitZero struct {
	Text     string  `json:"text" velo:"omitzero,min=2"`
	Number   int     `json:"number" velo:"omitzero,min=2"`
	Fraction float64 `json:"fraction" velo:"omitzero,gt=1"`
	Pointer  *int    `json:"pointer" velo:"omitzero,required,min=2"`
	Values   []int   `json:"values" velo:"omitzero,required,dive,min=2"`
}

type OmitNil struct {
	Number  int             `json:"number" velo:"omitnil,min=2"`
	Pointer *int            `json:"pointer" velo:"omitnil,required,min=2"`
	Values  []int           `json:"values" velo:"omitnil,required,dive,min=2"`
	Nested  *OmissionNested `json:"nested" velo:"omitnil,required"`
}

type OmissionOrder struct {
	Required int      `json:"required" velo:"required,omitempty,min=2"`
	Bound    int      `json:"bound" velo:"min=1,omitzero,gt=2"`
	Pointer  *int     `json:"pointer" velo:"required,omitnil,min=2"`
	Values   []string `json:"values" velo:"dive,omitempty,min=2"`
}

type OmissionNested struct {
	Name string `json:"name" velo:"required"`
}
