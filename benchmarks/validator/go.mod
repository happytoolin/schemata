module github.com/happytoolin/velo/benchmarks/validator

go 1.27.1

require (
	github.com/go-playground/validator/v10 v10.30.5
	github.com/happytoolin/velo v0.0.0
	github.com/happytoolin/velo/ext v0.0.0
)

require (
	github.com/gabriel-vasile/mimetype v1.4.15 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)

replace github.com/happytoolin/velo => ../..

replace github.com/happytoolin/velo/ext => ../../ext
