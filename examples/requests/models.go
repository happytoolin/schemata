// Package requests demonstrates generated validation of API and config values.
package requests

//go:generate go run github.com/happytoolin/velo/cmd/velogen -input models.go -type Signup,Payload,Config -output velo.gen.go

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
type Person struct {
	Name    string  `json:"name" velo:"required,min=1,max=64"`
	Address Address `json:"address"`
}
type Address struct {
	City    string `json:"city" velo:"required,min=1,max=64"`
	Country string `json:"country" velo:"oneof=GB|US|IN|DE|JP"`
}
type Callback struct {
	URL string `json:"url" velo:"http_url"`
}

// Config exercises bounds, nested arrays, uniqueness, and format checks.
type Config struct {
	Service        string   `json:"service" velo:"required,slug,max=64"`
	TimeoutMS      int      `json:"timeout_ms" velo:"min=1,max=60000"`
	MinConnections int      `json:"min_connections" velo:"min=1,max=1000"`
	MaxConnections int      `json:"max_connections" velo:"min=1,max=1000,gtefield=MinConnections"`
	SampleRate     float64  `json:"sample_rate" velo:"finite,min=0,max=1"`
	Ports          []int    `json:"ports" velo:"min=1,max=32,unique,dive,min=1,max=65535"`
	Servers        []Server `json:"servers" velo:"min=1,max=16,dive"`
}
type Server struct {
	Address string `json:"address" velo:"ipv4"`
	Weight  int    `json:"weight" velo:"min=1,max=100"`
}
