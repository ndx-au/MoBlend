package validate

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/spec"
)

var (
	idRe   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
	hexRe  = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func validID(id string) bool {
	return len(id) >= 1 && len(id) <= 64 && idRe.MatchString(id)
}

// Result is a normalized declaration plus any non-fatal notes (none in v1).
type Result struct {
	Decl spec.Declaration
}

// ParseAndValidate parses JSON and validates against the embedded catalogue.
// Does not launch Blender.
func ParseAndValidate(data []byte) (Result, error) {
	d, err := spec.Parse(data)
	if err != nil {
		return Result{}, err
	}
	cat, err := resources.LoadCatalogue()
	if err != nil {
		return Result{}, err
	}
	return Validate(d, cat)
}

// Validate checks versions, structure semantics, limits, and catalogue refs.
func Validate(d spec.Declaration, cat resources.Catalogue) (Result, error) {
	var errs diag.ErrorList

	if d.SchemaVersion != spec.SchemaVersion {
		errs = append(errs, diag.Diagnostic{
			Code:    "SPEC_SCHEMA_VERSION",
			Stage:   "schema",
			Pointer: "/schema_version",
			Message: fmt.Sprintf("unsupported schema_version %q", d.SchemaVersion),
			Hint:    fmt.Sprintf("use %q", spec.SchemaVersion),
		})
	}
	if d.AssetPackVersion != spec.AssetPackVersion {
		errs = append(errs, diag.Diagnostic{
			Code:    "SPEC_ASSET_PACK_VERSION",
			Stage:   "schema",
			Pointer: "/asset_pack_version",
			Message: fmt.Sprintf("unsupported asset_pack_version %q", d.AssetPackVersion),
			Hint:    fmt.Sprintf("use %q", spec.AssetPackVersion),
		})
	}

	errs = append(errs, checkScene(d, cat)...)
	errs = append(errs, checkCamera(d)...)
	errs = append(errs, checkLights(d)...)
	errs = append(errs, checkObjects(d, cat)...)
	errs = append(errs, checkGroups(d)...)
	errs = append(errs, checkAnimation(d)...)

	if len(errs) > 0 {
		return Result{}, errs
	}
	return Result{Decl: normalize(d)}, nil
}

func checkScene(d spec.Declaration, cat resources.Catalogue) diag.ErrorList {
	var errs diag.ErrorList
	s := d.Scene
	if s.FrameStart < 0 {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_FRAME_RANGE", Stage: "semantic", Pointer: "/scene/frame_start",
			Message: "frame_start must be >= 0",
		})
	}
	if s.FrameEnd < 0 {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_FRAME_RANGE", Stage: "semantic", Pointer: "/scene/frame_end",
			Message: "frame_end must be >= 0",
		})
	}
	if s.FrameEnd < s.FrameStart {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_FRAME_RANGE", Stage: "semantic", Pointer: "/scene/frame_end",
			Message: "frame_end must be >= frame_start",
		})
	}
	span := s.FrameEnd - s.FrameStart + 1
	if span > spec.MaxFrameSpan {
		errs = append(errs, diag.Diagnostic{
			Code: "LIM_FRAME_SPAN", Stage: "semantic", Pointer: "/scene/frame_end",
			Message: fmt.Sprintf("frame span %d exceeds %d", span, spec.MaxFrameSpan),
		})
	}
	if s.FPS < 1 || s.FPS > 120 {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_FPS", Stage: "semantic", Pointer: "/scene/fps",
			Message: "fps out of range",
		})
	}
	for i, edge := range s.Resolution {
		if edge < 16 || edge > spec.MaxResolutionEdge {
			errs = append(errs, diag.Diagnostic{
				Code: "LIM_RESOLUTION", Stage: "semantic",
				Pointer: fmt.Sprintf("/scene/resolution/%d", i),
				Message: "resolution edge out of limits",
			})
		}
	}
	if engine := s.RenderEngine(); engine != spec.EngineCycles && engine != spec.EngineEEVEE {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_RENDER_ENGINE", Stage: "semantic", Pointer: "/scene/engine",
			Message: "engine must be CYCLES or BLENDER_EEVEE",
		})
	}
	if s.Samples < 1 || s.Samples > spec.MaxSamples {
		errs = append(errs, diag.Diagnostic{
			Code: "LIM_SAMPLES", Stage: "semantic", Pointer: "/scene/samples",
			Message: "samples out of limits",
		})
	}
	if s.WorldColor != "" && !hexRe.MatchString(s.WorldColor) {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_COLOR", Stage: "semantic", Pointer: "/scene/world_color",
			Message: "world_color must be #RRGGBB",
		})
	}
	if hdri := s.WorldHDRI; hdri != nil {
		const ptr = "/scene/world_hdri"
		if hdri.ResourceUUID != "" {
			if !uuidRe.MatchString(hdri.ResourceUUID) {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_RESOURCE_UUID", Stage: "semantic", Pointer: ptr + "/resource_uuid",
					Message: fmt.Sprintf("invalid resource_uuid %q", hdri.ResourceUUID),
				})
			}
		} else {
			asset := cat.ByID[hdri.AssetID]
			if _, err := resources.WorldHDRIBytes(asset); err != nil {
				errs = append(errs, diag.Diagnostic{
					Code: "CAT_WORLD_HDRI", Stage: "semantic", Pointer: ptr + "/asset_id",
					Message: fmt.Sprintf("unavailable world HDRI %q", hdri.AssetID),
				})
			}
		}
		if _, finite := asFiniteNumber(hdri.Rotation); !finite || hdri.Rotation < -360 || hdri.Rotation > 360 {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_WORLD_ROTATION", Stage: "semantic", Pointer: ptr + "/rotation_deg",
				Message: "rotation_deg must be finite and in [-360, 360]",
			})
		}
		if hdri.Strength != nil {
			value, finite := asFiniteNumber(*hdri.Strength)
			if !finite || value < 0 || value > 16 {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_WORLD_STRENGTH", Stage: "semantic", Pointer: ptr + "/strength",
					Message: "strength must be finite and in [0, 16]",
				})
			}
		}
	}
	return errs
}

func checkCamera(d spec.Declaration) diag.ErrorList {
	var errs diag.ErrorList
	if !validID(d.Camera.ID) {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_ID", Stage: "semantic", Pointer: "/camera/id",
			Message: "invalid id",
		})
	}
	if d.Camera.FocalLengthMM != nil {
		f := *d.Camera.FocalLengthMM
		if f <= 0 || f > 500 || math.IsNaN(f) || math.IsInf(f, 0) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_CAMERA_FOCAL", Stage: "semantic", Pointer: "/camera/focal_length_mm",
				Message: "focal_length_mm out of range",
			})
		}
	}
	return errs
}

func checkLights(d spec.Declaration) diag.ErrorList {
	var errs diag.ErrorList
	if len(d.Lights) > spec.MaxLights {
		errs = append(errs, diag.Diagnostic{
			Code: "LIM_LIGHTS", Stage: "semantic", Pointer: "/lights",
			Message: fmt.Sprintf("more than %d lights", spec.MaxLights),
		})
	}
	seen := map[string]struct{}{d.Camera.ID: {}}
	for i, l := range d.Lights {
		p := fmt.Sprintf("/lights/%d", i)
		if !validID(l.ID) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_ID", Stage: "semantic", Pointer: p + "/id", Message: "invalid id",
			})
		}
		if _, dup := seen[l.ID]; dup {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_DUPLICATE_ID", Stage: "semantic", Pointer: p + "/id",
				Message: fmt.Sprintf("duplicate id %q", l.ID),
			})
		}
		seen[l.ID] = struct{}{}
		switch l.Type {
		case "AREA", "SUN", "POINT":
		default:
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_LIGHT_TYPE", Stage: "semantic", Pointer: p + "/type",
				Message: "unsupported light type",
			})
		}
		if l.Energy < 0 {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_LIGHT_ENERGY", Stage: "semantic", Pointer: p + "/energy",
				Message: "energy must be >= 0",
			})
		}
		if l.Color != "" && !hexRe.MatchString(l.Color) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_COLOR", Stage: "semantic", Pointer: p + "/color",
				Message: "color must be #RRGGBB",
			})
		}
		if l.Size != nil {
			sz := *l.Size
			if sz <= 0 || math.IsNaN(sz) || math.IsInf(sz, 0) {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_LIGHT_SIZE", Stage: "semantic", Pointer: p + "/size",
					Message: "size must be > 0",
				})
			}
		}
	}
	return errs
}

func checkObjects(d spec.Declaration, cat resources.Catalogue) diag.ErrorList {
	var errs diag.ErrorList
	if len(d.Objects) == 0 {
		errs = append(errs, diag.Diagnostic{
			Code: "SEM_OBJECTS_EMPTY", Stage: "semantic", Pointer: "/objects",
			Message: "at least one object is required",
		})
	}
	if len(d.Objects) > spec.MaxObjects {
		errs = append(errs, diag.Diagnostic{
			Code: "LIM_OBJECTS", Stage: "semantic", Pointer: "/objects",
			Message: fmt.Sprintf("object usage %d exceeds maximum %d", len(d.Objects), spec.MaxObjects),
		})
	}
	seen := map[string]struct{}{d.Camera.ID: {}}
	for _, l := range d.Lights {
		seen[l.ID] = struct{}{}
	}
	for i, o := range d.Objects {
		p := fmt.Sprintf("/objects/%d", i)
		if !validID(o.ID) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_ID", Stage: "semantic", Pointer: p + "/id", Message: "invalid id",
			})
		}
		if _, dup := seen[o.ID]; dup {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_DUPLICATE_ID", Stage: "semantic", Pointer: p + "/id",
				Message: fmt.Sprintf("duplicate id %q", o.ID),
			})
		}
		seen[o.ID] = struct{}{}

		switch o.Type {
		case "text":
			if o.Text == "" {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_TEXT_REQUIRED", Stage: "semantic", Pointer: p + "/text",
					Message: "text objects require text",
				})
			}
			if utf8.RuneCountInString(o.Text) > spec.MaxTextRunes {
				errs = append(errs, diag.Diagnostic{
					Code: "LIM_TEXT_LENGTH", Stage: "semantic", Pointer: p + "/text",
					Message: "text exceeds max length",
				})
			}
		case "form":
			switch o.Form {
			case "cube", "plane", "cylinder", "triangular_prism":
			default:
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_FORM", Stage: "semantic", Pointer: p + "/form",
					Message: "unsupported form",
				})
			}
		case "asset":
			if o.AssetID == "" {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_ASSET_REQUIRED", Stage: "semantic", Pointer: p + "/asset_id",
					Message: "asset objects require asset_id",
				})
				break
			}
			asset, ok := cat.ByID[o.AssetID]
			if !ok || asset.Type == "world_hdri" {
				errs = append(errs, diag.Diagnostic{
					Code: "CAT_UNKNOWN_ASSET", Stage: "semantic", Pointer: p + "/asset_id",
					Message: fmt.Sprintf("unknown asset_id %q", o.AssetID),
					Hint:    "use blendctl assets list",
				})
			} else {
				errs = append(errs, checkAssetParams(p, asset, o.Params)...)
			}
		case "resource":
			if !uuidRe.MatchString(o.ResourceUUID) {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_RESOURCE_UUID", Stage: "semantic", Pointer: p + "/resource_uuid",
					Message: fmt.Sprintf("resource objects require valid resource_uuid, got %q", o.ResourceUUID),
				})
			}
		default:
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_OBJECT_TYPE", Stage: "semantic", Pointer: p + "/type",
				Message: "unsupported object type",
			})
		}
		if o.MaterialResourceUUID != "" && !uuidRe.MatchString(o.MaterialResourceUUID) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_RESOURCE_UUID", Stage: "semantic", Pointer: p + "/material_resource_uuid",
				Message: fmt.Sprintf("invalid material_resource_uuid %q", o.MaterialResourceUUID),
			})
		}
		if o.Material != nil && !hexRe.MatchString(o.Material.BaseColor) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_COLOR", Stage: "semantic", Pointer: p + "/material/base_color",
				Message: "base_color must be #RRGGBB",
			})
		}
		if o.Material != nil && o.Material.Roughness != nil {
			r := *o.Material.Roughness
			if r < 0 || r > 1 {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_ROUGHNESS", Stage: "semantic", Pointer: p + "/material/roughness",
					Message: "roughness must be in [0,1]",
				})
			}
		}
	}
	return errs
}

func checkAssetParams(objPtr string, asset resources.Asset, params map[string]any) diag.ErrorList {
	if len(params) == 0 {
		return nil
	}
	var errs diag.ErrorList
	byName := make(map[string]resources.AssetInput, len(asset.Inputs))
	for _, inp := range asset.Inputs {
		byName[inp.Name] = inp
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		pp := fmt.Sprintf("%s/params/%s", objPtr, escapePointer(k))
		inp, ok := byName[k]
		if !ok {
			errs = append(errs, diag.Diagnostic{
				Code:    "CAT_UNKNOWN_PARAM",
				Stage:   "semantic",
				Pointer: pp,
				Message: fmt.Sprintf("unknown param %q for asset %q", k, asset.ID),
			})
			continue
		}
		v := params[k]
		switch inp.ValueType {
		case "integer":
			f, ok := asFiniteNumber(v)
			if !ok || math.Trunc(f) != f {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_TYPE",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q must be an integer", k),
				})
				continue
			}
			errs = append(errs, checkBounds(pp, k, f, inp.Min, inp.Max)...)
		case "number":
			f, ok := asFiniteNumber(v)
			if !ok {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_TYPE",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q must be a number", k),
				})
				continue
			}
			errs = append(errs, checkBounds(pp, k, f, inp.Min, inp.Max)...)
		case "number_array":
			arr, ok := v.([]any)
			if !ok {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_TYPE",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q must be an array of numbers", k),
				})
				continue
			}
			if inp.MinItems != nil && len(arr) < *inp.MinItems {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_LENGTH",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q length %d is below minimum %d", k, len(arr), *inp.MinItems),
				})
			}
			if inp.MaxItems != nil && len(arr) > *inp.MaxItems {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_LENGTH",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q length %d exceeds maximum %d", k, len(arr), *inp.MaxItems),
				})
			}
			for i, elem := range arr {
				ep := fmt.Sprintf("%s/%d", pp, i)
				f, ok := asFiniteNumber(elem)
				if !ok {
					errs = append(errs, diag.Diagnostic{
						Code:    "CAT_PARAM_TYPE",
						Stage:   "semantic",
						Pointer: ep,
						Message: fmt.Sprintf("element %d of param %q must be a number", i, k),
					})
					continue
				}
				errs = append(errs, checkBounds(ep, k, f, inp.Min, inp.Max)...)
			}
		case "string":
			if _, ok := v.(string); !ok {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_TYPE",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q must be a string", k),
				})
			}
		case "boolean":
			if _, ok := v.(bool); !ok {
				errs = append(errs, diag.Diagnostic{
					Code:    "CAT_PARAM_TYPE",
					Stage:   "semantic",
					Pointer: pp,
					Message: fmt.Sprintf("param %q must be a boolean", k),
				})
			}
		}
	}
	if asset.ID == "block_row" {
		if heights, ok := params["heights"].([]any); ok {
			count := float64(5)
			if value, ok := asFiniteNumber(params["count"]); ok {
				count = value
			}
			if count != float64(len(heights)) {
				errs = append(errs, diag.Diagnostic{
					Code: "CAT_PARAM_LENGTH", Stage: "semantic", Pointer: objPtr + "/params/heights",
					Message: "heights must contain one value per block",
				})
			}
		}
	}
	return errs
}

func asFiniteNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

func checkBounds(ptr, name string, f float64, minVal, maxVal *float64) diag.ErrorList {
	var errs diag.ErrorList
	if minVal != nil && f < *minVal {
		errs = append(errs, diag.Diagnostic{
			Code:    "CAT_PARAM_RANGE",
			Stage:   "semantic",
			Pointer: ptr,
			Message: fmt.Sprintf("param %q value %v is below minimum %v", name, f, *minVal),
		})
	}
	if maxVal != nil && f > *maxVal {
		errs = append(errs, diag.Diagnostic{
			Code:    "CAT_PARAM_RANGE",
			Stage:   "semantic",
			Pointer: ptr,
			Message: fmt.Sprintf("param %q value %v exceeds maximum %v", name, f, *maxVal),
		})
	}
	return errs
}

func escapePointer(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	s = strings.ReplaceAll(s, "/", "~1")
	return s
}

func checkGroups(d spec.Declaration) diag.ErrorList {
	var errs diag.ErrorList
	add := func(code, ptr, message string) {
		errs = append(errs, diag.Diagnostic{Code: code, Stage: "semantic", Pointer: ptr, Message: message})
	}
	if len(d.Groups) > spec.MaxGroups {
		add("LIM_GROUPS", "/groups", fmt.Sprintf("group usage %d exceeds maximum %d", len(d.Groups), spec.MaxGroups))
	}
	ids := map[string]bool{d.Camera.ID: true}
	for _, light := range d.Lights {
		ids[light.ID] = true
	}
	objects := map[string]bool{}
	for _, obj := range d.Objects {
		ids[obj.ID] = true
		objects[obj.ID] = true
	}
	parents := map[string]string{}
	for i, g := range d.Groups {
		p := fmt.Sprintf("/groups/%d", i)
		if !validID(g.ID) {
			add("SEM_ID", p+"/id", "invalid id")
		}
		if ids[g.ID] {
			add("SEM_DUPLICATE_ID", p+"/id", fmt.Sprintf("duplicate id %q", g.ID))
		}
		ids[g.ID] = true
		if len(g.Members) < 1 || len(g.Members) > spec.MaxObjects {
			add("SEM_GROUP_MEMBERS", p+"/members", fmt.Sprintf("group requires 1 to %d object members", spec.MaxObjects))
		}
		for j, id := range g.Members {
			ptr := fmt.Sprintf("%s/members/%d", p, j)
			if !objects[id] {
				add("SEM_GROUP_MEMBER", ptr, fmt.Sprintf("%q is not an object", id))
				continue
			}
			if parent, exists := parents[id]; exists {
				add("SEM_GROUP_OVERLAP", ptr, fmt.Sprintf("object %q already belongs to group %q", id, parent))
			}
			parents[id] = g.ID
		}
		if g.Location != nil {
			for j, value := range g.Location {
				errs = append(errs, checkGroupComponent(fmt.Sprintf("%s/location/%d", p, j), "location", value)...)
			}
		}
		if g.RotationEulerDeg != nil {
			for j, value := range g.RotationEulerDeg {
				errs = append(errs, checkGroupComponent(fmt.Sprintf("%s/rotation_euler_deg/%d", p, j), "rotation_euler_deg", value)...)
			}
		}
	}
	return errs
}

func checkGroupComponent(pointer, property string, value float64) diag.ErrorList {
	limit := 1e6
	if property == "rotation_euler_deg" {
		limit = 3600
	}
	if _, finite := asFiniteNumber(value); finite && math.Abs(value) <= limit {
		return nil
	}
	return diag.ErrorList{{Code: "SEM_GROUP_TRANSFORM", Stage: "semantic", Pointer: pointer,
		Message: fmt.Sprintf("group %s component must be finite and within ±%g", property, limit)}}
}

func checkAnimation(d spec.Declaration) diag.ErrorList {
	var errs diag.ErrorList
	if len(d.Animation) > spec.MaxTracks {
		errs = append(errs, diag.Diagnostic{
			Code: "LIM_TRACKS", Stage: "semantic", Pointer: "/animation",
			Message: fmt.Sprintf("animation track usage %d exceeds maximum %d", len(d.Animation), spec.MaxTracks),
		})
	}
	ids := map[string]struct{}{d.Camera.ID: {}}
	objectIDs := map[string]struct{}{}
	for _, l := range d.Lights {
		ids[l.ID] = struct{}{}
	}
	for _, o := range d.Objects {
		ids[o.ID] = struct{}{}
		objectIDs[o.ID] = struct{}{}
	}
	groupIDs := map[string]bool{}
	for _, g := range d.Groups {
		ids[g.ID] = struct{}{}
		groupIDs[g.ID] = true
	}
	type trackKey struct{ target, prop, param string }
	seenTracks := map[trackKey]struct{}{}
	for i, t := range d.Animation {
		p := fmt.Sprintf("/animation/%d", i)
		_, targetExists := ids[t.TargetID]
		if !targetExists {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_TRACK_TARGET", Stage: "semantic", Pointer: p + "/target_id",
				Message: fmt.Sprintf("unknown target_id %q", t.TargetID),
			})
		}
		validProp := true
		switch t.Property {
		case "location", "rotation_euler_deg", "scale", "material.base_color", "material.roughness":
		default:
			validProp = false
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_TRACK_PROPERTY", Stage: "semantic", Pointer: p + "/property",
				Message: fmt.Sprintf("unsupported animation property %q", t.Property),
			})
		}
		if groupIDs[t.TargetID] && (t.ParamName != "" || (t.Property != "location" && t.Property != "rotation_euler_deg")) {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_GROUP_TRACK", Stage: "semantic", Pointer: p + "/property",
				Message: "group tracks support only location and rotation_euler_deg",
			})
		} else if targetExists && strings.HasPrefix(t.Property, "material.") {
			if _, isObj := objectIDs[t.TargetID]; !isObj {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_TRACK_TARGET_PROPERTY", Stage: "semantic", Pointer: p + "/target_id",
					Message: fmt.Sprintf("property %q requires an object target, not camera/light %q", t.Property, t.TargetID),
				})
			}
		}
		interp := t.Interpolation
		if interp == "" {
			interp = "linear"
		}
		switch interp {
		case "step", "linear", "ease_in_out":
		default:
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_INTERPOLATION", Stage: "semantic", Pointer: p + "/interpolation",
				Message: "unsupported interpolation",
			})
		}
		if len(t.Keys) == 0 || len(t.Keys) > spec.MaxKeysPerTrack {
			errs = append(errs, diag.Diagnostic{
				Code: "LIM_KEYS", Stage: "semantic", Pointer: p + "/keys",
				Message: "key count out of limits",
			})
		}
		frames := map[int]struct{}{}
		for j, k := range t.Keys {
			kp := fmt.Sprintf("%s/keys/%d", p, j)
			if k.Frame < d.Scene.FrameStart || k.Frame > d.Scene.FrameEnd {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_KEY_FRAME", Stage: "semantic", Pointer: kp + "/frame",
					Message: "key frame outside scene range",
				})
			}
			if _, dup := frames[k.Frame]; dup {
				errs = append(errs, diag.Diagnostic{
					Code: "SEM_DUPLICATE_KEYFRAME", Stage: "semantic", Pointer: kp + "/frame",
					Message: "duplicate keyframe time on track",
				})
			}
			frames[k.Frame] = struct{}{}
			if validProp {
				errs = append(errs, checkKeyValue(kp+"/value", t.Property, k.Value)...)
				if groupIDs[t.TargetID] && (t.Property == "location" || t.Property == "rotation_euler_deg") {
					if components, ok := k.Value.([]any); ok {
						for axis, component := range components {
							if number, finite := asFiniteNumber(component); finite {
								errs = append(errs, checkGroupComponent(fmt.Sprintf("%s/value/%d", kp, axis), t.Property, number)...)
							}
						}
					}
				}
			}
		}
		tk := trackKey{t.TargetID, t.Property, t.ParamName}
		if _, dup := seenTracks[tk]; dup {
			errs = append(errs, diag.Diagnostic{
				Code: "SEM_CONFLICTING_TRACK", Stage: "semantic", Pointer: p,
				Message: "conflicting track for same target/property",
			})
		}
		seenTracks[tk] = struct{}{}
	}
	return errs
}

func checkKeyValue(ptr, prop string, v any) diag.ErrorList {
	var errs diag.ErrorList
	switch prop {
	case "location", "rotation_euler_deg", "scale":
		arr, ok := v.([]any)
		if !ok || len(arr) != 3 {
			return diag.ErrorList{{
				Code:    "SEM_KEY_VALUE",
				Stage:   "semantic",
				Pointer: ptr,
				Message: fmt.Sprintf("property %q key value must be a 3-element number array", prop),
			}}
		}
		for i, elem := range arr {
			if _, ok := asFiniteNumber(elem); !ok {
				errs = append(errs, diag.Diagnostic{
					Code:    "SEM_KEY_VALUE",
					Stage:   "semantic",
					Pointer: fmt.Sprintf("%s/%d", ptr, i),
					Message: fmt.Sprintf("property %q key value element %d must be a finite number", prop, i),
				})
			}
		}
	case "material.base_color":
		s, ok := v.(string)
		if !ok || !hexRe.MatchString(s) {
			return diag.ErrorList{{
				Code:    "SEM_KEY_VALUE",
				Stage:   "semantic",
				Pointer: ptr,
				Message: "property \"material.base_color\" key value must be #RRGGBB",
			}}
		}
	case "material.roughness":
		f, ok := asFiniteNumber(v)
		if !ok || f < 0 || f > 1 {
			return diag.ErrorList{{
				Code:    "SEM_KEY_VALUE",
				Stage:   "semantic",
				Pointer: ptr,
				Message: "property \"material.roughness\" key value must be a number in [0,1]",
			}}
		}
	}
	return errs
}

func normalize(d spec.Declaration) spec.Declaration {
	if d.Scene.Engine == spec.EngineCycles {
		d.Scene.Engine = ""
	}
	if hdri := d.Scene.WorldHDRI; hdri != nil {
		resolved := *hdri
		if resolved.Strength == nil {
			strength := 1.0
			resolved.Strength = &strength
		}
		d.Scene.WorldHDRI = &resolved
	}
	if d.Scene.WorldColor == "" {
		d.Scene.WorldColor = "#1A1A1A"
	}
	if d.Camera.FocalLengthMM == nil {
		f := 50.0
		d.Camera.FocalLengthMM = &f
	}
	for i := range d.Lights {
		if d.Lights[i].Color == "" {
			d.Lights[i].Color = "#FFFFFF"
		}
	}
	for i := range d.Objects {
		o := &d.Objects[i]
		if o.Location == nil {
			v := [3]float64{0, 0, 0}
			o.Location = &v
		}
		if o.RotationEulerDeg == nil {
			v := [3]float64{0, 0, 0}
			o.RotationEulerDeg = &v
		}
		if o.Scale == nil {
			v := [3]float64{1, 1, 1}
			o.Scale = &v
		}
		if o.Material == nil {
			r := 0.4
			o.Material = &spec.Material{BaseColor: "#4A90D9", Roughness: &r}
		} else if o.Material.Roughness == nil {
			r := 0.4
			o.Material.Roughness = &r
		}
	}
	for i := range d.Animation {
		if d.Animation[i].Interpolation == "" {
			d.Animation[i].Interpolation = "linear"
		}
	}
	return d
}
