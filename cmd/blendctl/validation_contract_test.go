package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ndx-au/MoBlend/internal/diag"
)

func TestCLIValidationAndPreviewRejectBadDeclarationsWithoutBlender(t *testing.T) {
	tmp := t.TempDir()
	spyMarker := filepath.Join(tmp, "blender_invoked")
	spyBlender := filepath.Join(tmp, "spy-blender")
	script := "#!/bin/sh\ntouch " + spyMarker + "\nexit 0\n"
	if err := os.WriteFile(spyBlender, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name        string
		doc         string
		wantCode    string
		wantPointer string
	}{
		{
			name: "missing_camera_location",
			doc: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":1,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","rotation_euler_deg":[85,0,0]},
				"objects":[{"id":"t","type":"text","text":"hi"}]
			}`,
			wantCode:    "SPEC_REQUIRED",
			wantPointer: "/camera/location",
		},
		{
			name: "fourth_camera_location_element",
			doc: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":1,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[1,2,3,4],"rotation_euler_deg":[85,0,0]},
				"objects":[{"id":"t","type":"text","text":"hi"}]
			}`,
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/camera/location",
		},
		{
			name: "third_resolution_dimension",
			doc: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":1,"fps":24,"resolution":[64,64,128],"samples":4},
				"camera":{"id":"cam","location":[0,-5,1],"rotation_euler_deg":[85,0,0]},
				"objects":[{"id":"t","type":"text","text":"hi"}]
			}`,
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/scene/resolution",
		},
		{
			name: "chart_999_bars",
			doc: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":1,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,1],"rotation_euler_deg":[85,0,0]},
				"objects":[{"id":"c","type":"asset","asset_id":"column_chart","params":{"bar_count":999}}]
			}`,
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_count",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inPath := filepath.Join(tmp, tc.name+".json")
			if err := os.WriteFile(inPath, []byte(tc.doc), 0o644); err != nil {
				t.Fatal(err)
			}

			// 1. blendctl validate --json
			raw, err := capture(t, func() error {
				return cmdValidate([]string{inPath, "--json"})
			})
			if err == nil {
				t.Fatalf("validate unexpectedly succeeded: %s", raw)
			}
			assertJSONDiag(t, raw, tc.wantCode, tc.wantPointer)

			// 2. blendctl preview --blender spyBlender
			outDir := filepath.Join(tmp, "out_"+tc.name)
			_, err = capture(t, func() error {
				return cmdPreview([]string{inPath, "--frame", "1", "--out", outDir, "--blender", spyBlender})
			})
			if err == nil {
				t.Fatalf("preview unexpectedly succeeded")
			}
			elist, ok := err.(diag.ErrorList)
			if !ok {
				t.Fatalf("expected diag.ErrorList from preview, got %T: %v", err, err)
			}
			found := false
			for _, d := range elist {
				if d.Code == tc.wantCode && d.Pointer == tc.wantPointer {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("preview missing diagnostic %s at %s in %+v", tc.wantCode, tc.wantPointer, elist)
			}

			if _, err := os.Stat(spyMarker); err == nil {
				t.Fatalf("Blender spy was invoked for invalid declaration %s", tc.name)
			}
		})
	}
}

func assertJSONDiag(t *testing.T, raw, wantCode, wantPointer string) {
	t.Helper()
	var resp struct {
		OK          bool `json:"ok"`
		Diagnostics []struct {
			Code    string `json:"code"`
			Pointer string `json:"pointer"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("invalid JSON output %q: %v", raw, err)
	}
	if resp.OK {
		t.Fatalf("expected ok=false, got %s", raw)
	}
	for _, e := range resp.Diagnostics {
		if e.Code == wantCode && e.Pointer == wantPointer {
			return
		}
	}
	t.Fatalf("expected error %s at %s in %s", wantCode, wantPointer, raw)
}
