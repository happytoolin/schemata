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
		"velo.File(v.Path)", "velo.Image(v.Path)", `velo.FileImageType(v.Path) != ""`,
		`velo.FileImageType((*v.Logo)) == "image/svg+xml"`, "velo.Dir(v.Dir)", "velo.DirPath(v.Dir)",
		"velo.FilePath(v.Dir)", "velo.UnixSocketExists(v.Dir)",
	)
}

func TestFileRuleGenerationErrors(t *testing.T) {
	sources := []string{"type Input struct { N int `velo:\"image\"` }"}
	for _, tag := range []string{"mimetype=image", "mimetype=text/plain", "mimetype=image/x-bmp", "mimetype=IMAGE/PNG", "mimetype", "image=x"} {
		sources = append(sources, "type Input struct { Path string `velo:\""+tag+"\"` }")
	}
	requireRejected(t, sources...)
}
