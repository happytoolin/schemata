// Package upstreampin finds the pinned go-playground/validator source in the
// Go module cache. The pin is testdata/upstream/manifest.json.
package upstreampin

import (
	json "encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Pin identifies the upstream module version and its go.sum hash.
type Pin struct {
	Module    string `json:"module"`
	Version   string `json:"version"`
	ModuleSum string `json:"module_sum"`
	SourceURL string `json:"source_url"`
}

// Load reads the manifest in dir and downloads the pinned module. It returns
// the pin, the manifest bytes, and the module directory. The go command checks
// the download against go.sum; Load also requires the manifest's module hash.
func Load(dir string) (pin Pin, manifest []byte, moduleDir string, err error) {
	manifest, err = os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return pin, nil, "", err
	}
	if err := json.Unmarshal(manifest, &pin); err != nil {
		return pin, nil, "", err
	}
	out, err := exec.Command("go", "mod", "download", "-json", pin.Module+"@"+pin.Version).Output()
	if err != nil {
		return pin, nil, "", fmt.Errorf("download %s@%s: %w", pin.Module, pin.Version, err)
	}
	var module struct{ Dir, Sum, Error string }
	if err := json.Unmarshal(out, &module); err != nil {
		return pin, nil, "", err
	}
	if module.Error != "" {
		return pin, nil, "", fmt.Errorf("download %s@%s: %s", pin.Module, pin.Version, module.Error)
	}
	if module.Sum != pin.ModuleSum {
		return pin, nil, "", fmt.Errorf("upstream module checksum mismatch: %s", module.Sum)
	}
	return pin, manifest, module.Dir, nil
}
