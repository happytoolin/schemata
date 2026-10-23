package gen

import "testing"

func TestFormatGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Site string `velo:\"url\"`\n" +
		"Hosts []string `velo:\"dive,fqdn\"`\n" +
		"ID *string `velo:\"uuid\"`\n" +
		"Lat float32 `velo:\"latitude\"`\n" +
		"Lng uint8 `velo:\"longitude\"`\n" +
		"Text string `velo:\"latitude\"`\n" +
		"Port int `velo:\"port\"`\n" +
		"}")
	requireGenerated(t, src,
		"velo.URL(v.Site)", "velo.FQDN(v.Hosts[veloIndex", "velo.UUID((*v.ID))",
		"float64(v.Lat) >= -90 && float64(v.Lat) <= 90", "!(uint64(v.Lng) <= 180)", "velo.Latitude(v.Text)",
		"v.Port >= 1 && v.Port <= 65535",
	)
}

func TestFormatGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"url\"` }",
		"type Input struct { N string `velo:\"uuid=4\"` }",
		"type Input struct { N string `velo:\"port\"` }",
		"type Input struct { N float64 `velo:\"port\"` }",
		"type Input struct { N int `velo:\"port=80\"` }",
		"type Input struct { N bool `velo:\"latitude\"` }",
		"type Input struct { N float64 `velo:\"longitude=1\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"latitude\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"port\"` }",
	)
}
