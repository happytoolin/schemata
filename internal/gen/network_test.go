package gen

import "testing"

func TestNetworkGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Site string `velo:\"origin\"`\n" +
		"Wallets []string `velo:\"dive,btc_addr\"`\n" +
		"Bank *string `velo:\"bic\"`\n" +
		"Subject string `velo:\"spicedb\"`\n" +
		"Object string `velo:\"spicedb=id\"`\n" +
		"Relation string `velo:\"spicedb=permission\"`\n" +
		"Kind string `velo:\"spicedb=type\"`\n" +
		"}")
	requireGenerated(t, src,
		"velo.Origin(v.Site)", "velo.BitcoinAddress(v.Wallets[veloIndex", "velo.BIC((*v.Bank))", "velo.SpiceDBID(v.Subject)",
		"velo.SpiceDBID(v.Object)", "velo.SpiceDBPermission(v.Relation)", "velo.SpiceDBType(v.Kind)",
	)
}

func TestNetworkGenerationErrors(t *testing.T) {
	requireRejected(t,
		"type Input struct { N int `velo:\"origin\"` }",
		"type Input struct { N string `velo:\"eth_addr=1\"` }",
		"type Input struct { N string `velo:\"spicedb=relation\"` }",
		"type Input struct { N []string `velo:\"spicedb\"` }",
	)
}
