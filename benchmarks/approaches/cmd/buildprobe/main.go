package main

import (
	"fmt"
	"github.com/happytoolin/velo/benchmarks/approaches/models"
)

func main() {
	v := models.Bounds{A: 1, B: 2, C: 3, D: 4, E: 5, F: 6, G: 7, H: 8}
	fmt.Println(v.Check(), v.Validate(), v.AppendIssues(nil, 0))
	t := models.Text{Name: "Ada", City: "Bengaluru", Team: "Velo", Note: "Example"}
	fmt.Println(t.Check(), t.Validate(), t.AppendIssues(nil, 0))
	n := models.Nested{Shipping: models.Contact{Name: "Ada", Count: 1}, Billing: models.Contact{Name: "Grace", Count: 2}}
	fmt.Println(n.Check(), n.Validate(), n.AppendIssues(nil, 0))
}
