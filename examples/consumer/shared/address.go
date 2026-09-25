// Package shared holds models used by multiple API packages.
package shared

// Address is checked through the importing model. It needs no generated methods.
type Address struct {
	Street  string `json:"street" velo:"min=1,max=120" validate:"min=1,max=120"`
	City    string `json:"city" velo:"min=1,max=80" validate:"min=1,max=80"`
	Country string `json:"country" velo:"len=2" validate:"len=2"`
}
