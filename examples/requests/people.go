package requests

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
