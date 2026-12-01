package runner_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/runner"
)

func TestUUIDWorldPreviewRenderAndResume(t *testing.T) {
	blender := os.Getenv("MOBLEND_BLENDER")
	if blender == "" {
		var err error
		blender, err = exec.LookPath("blender")
		if err != nil {
			t.Skip("Blender unavailable:", err)
		}
	}
	const id = "26169c54-5b64-5d40-b852-94737e1ea2e9"
	const catalogue = "quarry_04_puresky"
	dir := t.TempDir()
	if err := resources.ExtractWorldHDRI(dir, catalogue); err != nil {
		t.Fatal(err)
	}
	world, err := resources.WorldHDRIResource(catalogue)
	if err != nil {
		t.Fatal(err)
	}
	definition := `{"resdef_version":"1.0.0","id":"` + id + `","kind":"asset","name":"World","asset_type":"hdri",
		"files":[{"role":"hdri","format":"hdr","path":"` + resources.WorldHDRIFile + `","sha256":"` + world.SHA256 + `"}]}`
	scene := `{"schema_version":"1.0.0","asset_pack_version":"0.1.0","resources":["world.res.json"],
		"scene":{"frame_start":1,"frame_end":2,"fps":24,"resolution":[32,32],"samples":2,
			"world_hdri":{"resource_uuid":"` + id + `","rotation_deg":35,"strength":1}},
		"camera":{"id":"cam","location":[0,-4.5,1.2],"rotation_euler_deg":[80,0,0]},
		"objects":[{"id":"cube","type":"form","form":"cube","location":[0,0,1]}]}`
	for name, data := range map[string]string{"world.res.json": definition, "scene.json": scene} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	lr, err := project.LoadSceneOrProject(filepath.Join(dir, "scene.json"), "")
	if err != nil {
		t.Fatal(err)
	}
	art, err := compile.CompileDeclaration(lr.Decl)
	if err != nil {
		t.Fatal(err)
	}
	opt := runner.ApplyOptions{Blender: blender, Parent: dir, Artifacts: art, Decl: lr.Decl, ResourceMap: lr.ResourceMap}
	checkManifest := func(res runner.ApplyResult) {
		t.Helper()
		b, err := os.ReadFile(res.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		var m runner.Manifest
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		meta, ok := m.Settings["world_hdri"].(map[string]any)
		if !ok || m.Status != "complete" || meta["resource_uuid"] != id || meta["sha256"] != world.SHA256 {
			t.Fatalf("invalid world completion metadata: %v (%s)", meta, m.Status)
		}
	}
	preview, err := runner.RunApply(context.Background(), opt)
	if err != nil {
		t.Fatal(err)
	}
	checkManifest(preview)
	opt.Mode = "render"
	job, err := runner.RunApply(context.Background(), opt)
	if err != nil {
		t.Fatal(err)
	}
	checkManifest(job)
	progress, err := runner.ReadSequenceProgress(job.JobDir)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Identity.WorldHDRISHA256 != world.SHA256 {
		t.Fatalf("world digest absent from sequence identity: %+v", progress.Identity)
	}
	opt.Parent, opt.Resume = "", job.JobDir
	resumed, err := runner.RunApply(context.Background(), opt)
	if err != nil {
		t.Fatal(err)
	}
	checkManifest(resumed)
	if len(resumed.ReusedFrames) != 2 || len(resumed.RenderedFrames) != 0 {
		t.Fatalf("unexpected frame inventory after resume: %+v", resumed)
	}
}
