package mapvalue

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type SmallValue struct {
	Code string `json:"code" velo:"len=3"`
}

type LargeValue struct {
	Code    string     `json:"code" velo:"len=3"`
	Padding [4096]byte `json:"-" velo:"-"`
}

type SmallMap struct {
	Values map[string]SmallValue `json:"values" velo:"dive"`
}

type LargeMap struct {
	Values map[string]LargeValue `json:"values" velo:"dive"`
}

type LargeKeyMap struct {
	Values map[string]LargeValue `json:"values" velo:"dive,keys,max=1,endkeys"`
}
