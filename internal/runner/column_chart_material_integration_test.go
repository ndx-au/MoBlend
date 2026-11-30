package runner_test

import (
	"context"
	"image/png"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/runner"
	"github.com/ndx-au/MoBlend/internal/validate"
)

func TestColumnChartAppliesDeclaredMaterialColor(t *testing.T) {
	blender := os.Getenv("MOBLEND_BLENDER")
	if blender == "" {
		var err error
		blender, err = exec.LookPath("blender")
		if err != nil {
			t.Skip("blender not available:", err)
		}
	}
	sceneJSON := `{
		"schema_version": "1.0.0",
		"asset_pack_version": "0.1.0",
		"scene": {"frame_start": 1, "frame_end": 4, "fps": 24, "resolution": [160, 90], "samples": 8, "world_color": "#101018"},
		"camera": {"id": "cam", "location": [0, -5.5, 1.4], "rotation_euler_deg": [80, 0, 0], "focal_length_mm": 50},
		"lights": [{"id": "key", "type": "AREA", "location": [2, -4, 4], "rotation_euler_deg": [55, 0, 25], "energy": 500, "color": "#FFFFFF", "size": 3}],
		"objects": [{
			"id": "chart",
			"type": "asset",
			"asset_id": "column_chart",
			"location": [0, 0, 0],
			"material": {"base_color": "#E63946", "roughness": 0.35},
			"params": {"bar_count": 3, "values": [0.4, 0.8, 1.0]}
		}]
	}`
	val, err := validate.ParseAndValidate([]byte(sceneJSON))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	art, err := compile.CompileDeclaration(val.Decl)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	res, err := runner.RunApply(context.Background(), runner.ApplyOptions{
		Blender:     blender,
		Parent:      t.TempDir(),
		Artifacts:   art,
		Decl:        val.Decl,
		RenderFrame: 1,
		Timeout:     2 * time.Minute,
	})
	if err != nil {
		t.Fatalf("RunApply: %v", err)
	}
	f, err := os.Open(res.PNG)
	if err != nil {
		t.Fatalf("open png: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	bounds := img.Bounds()
	redPixels := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := r>>8, g>>8, b>>8
			if r8 > 140 && r8 > g8+40 && r8 > b8+40 {
				redPixels++
			}
		}
	}
	if redPixels < 100 {
		t.Fatalf("expected red-tinted column_chart bars (>=100 red pixels), got %d (material likely ignored)", redPixels)
	}
}
