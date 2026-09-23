// Command jsonschema loads a schema once and validates several JSON documents.
package main

import (
	_ "embed"
	"fmt"
	"log"

	"github.com/happytoolin/velo"
)

//go:embed signup.schema.json
var schemaJSON []byte

func main() {
	schema, err := velo.Compile(schemaJSON)
	if err != nil {
		log.Fatal(err) // A schema error is a startup error.
	}

	body := []byte(`{"name":"Ada","age":18.0,"role":"member","tags":["go"]}`)
	fmt.Println("valid:", schema.CheckJSON(body))

	body = []byte(`{"name":"Al","age":17,"role":"member","tags":["go","bad"]}`)
	fmt.Println("first:", schema.ValidateJSON(body))
	issues := make([]velo.Issue, 0, 8)
	issues = schema.AppendIssues(issues[:0], body, 8)
	for _, issue := range issues {
		fmt.Println(issue)
	}

	// Duplicate keys are JSON errors even when a schema rule would also fail.
	fmt.Println("duplicate accepted:", schema.CheckJSON([]byte(`{"age":17,"age":18}`)))
}
