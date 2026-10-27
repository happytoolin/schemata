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

// TreeNode is recursive through a pointer, a slice, and another struct.
type TreeNode struct {
	Name     string     `json:"name" velo:"required,max=5" validate:"required,max=5"`
	Next     *TreeNode  `json:"next"`
	Children []TreeNode `json:"children" velo:"dive" validate:"dive"`
	Owner    *TreeOwner `json:"owner"`
}

type TreeOwner struct {
	ID   int       `json:"id" velo:"min=1" validate:"min=1"`
	Root *TreeNode `json:"root"`
}

type PointerCollections struct {
	Tags   *[]string       `json:"tags" velo:"required,min=1,dive,max=3" validate:"required,min=1,dive,max=3"`
	Scores *map[string]int `json:"scores" velo:"omitempty,min=1,dive,min=1" validate:"omitempty,min=1,dive,min=1"`
	Grid   *[2]int         `json:"grid" velo:"omitempty,dive,max=9" validate:"omitempty,dive,max=9"`
}

// AnyValues holds any values with presence rules.
type AnyValues struct {
	Mode    string         `json:"mode"`
	Payload any            `json:"payload" velo:"required" validate:"required"`
	Retry   any            `json:"retry" velo:"required_if=Mode retry" validate:"required_if=Mode retry"`
	Unset   any            `json:"unset" velo:"isdefault" validate:"isdefault"`
	Note    any            `json:"note" velo:"omitempty,excluded_with=Mode" validate:"omitempty,excluded_with=Mode"`
	Tags    []any          `json:"tags" velo:"unique,dive,required" validate:"unique,dive,required"`
	Labels  map[string]any `json:"labels" velo:"omitempty,unique,dive,required" validate:"omitempty,unique,dive,required"`
	Pair    [2]any         `json:"pair" velo:"required" validate:"required"`
}
