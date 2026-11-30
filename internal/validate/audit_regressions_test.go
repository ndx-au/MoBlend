package validate_test

import (
	"errors"
	"testing"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/validate"
)

func assertDiagCode(t *testing.T, err error, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %q, got nil", wantCode)
	}
	var list diag.ErrorList
	if !errors.As(err, &list) {
		t.Fatalf("expected diag.ErrorList, got %T: %v", err, err)
	}
	for _, d := range list {
		if d.Code == wantCode {
			return
		}
	}
	t.Fatalf("expected diagnostic code %q, got: %+v", wantCode, list)
}

func TestAuditAnimationAndParamRegressions(t *testing.T) {
	cases := []struct {
		name     string
		json     string
		wantCode string
	}{
		{
			name: "reject_unsupported_param_animation",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"chart","type":"asset","asset_id":"column_chart","params":{"bar_count":2,"values":[0.2,0.8]}}],
				"animation":[{"target_id":"chart","property":"param","param_name":"bar_width","keys":[{"frame":1,"value":0.3},{"frame":24,"value":0.6}]}]
			}`,
			wantCode: "SEM_TRACK_PROPERTY",
		},
		{
			name: "reject_material_track_on_camera",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"box","type":"form","form":"cube"}],
				"animation":[{"target_id":"cam","property":"material.base_color","keys":[{"frame":1,"value":"#FF0000"}]}]
			}`,
			wantCode: "SEM_TRACK_TARGET_PROPERTY",
		},
		{
			name: "reject_bad_vec3_keyframe_value",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"box","type":"form","form":"cube"}],
				"animation":[{"target_id":"box","property":"location","keys":[{"frame":1,"value":[0,0]}]}]
			}`,
			wantCode: "SEM_KEY_VALUE",
		},
		{
			name: "reject_bad_hex_keyframe_value",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"box","type":"form","form":"cube"}],
				"animation":[{"target_id":"box","property":"material.base_color","keys":[{"frame":1,"value":"not-a-color"}]}]
			}`,
			wantCode: "SEM_KEY_VALUE",
		},
		{
			name: "reject_out_of_range_roughness_keyframe_value",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"box","type":"form","form":"cube"}],
				"animation":[{"target_id":"box","property":"material.roughness","keys":[{"frame":1,"value":2.5}]}]
			}`,
			wantCode: "SEM_KEY_VALUE",
		},
		{
			name: "reject_empty_column_chart_values",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"chart","type":"asset","asset_id":"column_chart","params":{"bar_count":2,"values":[]}}]
			}`,
			wantCode: "CAT_PARAM_LENGTH",
		},
		{
			name: "reject_too_many_column_chart_values",
			json: `{
				"schema_version":"1.0.0","asset_pack_version":"0.1.0",
				"scene":{"frame_start":1,"frame_end":24,"fps":24,"resolution":[64,64],"samples":4},
				"camera":{"id":"cam","location":[0,-5,0],"rotation_euler_deg":[90,0,0]},
				"objects":[{"id":"chart","type":"asset","asset_id":"column_chart","params":{"bar_count":12,"values":[0.1,0.2,0.3,0.4,0.5,0.6,0.7,0.8,0.9,1.0,0.5,0.5,0.5]}}]
			}`,
			wantCode: "CAT_PARAM_LENGTH",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validate.ParseAndValidate([]byte(tc.json))
			assertDiagCode(t, err, tc.wantCode)
		})
	}
}
