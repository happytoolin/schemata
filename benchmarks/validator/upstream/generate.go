package upstream

// The importer writes models.go, cases.go, and inventory.json from the frozen
// capture. velogen then writes velo.gen.go. Git ignores all four files.
//go:generate go run ../cmd/upstream-import
//go:generate go run github.com/happytoolin/velo/cmd/velogen
