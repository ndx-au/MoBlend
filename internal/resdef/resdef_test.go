package resdef_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resdef"
)

func writeFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func assertCode(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error code %q, got nil", want)
	}
	var el diag.ErrorList
	if !errors.As(err, &el) {
		t.Fatalf("expected diag.ErrorList, got %T: %v", err, err)
	}
	for _, d := range el {
		if d.Code == want {
			return
		}
	}
	t.Fatalf("expected code %q, got %+v", want, el)
}

func TestLoadGraphPackBranchLeafInheritanceAndIndex(t *testing.T) {
	root := t.TempDir()
	blendHash := writeFile(t, filepath.Join(root, "shrubs", "boxwood", "boxwood.blend"), "FAKE_BLEND_DATA")
	writeFile(t, filepath.Join(root, "shrubs", "boxwood", "boxwood.res.json"), `{
		"resdef_version": "1.0.0",
		"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"kind": "asset",
		"asset_type": "mesh",
		"name": "Boxwood 01",
		"category": ["nature", "shrubs"],
		"spatial": {"units": "meters", "dimensions_m": [0.9, 0.9, 0.85], "origin": "base_center"},
		"files": [{"role": "primary", "format": "blend", "path": "boxwood.blend", "sha256": "`+blendHash+`"}],
		"extensions": {"com.example.custom": {"foo": "bar"}}
	}`)
	writeFile(t, filepath.Join(root, "shrubs", "shrubs.res.json"), `{
		"resdef_version": "1.0.0",
		"id": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		"kind": "collection",
		"name": "Shrubs",
		"children": [{"uuid": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "path": "boxwood/boxwood.res.json"}]
	}`)
	packPath := filepath.Join(root, "pack.res.json")
	writeFile(t, packPath, `{
		"resdef_version": "1.0.0",
		"id": "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		"kind": "pack",
		"name": "ArchViz Foliage",
		"provenance": {"provider": "ArchViz X", "copyright_owner": "Studio X", "license": {"spdx": "CC0-1.0"}},
		"children": [{"uuid": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "path": "shrubs/shrubs.res.json"}]
	}`)

	g, err := resdef.LoadGraph([]string{packPath}, resdef.Options{AllowedRoots: []string{root}, VerifyHashes: true})
	if err != nil {
		t.Fatalf("LoadGraph failed: %v", err)
	}
	if len(g.ByUUID) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(g.ByUUID))
	}
	leaf := g.ByUUID["aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"]
	if leaf.Resdef.Provenance == nil || leaf.Resdef.Provenance.Provider != "ArchViz X" {
		t.Fatalf("expected inherited provenance provider 'ArchViz X', got %+v", leaf.Resdef.Provenance)
	}
	if leaf.Resdef.Extensions["com.example.custom"] == nil {
		t.Fatalf("expected unknown extension preserved")
	}

	idx, err := resdef.BuildIndex(root)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx) != 3 {
		t.Fatalf("expected 3 index entries, got %d", len(idx))
	}
}

func TestRejectSelfReferenceAndCycle(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a.res.json")
	b := filepath.Join(root, "b.res.json")
	writeFile(t, a, `{"resdef_version":"1.0.0","id":"11111111-1111-4111-8111-111111111111","kind":"collection","name":"A","children":[{"path":"b.res.json"}]}`)
	writeFile(t, b, `{"resdef_version":"1.0.0","id":"22222222-2222-4222-8222-222222222222","kind":"collection","name":"B","children":[{"path":"a.res.json"}]}`)

	_, err := resdef.LoadGraph([]string{a}, resdef.Options{AllowedRoots: []string{root}})
	assertCode(t, err, "RESDEF_CYCLE")
}

func TestRejectSHA256MismatchAndPathEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "secret.blend"), "SECRET")

	// SHA256 mismatch
	writeFile(t, filepath.Join(root, "mesh.blend"), "ACTUAL")
	badHash := filepath.Join(root, "bad_hash.res.json")
	writeFile(t, badHash, `{
		"resdef_version":"1.0.0","id":"33333333-3333-4333-8333-333333333333",
		"kind":"asset","asset_type":"mesh","name":"BadHash",
		"files":[{"role":"primary","format":"blend","path":"mesh.blend","sha256":"0000000000000000000000000000000000000000000000000000000000000000"}]
	}`)
	_, err := resdef.LoadGraph([]string{badHash}, resdef.Options{AllowedRoots: []string{root}, VerifyHashes: true})
	assertCode(t, err, "RESDEF_SHA256_MISMATCH")

	// Symlink escape
	linkPath := filepath.Join(root, "escape.blend")
	if err := os.Symlink(filepath.Join(outside, "secret.blend"), linkPath); err != nil {
		t.Fatal(err)
	}
	escRes := filepath.Join(root, "escape.res.json")
	writeFile(t, escRes, `{
		"resdef_version":"1.0.0","id":"44444444-4444-4444-8444-444444444444",
		"kind":"asset","asset_type":"mesh","name":"Escape",
		"files":[{"role":"primary","format":"blend","path":"escape.blend"}]
	}`)
	_, err = resdef.LoadGraph([]string{escRes}, resdef.Options{AllowedRoots: []string{root}})
	assertCode(t, err, "RESDEF_PATH_ESCAPE")

	// Allowed when outside is explicitly added as an --asset-dir root
	_, err = resdef.LoadGraph([]string{escRes}, resdef.Options{AllowedRoots: []string{root, outside}})
	if err != nil {
		t.Fatalf("expected symlink into explicit asset-dir root to succeed, got: %v", err)
	}
}
