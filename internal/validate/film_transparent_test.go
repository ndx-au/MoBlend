package validate_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/validate"
)

func baseSceneJSON(extraSceneField string) []byte {
	sceneExtra := ""
	if extraSceneField != "" {
		sceneExtra = ", " + extraSceneField
	}
	return []byte(`{
  "schema_version": "1.0.0",
  "asset_pack_version": "0.1.0",
  "scene": {
    "frame_start": 1,
    "frame_end": 24,
    "fps": 24,
    "resolution": [480, 270],
    "samples": 16` + sceneExtra + `
  },
  "camera": {
    "id": "cam",
    "location": [0, -5, 1],
    "rotation_euler_deg": [90, 0, 0]
  },
  "objects": [
    {
      "id": "disk",
      "type": "form",
      "form": "cylinder",
      "location": [0, 0, 0],
      "scale": [1, 1, 0.1]
    }
  ]
}`)
}

func TestFilmTransparentValidAndDeterministic(t *testing.T) {
	omitted, err := validate.ParseAndValidate(baseSceneJSON(""))
	if err != nil {
		t.Fatalf("omitted failed: %v", err)
	}
	if omitted.Decl.Scene.FilmTransparent {
		t.Fatalf("expected omitted film_transparent to default to false")
	}

	explicitFalse, err := validate.ParseAndValidate(baseSceneJSON(`"film_transparent": false`))
	if err != nil {
		t.Fatalf("explicit false failed: %v", err)
	}
	if explicitFalse.Decl.Scene.FilmTransparent {
		t.Fatalf("expected explicit false film_transparent to be false")
	}

	explicitTrue, err := validate.ParseAndValidate(baseSceneJSON(`"film_transparent": true`))
	if err != nil {
		t.Fatalf("explicit true failed: %v", err)
	}
	if !explicitTrue.Decl.Scene.FilmTransparent {
		t.Fatalf("expected explicit true film_transparent to be true")
	}

	// Deterministic compilation across repeated compiles and parity between omitted and false.
	a1, err := compile.CompileDeclaration(omitted.Decl)
	if err != nil {
		t.Fatalf("compile omitted: %v", err)
	}
	a2, err := compile.CompileDeclaration(explicitFalse.Decl)
	if err != nil {
		t.Fatalf("compile false: %v", err)
	}
	if !bytes.Equal(a1.Data, a2.Data) || !bytes.Equal(a1.Script, a2.Script) {
		t.Fatalf("omitted and explicit false should compile identically")
	}

	t1, err := compile.CompileDeclaration(explicitTrue.Decl)
	if err != nil {
		t.Fatalf("compile true #1: %v", err)
	}
	t2, err := compile.CompileDeclaration(explicitTrue.Decl)
	if err != nil {
		t.Fatalf("compile true #2: %v", err)
	}
	if !bytes.Equal(t1.Data, t2.Data) || !bytes.Equal(t1.Script, t2.Script) {
		t.Fatalf("repeated compiles of film_transparent=true differed")
	}
	if !strings.Contains(string(t1.Data), `"film_transparent":true`) {
		t.Fatalf("expected film_transparent:true in compiled data, got %s", string(t1.Data))
	}
}

func TestFilmTransparentInvalidTypes(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"string", `"film_transparent": "true"`},
		{"number", `"film_transparent": 1`},
		{"null", `"film_transparent": null`},
		{"array", `"film_transparent": []`},
		{"object", `"film_transparent": {}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validate.ParseAndValidate(baseSceneJSON(tc.raw))
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			el, ok := err.(diag.ErrorList)
			if !ok {
				t.Fatalf("expected diag.ErrorList, got %T: %v", err, err)
			}
			found := false
			for _, d := range el {
				if d.Pointer == "/scene/film_transparent" || strings.Contains(d.Message, "film_transparent") {
					found = true
				}
			}
			if !found {
				b, _ := json.Marshal(el)
				t.Fatalf("expected diagnostic at /scene/film_transparent, got %s", string(b))
			}
		})
	}
}

func TestFilmTransparentShotIsolation(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, content string) {
		p := filepath.Join(dir, rel)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("project.json", `{
  "kind": "project",
  "project_version": "1.0.0",
  "entry": "shot_opaque",
  "shots": [
    { "id": "transparent", "entry": "shot_transparent" },
    { "id": "opaque", "entry": "shot_opaque" }
  ],
  "modules": [
    { "id": "shot_transparent", "path": "shot_transparent.entry.json" },
    { "id": "shot_opaque", "path": "shot_opaque.entry.json" }
  ]
}`)
	mustWrite("shot_transparent.entry.json", `{
  "kind": "entry",
  "module_version": "1.0.0",
  "namespace": "Trans",
  "schema_version": "1.0.0",
  "asset_pack_version": "0.1.0",
  "scene": { "frame_start": 1, "frame_end": 12, "fps": 24, "resolution": [480, 270], "samples": 16, "film_transparent": true },
  "camera": { "id": "cam", "location": [0, -5, 1], "rotation_euler_deg": [90, 0, 0] },
  "objects": [{ "id": "disk", "type": "form", "form": "cylinder", "location": [0, 0, 0], "scale": [1, 1, 0.1] }]
}`)
	mustWrite("shot_opaque.entry.json", `{
  "kind": "entry",
  "module_version": "1.0.0",
  "namespace": "Opaque",
  "schema_version": "1.0.0",
  "asset_pack_version": "0.1.0",
  "scene": { "frame_start": 1, "frame_end": 12, "fps": 24, "resolution": [480, 270], "samples": 16 },
  "camera": { "id": "cam", "location": [0, -5, 1], "rotation_euler_deg": [90, 0, 0] },
  "objects": [{ "id": "disk", "type": "form", "form": "cylinder", "location": [0, 0, 0], "scale": [1, 1, 0.1] }]
}`)

	resT, err := project.LoadAndResolveShot(filepath.Join(dir, "project.json"), "transparent")
	if err != nil {
		t.Fatalf("resolve transparent shot: %v", err)
	}
	if !resT.Decl.Scene.FilmTransparent {
		t.Fatalf("expected transparent shot to have FilmTransparent=true")
	}

	resO, err := project.LoadAndResolveShot(filepath.Join(dir, "project.json"), "opaque")
	if err != nil {
		t.Fatalf("resolve opaque shot: %v", err)
	}
	if resO.Decl.Scene.FilmTransparent {
		t.Fatalf("expected sibling opaque shot to have FilmTransparent=false")
	}
}
