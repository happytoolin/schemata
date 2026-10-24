package gen

import "testing"

func TestAnyGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Mode string\n" +
		"Value any `velo:\"required\"`\n" +
		"Old interface{} `velo:\"omitempty,required_if=Mode strict\"`\n" +
		"Unset any `velo:\"isdefault\"`\n" +
		"Gone any `velo:\"omitnil,excluded_with=Mode\"`\n" +
		"Items []any `velo:\"min=1,unique,dive,required\"`\n" +
		"Fields map[string]any `velo:\"unique,dive,required\"`\n" +
		"Pair [2]any `velo:\"omitempty,required\"`\n" +
		"Plain any\n" +
		"Need string `velo:\"required_with=Plain\"`\n" +
		"}")
	requireGenerated(t, src,
		"if !(v.Value != nil) {", "if v.Old != nil {", `v.Mode == "strict"`, "v.Old != nil", "if v.Unset != nil {",
		"velo.UniqueAny(v.Items)", "v.Items[veloIndex", "velo.UniqueMapAny(v.Fields)", "!= nil",
		"v.Pair[veloIndex", "v.Plain != nil",
	)
}

func TestAnyGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N any `velo:\"min=1\"` }",
		"type Input struct { N any `velo:\"eq=1\"` }",
		"type Input struct { N any `velo:\"omitzero\"` }",
		"type Input struct { N any `velo:\"email|uuid\"` }",
		"type Input struct { N any `velo:\"dive\"` }",
		"type Input struct { N []any `velo:\"dive,len=2\"` }",
		"type Input struct { N map[string]any `velo:\"dive,oneof=a b\"` }",
		"type Input struct { N *any }",
		"type Input struct { N []*any `velo:\"unique\"` }",
		"type Input struct { N any; M string `velo:\"required_if=N x\"` }",
		"type Input struct { N any; M any `velo:\"eqfield=N\"` }",
	)
}
