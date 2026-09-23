package requests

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
