// Command native demonstrates the generated methods on an application struct.
package main

import (
	"errors"
	"fmt"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/requests"
)

func main() {
	request := requests.Signup{
		Name:         "Ada123",
		Age:          30,
		Email:        "ada@example.com",
		Password:     "long-password-123",
		Confirmation: "long-password-123",
		Role:         "member",
		Tags:         []string{"go", "api"},
	}
	fmt.Println("valid:", request.Check())

	request.Age = 17
	request.Confirmation = "different"
	if issue, ok := errors.AsType[velo.Issue](request.Validate()); ok {
		fmt.Printf("first: path=%s rule=%s\n", issue.Path, issue.Rule)
	}

	// This call owns its buffer. Reuse it for sequential calls, not across workers.
	issues := make([]velo.Issue, 0, 4)
	issues = request.AppendIssues(issues[:0], 4)
	for _, issue := range issues {
		fmt.Println(issue)
	}
}
