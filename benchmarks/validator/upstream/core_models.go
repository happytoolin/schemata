package upstream

// These supplemental fixtures cover core behavior beyond the imported scalar tables.
type Empty struct {
	Ignored string `json:"ignored" velo:"-" validate:"-"`
}

type RequiredValues struct {
	Text    string `json:"text" velo:"required" validate:"required"`
	Number  int    `json:"number" velo:"required" validate:"required"`
	Enabled bool   `json:"enabled" velo:"required" validate:"required"`
}

type RequiredPointers struct {
	Text    *string `json:"text" velo:"required" validate:"required"`
	Number  *int    `json:"number" velo:"required" validate:"required"`
	Enabled *bool   `json:"enabled" velo:"required" validate:"required"`
}

type IntegerBounds struct {
	Value int `json:"value" velo:"min=1,max=10" validate:"min=1,max=10"`
}

type StringBounds struct {
	Value string `json:"value" velo:"min=1,max=10" validate:"min=1,max=10"`
}

type SliceBounds struct {
	Value []int `json:"value" velo:"min=1,max=10" validate:"min=1,max=10"`
}

type ExactLength struct {
	Value string `json:"value" velo:"len=3" validate:"len=3"`
}

type RequiredSlice struct {
	Value []int `json:"value" velo:"required" validate:"required"`
}

type SiblingBounds struct {
	Other int `json:"other"`
	Value int `json:"value" velo:"gtfield=Other" validate:"gtfield=Other"`
}

type Nested struct {
	Child *RequiredPointers `json:"child" velo:"required" validate:"required"`
}

type Dive struct {
	Value []string `json:"value" velo:"required,dive,required" validate:"required,dive,required"`
}

type EveryRule struct {
	Value string `json:"value" velo:"len=3,alpha" validate:"len=3,alpha"`
}
