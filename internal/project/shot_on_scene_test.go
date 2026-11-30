package project_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/project"
)

func TestRejectShotOnStandaloneScene(t *testing.T) {
	dir := t.TempDir()
	scenePath := filepath.Join(dir, "scene.json")
	content := `{
		"schema_version":"1.0.0","asset_pack_version":"0.1.0",
		"scene":{"frame_start":1,"frame_end":8,"fps":24,"resolution":[64,64],"samples":4},
		"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
		"objects":[{"id":"box","type":"form","form":"cube"}]
	}`
	if err := os.WriteFile(scenePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := project.LoadSceneOrProject(scenePath, "intro")
	if err == nil {
		t.Fatal("expected error when passing --shot on a standalone scene, got nil")
	}
	var list diag.ErrorList
	if !errors.As(err, &list) || len(list) == 0 || list[0].Code != "PROJ_SHOT_ON_SCENE" {
		t.Fatalf("expected PROJ_SHOT_ON_SCENE diagnostic, got %v", err)
	}
}
