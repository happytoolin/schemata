// Command http demonstrates JSON Schema validation at an HTTP boundary.
package main

import (
	json "encoding/json/v2"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/happytoolin/velo/jsonschema"
)

const signupSchema = `{
  "type": "object",
  "properties": {
    "name": {"type": "string", "minLength": 3, "maxLength": 32},
    "age": {"type": "integer", "minimum": 18, "maximum": 130}
  },
  "required": ["name", "age"],
  "additionalProperties": false
}`

func main() {
	schema, err := jsonschema.Compile([]byte(signupSchema))
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           signupHandler(schema),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Printf("POST http://%s/signup", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func signupHandler(schema *jsonschema.Schema) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		defer r.Body.Close()
		body, err := io.ReadAll(r.Body)
		if err != nil {
			status := http.StatusBadRequest
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, http.StatusText(status), status)
			return
		}

		// Schema is shared; each request owns its body and issue slice.
		issues := schema.ValidateAll(body)
		if len(issues) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		status := http.StatusUnprocessableEntity
		if issues[0].Rule == "json" {
			status = http.StatusBadRequest
		}
		response, err := json.Marshal(issues)
		if err != nil {
			http.Error(w, "cannot encode issues", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if _, err := w.Write(response); err != nil {
			log.Printf("write issues: %v", err)
		}
	})
	return mux
}
