package runner_test

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/resdef"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/runner"
)

func TestResdefExternalBlendAndPBRTextureMarshalling(t *testing.T) {
	blender := os.Getenv("MOBLEND_BLENDER")
	if blender == "" {
		var err error
		blender, err = exec.LookPath("blender")
		if err != nil {
			t.Skip("blender not available:", err)
		}
	}

	// External shared library directory (outside the project dir)
	extLib := t.TempDir()
	blendPath, err := resources.ExtractBasePack(extLib)
	if err != nil {
		t.Fatal(err)
	}

	// Add supported UVs to the disposable fixture. The bundled cube itself
	// has no authored UV layer.
	uvScript := `import bpy
mesh = bpy.data.objects["MoBlend_BaseCube"].data
uv = mesh.uv_layers.new(name="UVMap", do_init=False)
for face in mesh.polygons:
    for corner, coords in zip(face.loop_indices, ((0, 0), (1, 0), (1, 1), (0, 1)), strict=True):
        uv.uv[corner].vector = coords
bpy.context.preferences.filepaths.save_version = 0
bpy.ops.wm.save_as_mainfile(filepath=bpy.data.filepath)`
	cmd := exec.Command(blender, "--background", "--factory-startup", "--disable-autoexec",
		blendPath, "--python-exit-code", "1", "--python-expr", uvScript)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prepare UV-mapped fixture: %v: %s", err, out)
	}

	// 1. Probe .blend using resdef.InitSidecar with real Blender
	meshRes, err := resdef.InitSidecar(context.Background(), blendPath, blender, true)
	if err != nil {
		t.Fatalf("InitSidecar(.blend): %v", err)
	}
	if meshRes.Bindings == nil || meshRes.Bindings.Blender == nil || meshRes.Bindings.Blender.DatablockName == "" {
		t.Fatalf("expected probed Blender datablock binding, got %+v", meshRes.Bindings)
	}
	meshRes.Bindings.Blender.DatablockType = "object"
	meshRes.Bindings.Blender.DatablockName = "MoBlend_BaseCube"
	meshResPath := filepath.Join(extLib, "base_cube.res.json")
	meshBytes, _ := json.MarshalIndent(meshRes, "", "  ")
	if err := os.WriteFile(meshResPath, meshBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Create a bright green 16x16 PNG albedo texture + PBR texture_set resdef
	texPath := filepath.Join(extLib, "emerald_albedo.png")
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 20, G: 230, B: 60, A: 255})
		}
	}
	tf, err := os.Create(texPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(tf, img); err != nil {
		t.Fatal(err)
	}
	tf.Close()

	matRes, err := resdef.InitSidecar(context.Background(), texPath, "", false)
	if err != nil {
		t.Fatalf("InitSidecar(.png): %v", err)
	}
	matResPath := filepath.Join(extLib, "emerald_pbr.res.json")
	matBytes, _ := json.MarshalIndent(matRes, "", "  ")
	if err := os.WriteFile(matResPath, matBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Create trunk pack.res.json in extLib referencing both leaf assets
	packPath := filepath.Join(extLib, "library.res.json")
	packJSON := `{
		"resdef_version": "1.0.0",
		"id": "99999999-9999-4999-8999-999999999999",
		"kind": "pack",
		"name": "External Test Pack",
		"children": [
			{"uuid": "` + meshRes.ID + `", "path": "base_cube.res.json"},
			{"uuid": "` + matRes.ID + `", "path": "emerald_pbr.res.json"}
		]
	}`
	if err := os.WriteFile(packPath, []byte(packJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. Author a scene in a separate project directory referencing both UUIDs (2 instances of mesh!)
	projDir := t.TempDir()
	scenePath := filepath.Join(projDir, "scene.json")
	sceneJSON := `{
		"schema_version": "1.0.0",
		"asset_pack_version": "0.1.0",
		"resources": ["` + filepath.ToSlash(packPath) + `"],
		"scene": {"frame_start": 1, "frame_end": 4, "fps": 24, "resolution": [160, 90], "samples": 8, "world_color": "#101018"},
		"camera": {"id": "cam", "location": [0, -5.0, 1.2], "rotation_euler_deg": [80, 0, 0], "focal_length_mm": 50},
		"lights": [{"id": "key", "type": "AREA", "location": [2, -4, 4], "rotation_euler_deg": [55, 0, 25], "energy": 500, "color": "#FFFFFF", "size": 3}],
		"objects": [
			{
				"id": "cube_a",
				"type": "resource",
				"resource_uuid": "` + meshRes.ID + `",
				"material_resource_uuid": "` + matRes.ID + `",
				"location": [-0.8, 0, 0.5],
				"scale": [0.8, 0.8, 0.8]
			},
			{
				"id": "cube_b",
				"type": "resource",
				"resource_uuid": "` + meshRes.ID + `",
				"material_resource_uuid": "` + matRes.ID + `",
				"location": [0.8, 0, 0.5],
				"scale": [0.8, 0.8, 0.8]
			}
		]
	}`
	if err := os.WriteFile(scenePath, []byte(sceneJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	lr, err := project.LoadSceneOrProjectWithAssetDirs(scenePath, "", []string{extLib})
	if err != nil {
		t.Fatalf("LoadSceneOrProjectWithAssetDirs: %v", err)
	}
	art, err := compile.CompileDeclaration(lr.Decl)
	if err != nil {
		t.Fatalf("CompileDeclaration: %v", err)
	}
	// Verify deterministic Runbook contains NO machine-specific absolute paths
	if strings.Contains(string(art.Data), extLib) {
		t.Fatalf("scene_data.json leaked absolute asset dir %q", extLib)
	}

	res, err := runner.RunApply(context.Background(), runner.ApplyOptions{
		Blender:     blender,
		Parent:      t.TempDir(),
		Artifacts:   art,
		Decl:        lr.Decl,
		ResourceMap: lr.ResourceMap,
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
	rendered, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	b := rendered.Bounds()
	greenPixels := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := rendered.At(x, y).RGBA()
			r8, g8, b8 := r>>8, g>>8, bl>>8
			if g8 > 120 && g8 > r8+40 && g8 > b8+40 {
				greenPixels++
			}
		}
	}
	if greenPixels < 150 {
		t.Fatalf("expected >=150 emerald-green pixels from external PBR resource, got %d", greenPixels)
	}
}
