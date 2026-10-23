package gen

import "testing"

func TestIdentifierGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Color string `velo:\"hexcolor\"`\n" +
		"Cards []string `velo:\"dive,credit_card\"`\n" +
		"Book *string `velo:\"isbn\"`\n" +
		"Code string `velo:\"luhn_checksum\"`\n" +
		"Number int64 `velo:\"luhn_checksum\"`\n" +
		"Small int16 `velo:\"luhn_checksum\"`\n" +
		"Account uint32 `velo:\"luhn_checksum\"`\n" +
		"Big uint64 `velo:\"luhn_checksum\"`\n" +
		"}")
	requireGenerated(t, src,
		"velo.HexColor(v.Color)", "velo.CreditCard(v.Cards[veloIndex", "velo.ISBN((*v.Book))", "velo.LuhnChecksum(v.Code)",
		"v.Number >= 0 && velo.LuhnChecksumUint(uint64(v.Number))",
		"int64(v.Small) >= 0 && velo.LuhnChecksumUint(uint64(int64(v.Small)))",
		"velo.LuhnChecksumUint(uint64(v.Account))", "velo.LuhnChecksumUint(v.Big)",
	)
}

func TestIdentifierGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"hexcolor\"` }",
		"type Input struct { N string `velo:\"cron=1\"` }",
		"type Input struct { N float64 `velo:\"luhn_checksum\"` }",
		"type Input struct { N int `velo:\"luhn_checksum=1\"` }",
		"import \"time\"; type Input struct { N time.Duration `velo:\"luhn_checksum\"` }",
		"type Input struct { N bool `velo:\"luhn_checksum\"` }",
	)
}
