package rules

import "time"

type MapEntries struct {
	Values map[string]string `json:"values" velo:"dive,keys,min=1,endkeys,required" validate:"dive,keys,min=1,endkeys,required"`
	Tail   string            `json:"tail" velo:"required" validate:"required"`
}

type MapBounds struct {
	Values map[string]int `json:"values" velo:"required,min=2,max=3" validate:"required,min=2,max=3"`
	Equal  map[int]string `json:"equal" velo:"eq=2,ne=1" validate:"eq=2,ne=1"`
}

type MapOmission struct {
	Empty map[string]int `json:"empty" velo:"omitempty,min=2" validate:"omitempty,min=2"`
	Zero  map[string]int `json:"zero" velo:"omitzero,min=2" validate:"omitzero,min=2"`
	Nil   map[string]int `json:"nil" velo:"omitnil,min=2" validate:"omitnil,min=2"`
}

type MapConditional struct {
	Mode string         `json:"mode" velo:"-" validate:"-"`
	Data map[string]any `json:"data" velo:"required_if=Mode active" validate:"required_if=Mode active"`
	Text string         `json:"text" velo:"required_if=Data nil" validate:"required_if=Data nil"`
}

type MapChild struct {
	Name string `json:"name" velo:"required" validate:"required"`
}

type MapStructValues struct {
	Values map[string]*MapChild `json:"values" velo:"dive,keys,max=3,endkeys" validate:"dive,keys,max=3,endkeys"`
}

type MapNestedValues struct {
	Values map[string]map[int][]*MapChild `json:"values" velo:"dive,dive,dive,required" validate:"dive,dive,dive,required"`
}

type MapBoolKeys struct {
	Values map[bool]int `json:"values" velo:"dive,min=1" validate:"dive,min=1"`
}

type MapUnique struct {
	Values   map[string]float64 `json:"values" velo:"unique" validate:"unique"`
	Pointers map[int]*int       `json:"pointers" velo:"unique" validate:"unique"`
}

type MapEntryRules struct {
	Scalars  map[string]string    `json:"scalars" velo:"dive,keys,max=1,endkeys,min=2,max=3"`
	Pointers map[string]*MapChild `json:"pointers" velo:"dive,keys,max=1,endkeys,required"`
	Slices   map[string][]int     `json:"slices" velo:"dive,keys,max=1,endkeys,min=1,dive,min=1"`
}

type MapFixedKeys struct {
	Text     map[string]string     `json:"text" velo:"dive,keys,eq=a/~,endkeys,eq=ok"`
	Integer  map[int]int           `json:"integer" velo:"dive,keys,eq=-1,endkeys,eq=1"`
	Long     map[int64]int         `json:"long" velo:"dive,keys,eq=-1,endkeys,eq=1"`
	Duration map[time.Duration]int `json:"duration" velo:"dive,keys,eq=1s,endkeys,eq=1"`
	Boolean  map[bool]int          `json:"boolean" velo:"dive,keys,eq=false,endkeys,eq=1"`
	KeyOnly  map[string]int        `json:"key_only" velo:"dive,keys,eq=x,endkeys"`
	Nested   map[string]*MapChild  `json:"nested" velo:"dive,keys,eq=k,endkeys,required"`
}

type MapFixedKeyOnly struct {
	Slices map[string][]int      `json:"slices" velo:"dive,keys,eq=x,endkeys"`
	Maps   map[bool]map[int]int  `json:"maps" velo:"dive,keys,eq=false,endkeys"`
	Any    map[time.Duration]any `json:"any" velo:"dive,keys,eq=1s,endkeys"`
	Child  map[string]MapChild   `json:"child" velo:"dive,keys,eq=k,endkeys"`
}

// MapKey is a named key type. Its VeloTag rules apply to each key after dive.
type MapKey string

func (MapKey) VeloTag() string { return "lowercase" }

type MapFlag bool

// MapWide is too large for the entry iterator, so AppendIssues sorts the keys
// in the generated code.
type MapWide struct {
	Name string `json:"name" velo:"required" validate:"required"`
	Note string `json:"note"`
	Tag  string `json:"tag"`
}

// MapNamedKeys has named and sized keys. The validate tags hold the rules of
// the MapKey type.
type MapNamedKeys struct {
	Names    map[MapKey]string   `json:"names" velo:"dive,keys,len=2,endkeys,required" validate:"dive,keys,len=2,lowercase,endkeys,required"`
	Wide     map[MapKey]MapWide  `json:"wide" velo:"dive" validate:"dive,keys,lowercase,endkeys"`
	Small    map[int8]int        `json:"small" velo:"dive,keys,min=0,endkeys,min=1" validate:"dive,keys,min=0,endkeys,min=1"`
	Unsigned map[uint64]string   `json:"unsigned" velo:"dive,required" validate:"dive,required"`
	Ports    map[uint16]MapWide  `json:"ports" velo:"dive,keys,min=80,endkeys" validate:"dive,keys,min=80,endkeys"`
	Flags    map[MapFlag]int     `json:"flags" velo:"dive,min=1" validate:"dive,min=1"`
	Switches map[MapFlag]MapWide `json:"switches" velo:"dive" validate:"dive"`
}
