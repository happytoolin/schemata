package rules

// Comparisons shows how comparisons apply to strings, lengths and scalar types.
// Unlike the benchmark models, it deliberately has several rules on each field.
type Comparisons struct {
	Text     string  `json:"text" velo:"len=2,gte=2,gt=1,lte=2,lt=3"`
	Values   []int   `json:"values" velo:"len=2,eq=2,ne=1,gte=2,gt=1,lte=2,lt=3,dive,gte=0"`
	Count    int     `json:"count" velo:"eq=7,ne=8"`
	Exact    int64   `json:"exact" velo:"eq=9007199254740993,ne=9007199254740992"`
	Fraction float64 `json:"fraction" velo:"len=1.5,eq=1.5,ne=2"`
	Enabled  bool    `json:"enabled" velo:"ne=false"`
	Other    string  `json:"other" velo:"nefield=Text"`
}
