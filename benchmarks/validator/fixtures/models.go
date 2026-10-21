// Package fixtures holds benchmark models copied from upstream captures.
// The importer renumbers captured models when coverage changes, so the
// benchmarks use these fixed copies.
package fixtures

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type KeyOnlyMap struct {
	Value map[int]int `json:"value" velo:"gt=0,dive,keys,eq=3,endkeys"`
}

type KeyedMaps struct {
	Test1 map[string]string `json:"test1" velo:"gt=0,dive,keys,eq=testkey,endkeys,eq=testval"`
	Test2 map[int]int       `json:"test2" velo:"gt=0,dive,keys,eq=3,endkeys,eq=4"`
	Test3 map[int]int       `json:"test3" velo:"gt=0,dive,keys,eq=3,endkeys"`
}

type Item struct {
	Name string `json:"Name" velo:"required"`
}

type ItemGrid struct {
	Value [][]*Item `json:"value" velo:"gt=0,dive,dive,required"`
}

type ItemErrors struct {
	Errs [][]*Item `json:"Errs" velo:"gt=0,dive,dive,required"`
}

type Code struct {
	Code string `json:"Code" velo:"len=3"`
}

type CodeItems struct {
	Items map[string]Code `json:"Items" velo:"dive,keys,required,endkeys"`
}

type CodeLevels struct {
	Levels map[string]CodeItems `json:"Levels" velo:"dive,keys,required,endkeys"`
}
