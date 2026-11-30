package validate_test

import (
	"testing"

	"github.com/ndx-au/MoBlend/internal/validate"
)

func TestWorldHDRIAssetSelection(t *testing.T) {
	d := baseTitleJSON()
	scene := d["scene"].(map[string]any)
	selection := map[string]any{"asset_id": "quarry_04_puresky", "strength": 0}
	scene["world_hdri"] = selection
	r, err := validate.ParseAndValidate(mustMarshal(t, d))
	if err != nil || r.Decl.Scene.WorldHDRI.Strength == nil || *r.Decl.Scene.WorldHDRI.Strength != 0 {
		t.Fatalf("valid zero-strength world: %+v, %v", r, err)
	}
	selection["asset_id"] = "file:///tmp/sky.hdr"
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "CAT_WORLD_HDRI", "/scene/world_hdri/asset_id")
	selection["asset_id"] = "quarry_04_puresky"
	selection["rotation_deg"] = 361
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_WORLD_ROTATION", "/scene/world_hdri/rotation_deg")
	selection["rotation_deg"] = 0
	selection["strength"] = -1
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_WORLD_STRENGTH", "/scene/world_hdri/strength")
}

func TestGroupMembershipAndTracks(t *testing.T) {
	d := baseTitleJSON()
	group := map[string]any{"id": "pivot", "members": []string{"t1"}}
	track := map[string]any{"target_id": "pivot", "property": "rotation_euler_deg", "keys": []any{
		map[string]any{"frame": 1, "value": []int{0, 0, 15}},
	}}
	d["groups"] = []any{group}
	d["animation"] = []any{track}
	if _, err := validate.ParseAndValidate(mustMarshal(t, d)); err != nil {
		t.Fatal(err)
	}

	track["property"] = "scale"
	_, err := validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_GROUP_TRACK", "/animation/0/property")
	track["property"] = "rotation_euler_deg"

	group["members"] = []string{"pivot"}
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_GROUP_MEMBER", "/groups/0/members/0")
	group["members"] = []string{"cam"}
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_GROUP_MEMBER", "/groups/0/members/0")
	group["members"] = []string{"t1", "t1"}
	_, err = validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "SEM_GROUP_OVERLAP", "/groups/0/members/1")
}

func TestBlockRowHeightCountContract(t *testing.T) {
	params := map[string]any{"count": 2, "heights": []float64{.2, .4}, "spacing": 1}
	d := baseChartJSON(params)
	d["objects"].([]any)[0].(map[string]any)["asset_id"] = "block_row"
	if _, err := validate.ParseAndValidate(mustMarshal(t, d)); err != nil {
		t.Fatal(err)
	}
	params["heights"] = []float64{.2}
	_, err := validate.ParseAndValidate(mustMarshal(t, d))
	assertDiag(t, err, "CAT_PARAM_LENGTH", "/objects/0/params/heights")
}
