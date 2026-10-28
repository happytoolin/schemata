package gen

// emitDecodeJSON emits the DecodeJSON method of the model name. The method
// uses encoding/json/v2 and rejects unknown members.
func (g *generator) emitDecodeJSON(name string) {
	g.line("")
	g.line("// DecodeJSON replaces the model after strict JSON decoding succeeds.")
	g.line("// It rejects unknown members and leaves the model unchanged on error.")
	g.line("func (v *%s) DecodeJSON(body []byte) error {", name)
	g.line("if v == nil { return velo.Issue{Rule: \"required\"} }")
	options := "veloJSON.RejectUnknownMembers(true)"
	if g.durationJSON {
		options += ", veloJSONOptions.FormatDurationAsNano(true)"
	}
	g.line("var decoded %s", name)
	g.line("if err := veloJSON.Unmarshal(body, &decoded, %s); err != nil { return err }", options)
	g.line("*v = decoded")
	g.line("return nil")
	g.line("}")
}
