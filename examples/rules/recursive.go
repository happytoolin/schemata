package rules

// Tree refers to its own type through a pointer, a slice, and maps. The
// generated helpers pass the path as parts, so a valid tree allocates no
// path text, and a map orders only its entries with issues.
type Tree struct {
	Name     string           `json:"name" velo:"required,max=8" validate:"required,max=8"`
	Next     *Tree            `json:"next"`
	Children []Tree           `json:"children" velo:"dive" validate:"dive"`
	Named    map[string]*Tree `json:"named" velo:"dive,keys,min=1,endkeys" validate:"dive,keys,min=1,endkeys"`
	Counts   map[int]*Tree    `json:"counts" velo:"dive" validate:"dive"`
}
