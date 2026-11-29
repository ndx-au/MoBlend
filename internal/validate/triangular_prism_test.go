package validate_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/validate"
)

func prismSceneJSON(formName, extraObjField string) []byte {
	extra := ""
	if extraObjField != "" {
		extra = ", " + extraObjField
	}
	return []byte(`{
  "schema_version": "1.0.0",
  "asset_pack_version": "0.1.0",
  "scene": {
    "frame_start": 1,
    "frame_end": 24,
    "fps": 24,
    "resolution": [480, 270],
    "samples": 16
  },
  "camera": {
    "id": "cam",
    "location": [2.8, -3.2, 2.0],
    "rotation_euler_deg": [64, 0, 40],
    "focal_length_mm": 45
  },
  "objects": [
    {
      "id": "prism",
      "type": "form",
      "form": "` + formName + `",
      "location": [0, 0, 0.5],
      "rotation_euler_deg": [0, 0, 15],
      "scale": [1.1, 1.1, 1.0],
      "material": { "base_color": "#00B4D8", "roughness": 0.35 }` + extra + `
    }
  ]
}`)
}

func TestTriangularPrismValidDeterministicAndExistingForms(t *testing.T) {
	for _, form := range []string{"cube", "plane", "cylinder", "triangular_prism"} {
		res, err := validate.ParseAndValidate(prismSceneJSON(form, ""))
		if err != nil {
			t.Fatalf("form %q failed validation: %v", form, err)
		}
		if res.Decl.Objects[0].Form != form {
			t.Fatalf("expected form %q, got %q", form, res.Decl.Objects[0].Form)
		}
	}

	res, err := validate.ParseAndValidate(prismSceneJSON("triangular_prism", ""))
	if err != nil {
		t.Fatalf("validate prism: %v", err)
	}
	a1, err := compile.CompileDeclaration(res.Decl)
	if err != nil {
		t.Fatalf("compile #1: %v", err)
	}
	a2, err := compile.CompileDeclaration(res.Decl)
	if err != nil {
		t.Fatalf("compile #2: %v", err)
	}
	if !bytes.Equal(a1.Data, a2.Data) || !bytes.Equal(a1.Script, a2.Script) {
		t.Fatalf("repeated compiles of triangular_prism differed")
	}
	s := string(a1.Data)
	for _, want := range []string{`"form":"triangular_prism"`, `"base_color":"#00B4D8"`, `"scale":[1.1,1.1,1]`} {
		if !strings.Contains(s, want) {
			t.Fatalf("compiled data missing %s: %s", want, s)
		}
	}
}

func TestTriangularPrismInvalidFormsAndCustomVertices(t *testing.T) {
	if _, err := validate.ParseAndValidate(prismSceneJSON("prism", "")); err == nil {
		t.Fatalf("expected near-miss form name 'prism' to fail")
	}
	if _, err := validate.ParseAndValidate(prismSceneJSON("triangular-prism", "")); err == nil {
		t.Fatalf("expected near-miss form name 'triangular-prism' to fail")
	}
	if _, err := validate.ParseAndValidate(prismSceneJSON("triangular_prism", `"vertices": [[0,0,0]]`)); err == nil {
		t.Fatalf("expected custom vertices field to fail")
	}
}

func TestTriangularPrismSelectedShot(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, content string) {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("project.json", `{
  "kind": "project",
  "project_version": "1.0.0",
  "entry": "prism_shot",
  "shots": [{ "id": "prism", "entry": "prism_shot" }],
  "modules": [{ "id": "prism_shot", "path": "prism.entry.json" }]
}`)
	mustWrite("prism.entry.json", `{
  "kind": "entry",
  "module_version": "1.0.0",
  "namespace": "Prism",
  "schema_version": "1.0.0",
  "asset_pack_version": "0.1.0",
  "scene": { "frame_start": 1, "frame_end": 24, "fps": 24, "resolution": [480, 270], "samples": 16 },
  "camera": { "id": "cam", "location": [2.8, -3.2, 2.0], "rotation_euler_deg": [64, 0, 40] },
  "objects": [{ "id": "p", "type": "form", "form": "triangular_prism", "location": [0, 0, 0.5], "material": { "base_color": "#00B4D8", "roughness": 0.35 } }]
}`)
	res, err := project.LoadAndResolveShot(filepath.Join(dir, "project.json"), "prism")
	if err != nil {
		t.Fatalf("resolve prism shot: %v", err)
	}
	if res.Decl.Objects[0].Form != "triangular_prism" {
		t.Fatalf("expected triangular_prism in resolved shot, got %q", res.Decl.Objects[0].Form)
	}
}
