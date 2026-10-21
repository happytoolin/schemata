// Package models holds the shared fixtures for validation approach measurements.
package models

//go:generate go run github.com/happytoolin/velo/cmd/velogen

type Bounds struct {
	A int `json:"a" velo:"min=1,max=1000"`
	B int `json:"b" velo:"min=1,max=1000"`
	C int `json:"c" velo:"min=1,max=1000"`
	D int `json:"d" velo:"min=1,max=1000"`
	E int `json:"e" velo:"min=1,max=1000"`
	F int `json:"f" velo:"min=1,max=1000"`
	G int `json:"g" velo:"min=1,max=1000"`
	H int `json:"h" velo:"min=1,max=1000"`
}

type Text struct {
	Name string `json:"name" velo:"min=3,max=32"`
	City string `json:"city" velo:"min=3,max=32"`
	Team string `json:"team" velo:"min=3,max=32"`
	Note string `json:"note" velo:"min=3,max=32"`
}

type Contact struct {
	Name  string `json:"name" velo:"min=3,max=32"`
	Count int    `json:"count" velo:"min=1,max=1000"`
}

type Nested struct {
	Shipping Contact `json:"shipping"`
	Billing  Contact `json:"billing" velo:""`
}
