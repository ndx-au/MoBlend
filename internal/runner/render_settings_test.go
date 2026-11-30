package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ndx-au/MoBlend/internal/spec"
)

func TestReadRenderSettings(t *testing.T) {
	scene := spec.Scene{Engine: spec.EngineEEVEE, Samples: 3}
	dir := t.TempDir()
	path := filepath.Join(dir, renderSettingsName)
	for _, tc := range []struct {
		name string
		data string
		ok   bool
	}{
		{"matching", `{"engine":"BLENDER_EEVEE","samples":3}`, true},
		{"wrong engine", `{"engine":"CYCLES","samples":3}`, false},
		{"wrong samples", `{"engine":"BLENDER_EEVEE","samples":64}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.data), 0o644); err != nil {
				t.Fatal(err)
			}
			result, err := readRenderSettings(dir, scene)
			if (err == nil) != tc.ok {
				t.Fatalf("got settings %+v, err %v", result, err)
			}
		})
	}
}
