// Package consumer exercises checkout and partial-update request models.
package consumer

import "github.com/happytoolin/velo/examples/consumer/shared"

//go:generate go run github.com/happytoolin/velo/cmd/velogen ./...

// Checkout combines reusable domain types with optional scalar values.
type Checkout struct {
	ID        string          `json:"id" velo:"min=1,max=40" validate:"min=1,max=40"`
	Shipping  *shared.Address `json:"shipping" velo:"required" validate:"required"`
	Billing   shared.Address  `json:"billing"`
	Items     []Line          `json:"items" velo:"min=1,max=100,dive" validate:"min=1,max=100,dive"`
	Discount  *int            `json:"discount" velo:"omitnil,min=0,max=100" validate:"omitnil,min=0,max=100"`
	Confirmed *bool           `json:"confirmed" velo:"required" validate:"required"`
}

type Line struct {
	SKU      string `json:"sku" velo:"min=1,max=32" validate:"min=1,max=32"`
	Quantity int    `json:"quantity" velo:"min=1,max=999" validate:"min=1,max=999"`
	Price    int64  `json:"price" velo:"min=0,max=1000000000" validate:"min=0,max=1000000000"`
}

// Patch permits omitted or null fields. Supplied values must satisfy their rules.
type Patch struct {
	Name    *string  `json:"name" velo:"omitnil,min=2,max=80" validate:"omitnil,min=2,max=80"`
	Age     *int     `json:"age" velo:"omitnil,min=0,max=130" validate:"omitnil,min=0,max=130"`
	Budget  *int64   `json:"budget" velo:"omitnil,min=0,max=1000000000" validate:"omitnil,min=0,max=1000000000"`
	Ratio   *float64 `json:"ratio" velo:"omitnil,finite,min=0,max=1" validate:"omitnil,min=0,max=1"`
	Enabled *bool    `json:"enabled" velo:""`
}

// Window exercises sibling comparisons between scalar pointers and values. A
// nil pointer fails its first rule.
type Window struct {
	Start *int      `json:"start" velo:"required"`
	End   *int      `json:"end" velo:"min=0,required,gtefield=Start"`
	Cap   int       `json:"cap" velo:"gtefield=End"`
	Names []*string `json:"names" velo:"dive,required,min=2"`
}
