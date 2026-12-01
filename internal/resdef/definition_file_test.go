package resdef_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ndx-au/MoBlend/internal/resdef"
)

func TestPrepareAndRefreshRejectDefinitionPayload(t *testing.T) {
	for _, alias := range []string{"direct", "leaf symlink", "parent symlink", "hard link"} {
		t.Run(alias, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "nested", "asset.res.json")
			path := filepath.Base(source)
			switch alias {
			case "leaf symlink", "hard link":
				path = "payload.glb"
			case "parent symlink":
				path = "../alias/asset.res.json"
			}
			before := fmt.Sprintf(`{
				"resdef_version":"1.0.0", "id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
				"kind":"asset", "asset_type":"mesh", "name":"Fixture",
				"files":[{"role":"primary", "path":%q, "format":"glb", "size_bytes":0, "sha256":"%s"}]
			}`, path, strings.Repeat("0", 64))
			writeFile(t, source, before)

			switch alias {
			case "leaf symlink":
				if err := os.Symlink(filepath.Base(source), filepath.Join(filepath.Dir(source), path)); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "parent symlink":
				if err := os.Symlink("nested", filepath.Join(root, "alias")); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "hard link":
				if err := os.Link(source, filepath.Join(filepath.Dir(source), path)); err != nil {
					t.Skipf("hard link unavailable: %v", err)
				}
			}

			assertAlias := func(err error) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), "primary payload") ||
					!strings.Contains(err.Error(), "aliases resource definition") {
					t.Fatalf("expected a role-specific definition alias error, got %v", err)
				}
			}
			for _, planOnly := range []bool{true, false} {
				result, err := resdef.Prepare(context.Background(), source, []string{root}, planOnly)
				assertAlias(err)
				if result.Requests != 0 {
					t.Fatalf("alias caused %d requests", result.Requests)
				}
			}
			_, err := resdef.Refresh(source, []string{root})
			assertAlias(err)
			after, err := os.ReadFile(source)
			if err != nil || string(after) != before {
				t.Fatalf("resource definition changed: %v", err)
			}
		})
	}
}
