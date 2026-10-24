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
		"Request string `velo:\"uuid4_rfc4122\"`\n" +
		"Hex string `velo:\"hexadecimal\"`\n" +
		"Color string `velo:\"iscolor\"`\n" +
		"Stamp string `velo:\"datetime=2006-01-02 15:04\"`\n" +
		"Day *string `velo:\"datetime=2006-01-02\"`\n" +
		"Moment string `velo:\"datetime\"`\n" +
		"}")
	requireGenerated(t, src,
		"velo.URL(v.Site)", "velo.FQDN(v.Hosts[veloIndex", "velo.UUID((*v.ID))",
		"float64(v.Lat) >= -90 && float64(v.Lat) <= 90", "!(uint64(v.Lng) <= 180)", "velo.Latitude(v.Text)",
		"v.Port >= 1 && v.Port <= 65535", "velo.UUID4RFC4122(v.Request)", "velo.Hexadecimal(v.Hex)", "velo.Color(v.Color)",
		`velo.DateTimeLayout(v.Stamp, "2006-01-02 15:04")`, `velo.DateTimeLayout((*v.Day), "2006-01-02")`, "velo.DateTime(v.Moment)",
	)
}

func TestFormatGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"url\"` }",
		"type Input struct { N string `velo:\"uuid=4\"` }",
		"type Input struct { N string `velo:\"port\"` }",
		"type Input struct { N int `velo:\"datetime=2006-01-02\"` }",
		"type Input struct { N string `velo:\"hexadecimal=1\"` }",
		"type Input struct { N []byte `velo:\"iscolor\"` }",
		"type Input struct { N float64 `velo:\"port\"` }",
		"type Input struct { N int `velo:\"port=80\"` }",
		"type Input struct { N bool `velo:\"latitude\"` }",
		"type Input struct { N float64 `velo:\"longitude=1\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"latitude\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"port\"` }",
	)
}
