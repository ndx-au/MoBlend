package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/ndx-au/MoBlend/internal/diag"
)

// checkDeclarationJSON verifies required fields and exact array lengths on raw
// JSON before Go's struct/array decoder can supply zero values or silently
// discard extra array elements.
func checkDeclarationJSON(raw map[string]json.RawMessage) error {
	var errs diag.ErrorList
	requireKeys(&errs, raw, "", []string{
		"schema_version", "asset_pack_version", "scene", "camera", "objects",
	})
	if v, ok := raw["resources"]; ok {
		errs = append(errs, CheckResourceRootsJSON(v)...)
	}
	if v, ok := raw["scene"]; ok {
		checkSceneJSON(&errs, v, "/scene")
	}
	if v, ok := raw["camera"]; ok {
		checkCameraJSON(&errs, v, "/camera")
	}
	if v, ok := raw["lights"]; ok {
		checkLightsJSON(&errs, v, "/lights")
	}
	if v, ok := raw["objects"]; ok {
		checkObjectsJSON(&errs, v, "/objects")
	}
	if v, ok := raw["groups"]; ok {
		checkGroupsJSON(&errs, v, "/groups")
	}
	if v, ok := raw["animation"]; ok {
		checkAnimationJSON(&errs, v, "/animation")
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// CheckResourceRootsJSON checks the shared scene and manifest resource-root field.
func CheckResourceRootsJSON(raw json.RawMessage) diag.ErrorList {
	var errs diag.ErrorList
	items, ok := decodeArray(&errs, raw, "/resources")
	if !ok {
		return errs
	}
	for i, value := range items {
		var path string
		if json.Unmarshal(value, &path) != nil || strings.TrimSpace(path) == "" {
			errs = append(errs, diag.Diagnostic{
				Code: "SPEC_SCHEMA", Stage: "schema", Pointer: fmt.Sprintf("/resources/%d", i),
				Message: "resource root must be a nonblank path string",
			})
		}
	}
	return errs
}

var resourceUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func checkResourceUUID(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	var id string
	if json.Unmarshal(raw, &id) != nil || !resourceUUIDPattern.MatchString(id) {
		*errs = append(*errs, diag.Diagnostic{
			Code: "SPEC_SCHEMA", Stage: "schema", Pointer: ptr, Message: "expected a UUID string",
		})
	}
}

// CheckModuleJSON validates the scene/camera/lights/objects/animation sections
// of a modular entry or module document before typed decoding supplies zeros or
// truncates fixed-size arrays.
func CheckModuleJSON(data []byte, isEntry bool) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return diag.ErrorList{{Code: "SPEC_JSON", Stage: "parse", Message: err.Error()}}
	}
	var errs diag.ErrorList
	if isEntry {
		if v, ok := raw["scene"]; ok {
			checkSceneJSON(&errs, v, "/scene")
		}
		if v, ok := raw["camera"]; ok {
			checkCameraJSON(&errs, v, "/camera")
		}
	}
	if v, ok := raw["lights"]; ok {
		checkLightsJSON(&errs, v, "/lights")
	}
	if v, ok := raw["objects"]; ok {
		checkObjectsJSON(&errs, v, "/objects")
	}
	if v, ok := raw["groups"]; ok {
		checkGroupsJSON(&errs, v, "/groups")
	}
	if v, ok := raw["animation"]; ok {
		checkAnimationJSON(&errs, v, "/animation")
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func checkSceneJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	obj, ok := decodeObject(errs, raw, ptr)
	if !ok {
		return
	}
	requireKeys(errs, obj, ptr, []string{
		"frame_start", "frame_end", "fps", "resolution", "samples",
	})
	if v, ok := obj["frame_start"]; ok {
		checkInt(errs, v, ptr+"/frame_start")
	}
	if v, ok := obj["frame_end"]; ok {
		checkInt(errs, v, ptr+"/frame_end")
	}
	if v, ok := obj["fps"]; ok {
		checkInt(errs, v, ptr+"/fps")
	}
	if rawEngine, ok := obj["engine"]; ok {
		var engine string
		if err := json.Unmarshal(rawEngine, &engine); err != nil || (engine != EngineCycles && engine != EngineEEVEE) {
			*errs = append(*errs, diag.Diagnostic{
				Code: "SPEC_SCHEMA", Stage: "schema", Pointer: ptr + "/engine",
				Message: "engine must be CYCLES or BLENDER_EEVEE",
			})
		}
	}
	if v, ok := obj["samples"]; ok {
		checkInt(errs, v, ptr+"/samples")
	}
	if v, ok := obj["resolution"]; ok {
		checkIntArrayLen(errs, v, ptr+"/resolution", 2)
	}
	if v, ok := obj["world_hdri"]; ok {
		ptr := ptr + "/world_hdri"
		if hdri, ok := decodeObject(errs, v, ptr); ok {
			_, hasAsset := hdri["asset_id"]
			_, hasRes := hdri["resource_uuid"]
			if hasAsset == hasRes {
				*errs = append(*errs, diag.Diagnostic{
					Code: "SPEC_SCHEMA", Stage: "schema", Pointer: ptr,
					Message: "choose exactly one of asset_id and resource_uuid",
				})
			}
			if hasRes {
				checkResourceUUID(errs, hdri["resource_uuid"], ptr+"/resource_uuid")
			}
			if hasAsset {
				var id string
				if json.Unmarshal(hdri["asset_id"], &id) != nil || id == "" {
					*errs = append(*errs, diag.Diagnostic{
						Code: "SPEC_SCHEMA", Stage: "schema", Pointer: ptr + "/asset_id",
						Message: "expected a nonempty catalogue asset ID string",
					})
				}
			}
			for _, field := range []string{"rotation_deg", "strength"} {
				if v, ok := hdri[field]; ok {
					checkNumber(errs, v, ptr+"/"+field)
				}
			}
		}
	}
	if v, ok := obj["film_transparent"]; ok {
		checkBool(errs, v, ptr+"/film_transparent")
	}
}

func checkCameraJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	obj, ok := decodeObject(errs, raw, ptr)
	if !ok {
		return
	}
	requireKeys(errs, obj, ptr, []string{"id", "location", "rotation_euler_deg"})
	if v, ok := obj["location"]; ok {
		checkVec3(errs, v, ptr+"/location")
	}
	if v, ok := obj["rotation_euler_deg"]; ok {
		checkVec3(errs, v, ptr+"/rotation_euler_deg")
	}
	if v, ok := obj["focal_length_mm"]; ok {
		checkNumber(errs, v, ptr+"/focal_length_mm")
	}
}

func checkLightsJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	for i, item := range items {
		lp := fmt.Sprintf("%s/%d", ptr, i)
		obj, ok := decodeObject(errs, item, lp)
		if !ok {
			continue
		}
		requireKeys(errs, obj, lp, []string{"id", "type", "location", "energy"})
		if v, ok := obj["location"]; ok {
			checkVec3(errs, v, lp+"/location")
		}
		if v, ok := obj["rotation_euler_deg"]; ok {
			checkVec3(errs, v, lp+"/rotation_euler_deg")
		}
		if v, ok := obj["energy"]; ok {
			checkNumber(errs, v, lp+"/energy")
		}
		if v, ok := obj["size"]; ok {
			checkNumber(errs, v, lp+"/size")
		}
	}
}

func checkGroupsJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	for i, item := range items {
		gp := fmt.Sprintf("%s/%d", ptr, i)
		obj, ok := decodeObject(errs, item, gp)
		if !ok {
			continue
		}
		requireKeys(errs, obj, gp, []string{"id", "members"})
		for _, field := range []string{"location", "rotation_euler_deg"} {
			if v, ok := obj[field]; ok {
				checkVec3(errs, v, gp+"/"+field)
			}
		}
		if v, ok := obj["members"]; ok {
			decodeArray(errs, v, gp+"/members")
		}
	}
}

func checkObjectsJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	for i, item := range items {
		op := fmt.Sprintf("%s/%d", ptr, i)
		obj, ok := decodeObject(errs, item, op)
		if !ok {
			continue
		}
		requireKeys(errs, obj, op, []string{"id", "type"})
		var objectType string
		_ = json.Unmarshal(obj["type"], &objectType)
		if objectType == "resource" {
			requireKeys(errs, obj, op, []string{"resource_uuid"})
		}
		if v, ok := obj["resource_uuid"]; ok {
			checkResourceUUID(errs, v, op+"/resource_uuid")
			if objectType != "resource" {
				*errs = append(*errs, diag.Diagnostic{
					Code: "SPEC_SCHEMA", Stage: "schema", Pointer: op + "/resource_uuid",
					Message: "resource_uuid requires object type resource",
				})
			}
		}
		if v, ok := obj["material_resource_uuid"]; ok {
			checkResourceUUID(errs, v, op+"/material_resource_uuid")
		}
		if v, ok := obj["location"]; ok {
			checkVec3(errs, v, op+"/location")
		}
		if v, ok := obj["rotation_euler_deg"]; ok {
			checkVec3(errs, v, op+"/rotation_euler_deg")
		}
		if v, ok := obj["scale"]; ok {
			checkVec3(errs, v, op+"/scale")
		}
		if v, ok := obj["material"]; ok {
			mobj, ok := decodeObject(errs, v, op+"/material")
			if ok {
				requireKeys(errs, mobj, op+"/material", []string{"base_color"})
				if r, ok := mobj["roughness"]; ok {
					checkNumber(errs, r, op+"/material/roughness")
				}
			}
		}
	}
}

func checkAnimationJSON(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	for i, item := range items {
		tp := fmt.Sprintf("%s/%d", ptr, i)
		obj, ok := decodeObject(errs, item, tp)
		if !ok {
			continue
		}
		requireKeys(errs, obj, tp, []string{"target_id", "property", "keys"})
		if kv, ok := obj["keys"]; ok {
			keys, ok := decodeArray(errs, kv, tp+"/keys")
			if !ok {
				continue
			}
			for j, kitem := range keys {
				kp := fmt.Sprintf("%s/keys/%d", tp, j)
				kobj, ok := decodeObject(errs, kitem, kp)
				if !ok {
					continue
				}
				requireKeys(errs, kobj, kp, []string{"frame", "value"})
				if fv, ok := kobj["frame"]; ok {
					checkInt(errs, fv, kp+"/frame")
				}
			}
		}
	}
}

func requireKeys(errs *diag.ErrorList, obj map[string]json.RawMessage, ptr string, keys []string) {
	for _, k := range keys {
		v, ok := obj[k]
		if !ok || isJSONNull(v) {
			*errs = append(*errs, diag.Diagnostic{
				Code:    "SPEC_REQUIRED",
				Stage:   "schema",
				Pointer: ptr + "/" + escapePointer(k),
				Message: fmt.Sprintf("missing required field %q", k),
			})
		}
	}
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func decodeObject(errs *diag.ErrorList, raw json.RawMessage, ptr string) (map[string]json.RawMessage, bool) {
	if isJSONNull(raw) {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected JSON object",
		})
		return nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected JSON object",
		})
		return nil, false
	}
	return obj, true
}

func decodeArray(errs *diag.ErrorList, raw json.RawMessage, ptr string) ([]json.RawMessage, bool) {
	if isJSONNull(raw) {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected JSON array",
		})
		return nil, false
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected JSON array",
		})
		return nil, false
	}
	return items, true
}

func checkVec3(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	if len(items) != 3 {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_ARRAY_LENGTH",
			Stage:   "schema",
			Pointer: ptr,
			Message: fmt.Sprintf("expected array of length 3, got %d", len(items)),
		})
		return
	}
	for i, item := range items {
		checkNumber(errs, item, fmt.Sprintf("%s/%d", ptr, i))
	}
}

func checkIntArrayLen(errs *diag.ErrorList, raw json.RawMessage, ptr string, want int) {
	items, ok := decodeArray(errs, raw, ptr)
	if !ok {
		return
	}
	if len(items) != want {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_ARRAY_LENGTH",
			Stage:   "schema",
			Pointer: ptr,
			Message: fmt.Sprintf("expected array of length %d, got %d", want, len(items)),
		})
		return
	}
	for i, item := range items {
		checkInt(errs, item, fmt.Sprintf("%s/%d", ptr, i))
	}
}

func checkNumber(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected number",
		})
		return
	}
	num, ok := tok.(json.Number)
	if !ok {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected number",
		})
		return
	}
	f, err := num.Float64()
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_NONFINITE_NUMBER",
			Stage:   "schema",
			Pointer: ptr,
			Message: "non-finite or invalid number",
		})
	}
}

func checkInt(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected integer",
		})
		return
	}
	num, ok := tok.(json.Number)
	if !ok {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected integer",
		})
		return
	}
	if _, err := strconv.ParseInt(num.String(), 10, 64); err == nil {
		return
	}
	f, err := num.Float64()
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected integer",
		})
	}
}

func checkBool(errs *diag.ErrorList, raw json.RawMessage, ptr string) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected boolean",
		})
		return
	}
	if _, ok := tok.(bool); !ok {
		*errs = append(*errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA",
			Stage:   "schema",
			Pointer: ptr,
			Message: "expected boolean",
		})
	}
}
