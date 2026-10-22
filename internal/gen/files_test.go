package gen

import (
	"strings"
	"testing"
)

func TestFileRuleGeneration(t *testing.T) {
	src := []byte("package sample\n" +
		"type Input struct {\n" +
		"Path string `velo:\"file,image,mimetype=image/*\"`\n" +
		"Logo *string `velo:\"mimetype=image/svg+xml\"`\n" +
		"Dir string `velo:\"dir,dirpath,filepath,uds_exists\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		"velo.File(v.Path)", "velo.Image(v.Path)", `velo.FileImageType(v.Path) != ""`,
		`velo.FileImageType((*v.Logo)) == "image/svg+xml"`, "velo.Dir(v.Dir)", "velo.DirPath(v.Dir)",
		"velo.FilePath(v.Dir)", "velo.UnixSocketExists(v.Dir)",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestFileRuleGenerationErrors(t *testing.T) {
	for _, tag := range []string{"mimetype=image", "mimetype=text/plain", "mimetype=image/x-bmp", "mimetype=IMAGE/PNG", "mimetype", "image=x"} {
		src := "package sample\ntype Input struct { Path string `velo:\"" + tag + "\"` }"
		if _, err := generate([]byte(src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted %s", tag)
		}
	}
	if _, err := generate([]byte("package sample\ntype Input struct { N int `velo:\"image\"` }"), []string{"Input"}, "velo"); err == nil {
		t.Error("accepted image on an int")
	}
}
