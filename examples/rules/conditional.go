package rules

import "time"

type ConditionalRules struct {
	Mode               string  `json:"mode" velo:"-" validate:"-"`
	Enabled            bool    `json:"enabled" velo:"-" validate:"-"`
	RequiredIf         *string `json:"required_if" velo:"required_if=Mode 'active user' Enabled true" validate:"required_if=Mode 'active user' Enabled true"`
	RequiredUnless     *string `json:"required_unless" velo:"required_unless=Mode 'active user' Enabled true" validate:"required_unless=Mode 'active user' Enabled true"`
	RequiredWith       *string `json:"required_with" velo:"required_with=Mode Enabled" validate:"required_with=Mode Enabled"`
	RequiredWithAll    *string `json:"required_with_all" velo:"required_with_all=Mode Enabled" validate:"required_with_all=Mode Enabled"`
	RequiredWithout    *string `json:"required_without" velo:"required_without=Mode Enabled" validate:"required_without=Mode Enabled"`
	RequiredWithoutAll *string `json:"required_without_all" velo:"required_without_all=Mode Enabled" validate:"required_without_all=Mode Enabled"`
	ExcludedIf         *string `json:"excluded_if" velo:"excluded_if=Mode 'active user' Enabled true" validate:"excluded_if=Mode 'active user' Enabled true"`
	ExcludedUnless     *string `json:"excluded_unless" velo:"excluded_unless=Mode 'active user' Enabled true" validate:"excluded_unless=Mode 'active user' Enabled true"`
	ExcludedWith       *string `json:"excluded_with" velo:"excluded_with=Mode Enabled" validate:"excluded_with=Mode Enabled"`
	ExcludedWithAll    *string `json:"excluded_with_all" velo:"excluded_with_all=Mode Enabled" validate:"excluded_with_all=Mode Enabled"`
	ExcludedWithout    *string `json:"excluded_without" velo:"excluded_without=Mode" validate:"excluded_without=Mode"`
	ExcludedWithoutAll *string `json:"excluded_without_all" velo:"excluded_without_all=Mode Enabled" validate:"excluded_without_all=Mode Enabled"`
	SkipUnless         *string `json:"skip_unless" velo:"skip_unless=Mode 'active user' Enabled true" validate:"skip_unless=Mode 'active user' Enabled true"`
}

type ConditionalPath struct {
	Parent *ConditionalParent `json:"parent" velo:"-" validate:"-"`
	Value  string             `json:"value" velo:"required_if=Parent.Text 'red green',required_without=Parent.Pointer" validate:"required_if=Parent.Text 'red green',required_without=Parent.Pointer"`
}

type ConditionalParent struct {
	Text    *string
	Pointer *int
}

type ConditionalNilText struct {
	Text  *string `json:"text" velo:"-" validate:"-"`
	Value string  `json:"value" velo:"required_if=Text nil" validate:"required_if=Text nil"`
}

type ConditionalNilFlag struct {
	Flag  *bool  `json:"flag" velo:"-" validate:"-"`
	Value string `json:"value" velo:"required_if=Flag nil" validate:"required_if=Flag nil"`
}

type ConditionalValues struct {
	Duration time.Duration `json:"duration" velo:"-" validate:"-"`
	Fraction float64       `json:"fraction" velo:"-" validate:"-"`
	Flag     bool          `json:"flag" velo:"-" validate:"-"`
	Items    []int         `json:"items" velo:"-" validate:"-"`
	Pointer  *int          `json:"pointer" velo:"-" validate:"-"`
	Text     string        `json:"text" velo:"required_if=Duration 9223372036854775807 Fraction 0.5 Flag false" validate:"required_if=Duration 9223372036854775807 Fraction 0.5 Flag false"`
	Empty    string        `json:"empty" velo:"required_if=Items 0 Pointer nil" validate:"required_if=Items 0 Pointer nil"`
	Absent   string        `json:"absent" velo:"required_if=Items nil" validate:"required_if=Items nil"`
	List     []int         `json:"list" velo:"required_with=Flag" validate:"required_with=Flag"`
}

type ConditionalOrder struct {
	Mode     string   `json:"mode" velo:"-" validate:"-"`
	Before   int      `json:"before" velo:"min=1,required_if=Mode active" validate:"min=1,required_if=Mode active"`
	After    int      `json:"after" velo:"required_if=Mode active,min=1" validate:"required_if=Mode active,min=1"`
	Optional string   `json:"optional" velo:"omitempty,required_if=Mode active" validate:"omitempty,required_if=Mode active"`
	Later    string   `json:"later" velo:"skip_unless=Mode active,min=2" validate:"skip_unless=Mode active,min=2"`
	Values   []string `json:"values" velo:"dive,required_if=Mode active" validate:"dive,required_if=Mode active"`
}

type ConditionalStruct struct {
	Mode  bool                   `json:"mode" velo:"-" validate:"-"`
	Value ConditionalStructValue `json:"value" velo:"excluded_if=Mode true" validate:"excluded_if=Mode true"`
}

type ConditionalStructValue struct {
	Text    string `json:"text" velo:"-" validate:"-"`
	Pointer *int   `json:"pointer" velo:"-" validate:"-"`
}
