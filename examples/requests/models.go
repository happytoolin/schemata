// Package requests demonstrates generated validation of API and config values.
package requests

//go:generate go run github.com/happytoolin/velo/cmd/velogen

// Signup combines common string, numeric, enum, and cross-field checks.
type Signup struct {
	Name         string   `json:"name" velo:"required,min=3,max=32,ascii_alnum"`
	Age          int      `json:"age" velo:"min=18,max=130"`
	Email        string   `json:"email" velo:"required,email"`
	Password     string   `json:"password" velo:"min=12,max=128"`
	Confirmation string   `json:"confirmation" velo:"eqfield=Password"`
	Role         string   `json:"role" velo:"oneof=member|viewer"`
	Tags         []string `json:"tags" velo:"min=1,max=8,unique,dive,oneof=go|api|simd"`
}

// Payload exercises nested slices and an optional nested pointer.
type Payload struct {
	ID       string    `json:"id" velo:"uuid4"`
	Users    []Person  `json:"users" velo:"min=1,max=128,dive"`
	Callback *Callback `json:"callback"`
}
