package gen

import "testing"

func TestFileRuleGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Path string `velo:\"file,image,mimetype=image/*\"`\n" +
		"Logo *string `velo:\"mimetype=image/svg+xml\"`\n" +
		"Dir string `velo:\"dir,dirpath,filepath,uds_exists\"`\n" +
		"}")
	requireGenerated(t, src,
		"velo.File(v.Path)", "veloext.Image(v.Path)", `veloext.MIMEType(v.Path, "image/*")`,
		`veloext.MIMEType((*v.Logo), "image/svg+xml")`, "velo.Dir(v.Dir)", "velo.DirPath(v.Dir)",
		"velo.FilePath(v.Dir)", "velo.UnixSocketExists(v.Dir)",
		"\tvelo \"velo\"\n\tveloext \"velo/ext\"\n)",
	)
}

func TestFileRuleGenerationErrors(t *testing.T) {
	sources := []string{"type Input struct { N int `velo:\"image\"` }"}
	for _, tag := range []string{"mimetype=image", "mimetype=image/", "mimetype=/png", "mimetype", "image=x"} {
		sources = append(sources, "type Input struct { Path string `velo:\""+tag+"\"` }")
	}
	requireRejected(t, sources...)
}
