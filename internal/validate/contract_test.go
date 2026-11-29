package validate_test

import (
	"encoding/json"
	"testing"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/validate"
)

func baseTitleJSON() map[string]any {
	return map[string]any{
		"schema_version":     "1.0.0",
		"asset_pack_version": "0.1.0",
		"scene": map[string]any{
			"frame_start": 1,
			"frame_end":   10,
			"fps":         24,
			"resolution":  []any{64, 64},
			"samples":     4,
		},
		"camera": map[string]any{
			"id":                 "cam",
			"location":           []any{0, -5, 1},
			"rotation_euler_deg": []any{85, 0, 0},
		},
		"objects": []any{
			map[string]any{
				"id":   "t1",
				"type": "text",
				"text": "Hello",
			},
		},
	}
}

func baseChartJSON(params map[string]any) map[string]any {
	d := baseTitleJSON()
	d["objects"] = []any{
		map[string]any{
			"id":       "chart",
			"type":     "asset",
			"asset_id": "column_chart",
			"params":   params,
		},
	}
	return d
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func assertDiag(t *testing.T, err error, wantCode, wantPointer string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %s at %s, got nil", wantCode, wantPointer)
	}
	elist, ok := err.(diag.ErrorList)
	if !ok || len(elist) == 0 {
		t.Fatalf("expected diag.ErrorList, got %T: %v", err, err)
	}
	for _, d := range elist {
		if d.Code == wantCode && (wantPointer == "" || d.Pointer == wantPointer) {
			return
		}
	}
	t.Fatalf("expected diagnostic code=%q pointer=%q, got %+v", wantCode, wantPointer, elist)
}

func TestStrictRequiredFieldsAndArrayLengths(t *testing.T) {
	cases := []struct {
		name        string
		mutate      func(map[string]any)
		wantCode    string
		wantPointer string
	}{
		{
			name: "missing camera location",
			mutate: func(d map[string]any) {
				delete(d["camera"].(map[string]any), "location")
			},
			wantCode:    "SPEC_REQUIRED",
			wantPointer: "/camera/location",
		},
		{
			name: "missing camera rotation",
			mutate: func(d map[string]any) {
				delete(d["camera"].(map[string]any), "rotation_euler_deg")
			},
			wantCode:    "SPEC_REQUIRED",
			wantPointer: "/camera/rotation_euler_deg",
		},
		{
			name: "fourth camera location element",
			mutate: func(d map[string]any) {
				d["camera"].(map[string]any)["location"] = []any{1, 2, 3, 4}
			},
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/camera/location",
		},
		{
			name: "two camera location elements",
			mutate: func(d map[string]any) {
				d["camera"].(map[string]any)["location"] = []any{1, 2}
			},
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/camera/location",
		},
		{
			name: "third resolution dimension",
			mutate: func(d map[string]any) {
				d["scene"].(map[string]any)["resolution"] = []any{64, 64, 128}
			},
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/scene/resolution",
		},
		{
			name: "single resolution dimension",
			mutate: func(d map[string]any) {
				d["scene"].(map[string]any)["resolution"] = []any{64}
			},
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/scene/resolution",
		},
		{
			name: "missing scene frame_start",
			mutate: func(d map[string]any) {
				delete(d["scene"].(map[string]any), "frame_start")
			},
			wantCode:    "SPEC_REQUIRED",
			wantPointer: "/scene/frame_start",
		},
		{
			name: "object scale length 4",
			mutate: func(d map[string]any) {
				d["objects"].([]any)[0].(map[string]any)["scale"] = []any{1, 1, 1, 1}
			},
			wantCode:    "SPEC_ARRAY_LENGTH",
			wantPointer: "/objects/0/scale",
		},
		{
			name: "light missing location",
			mutate: func(d map[string]any) {
				d["lights"] = []any{
					map[string]any{"id": "key", "type": "AREA", "energy": 100},
				}
			},
			wantCode:    "SPEC_REQUIRED",
			wantPointer: "/lights/0/location",
		},
		{
			name: "light size zero",
			mutate: func(d map[string]any) {
				d["lights"] = []any{
					map[string]any{"id": "key", "type": "AREA", "location": []any{0, 0, 5}, "energy": 100, "size": 0},
				}
			},
			wantCode:    "SEM_LIGHT_SIZE",
			wantPointer: "/lights/0/size",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := baseTitleJSON()
			tc.mutate(d)
			_, err := validate.ParseAndValidate(mustMarshal(t, d))
			assertDiag(t, err, tc.wantCode, tc.wantPointer)
		})
	}
}

func TestCatalogueParamBoundsAndTypes(t *testing.T) {
	t.Run("bar_count boundaries valid", func(t *testing.T) {
		for _, n := range []int{1, 12} {
			d := baseChartJSON(map[string]any{
				"bar_count": n,
				"bar_width": 0.05,
				"values":    []any{0.0, 1.0},
			})
			if _, err := validate.ParseAndValidate(mustMarshal(t, d)); err != nil {
				t.Fatalf("bar_count=%d should be valid, got: %v", n, err)
			}
		}
	})

	cases := []struct {
		name        string
		params      map[string]any
		wantCode    string
		wantPointer string
	}{
		{
			name:        "bar_count 999",
			params:      map[string]any{"bar_count": 999},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_count",
		},
		{
			name:        "bar_count 0",
			params:      map[string]any{"bar_count": 0},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_count",
		},
		{
			name:        "bar_count 13",
			params:      map[string]any{"bar_count": 13},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_count",
		},
		{
			name:        "bar_count float",
			params:      map[string]any{"bar_count": 2.5},
			wantCode:    "CAT_PARAM_TYPE",
			wantPointer: "/objects/0/params/bar_count",
		},
		{
			name:        "bar_width too small",
			params:      map[string]any{"bar_width": 0.01},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_width",
		},
		{
			name:        "bar_width too large",
			params:      map[string]any{"bar_width": 2.5},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/bar_width",
		},
		{
			name:        "values element above max",
			params:      map[string]any{"values": []any{0.5, 1.5}},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/values/1",
		},
		{
			name:        "values element below min",
			params:      map[string]any{"values": []any{-0.1, 0.5}},
			wantCode:    "CAT_PARAM_RANGE",
			wantPointer: "/objects/0/params/values/0",
		},
		{
			name:        "unknown param",
			params:      map[string]any{"bogus": 1},
			wantCode:    "CAT_UNKNOWN_PARAM",
			wantPointer: "/objects/0/params/bogus",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := baseChartJSON(tc.params)
			_, err := validate.ParseAndValidate(mustMarshal(t, d))
			assertDiag(t, err, tc.wantCode, tc.wantPointer)
		})
	}
}
