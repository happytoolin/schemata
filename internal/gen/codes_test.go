package gen

import (
	"strings"
	"testing"
)

func TestCodeGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Region string\n" +
		"type Address struct { Country Region }\n" +
		"type Input struct {\n" +
		"Country string `velo:\"iso3166_1_alpha2\"`\n" +
		"Code int16 `velo:\"country_code\"`\n" +
		"Number uint32 `velo:\"iso3166_1_alpha_numeric_eu\"`\n" +
		"Text string `velo:\"eu_country_code\"`\n" +
		"Price uint `velo:\"iso4217_numeric\"`\n" +
		"Currency *string `velo:\"iso4217\"`\n" +
		"Zip string `velo:\"postcode_iso3166_alpha2=US\"`\n" +
		"Home *Address `velo:\"-\"`\n" +
		"Postcode string `velo:\"postcode_iso3166_alpha2_field=Home.Country\"`\n" +
		"Short string `velo:\"iso3166_2,max=6\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"velo.CountryAlpha2(v.Country)", "int64(v.Code) >= 0 && velo.CountryNumber(uint64(int64(v.Code)))",
		"velo.EUCountryNumber(uint64(v.Number))", "velo.EUCountryCode(v.Text)", "velo.CurrencyNumber(uint64(v.Price))",
		"velo.Currency((*v.Currency))", `velo.Postcode("US", v.Zip)`,
		"v.Home != nil && velo.Postcode(string(v.Home.Country), v.Postcode)", ":= len(v.Short)",
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestCodeGenerationErrors(t *testing.T) {
	for _, src := range []string{
		"type Input struct { N int `velo:\"iso3166_1_alpha2\"` }",
		"type Input struct { N string `velo:\"iso4217_numeric\"` }",
		"type Input struct { N float64 `velo:\"country_code\"` }",
		"type Input struct { N int `velo:\"country_code=1\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2=XX\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2=LC\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2=us\"` }",
		"type Input struct { N int `velo:\"postcode_iso3166_alpha2=US\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2_field=\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2_field=Missing\"` }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2_field=C\"`; C int }",
		"type Input struct { N string `velo:\"postcode_iso3166_alpha2_field=C\"`; C *string }",
	} {
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted unsupported code rule: %s", src)
		}
	}
}
