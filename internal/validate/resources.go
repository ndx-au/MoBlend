package validate

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resdef"
	"github.com/ndx-au/MoBlend/internal/spec"
)

// ResolveDeclarationResources loads any *.res.json roots declared on d, verifies
// all referenced resource_uuid / material_resource_uuid / world_hdri.resource_uuid
// entries, populates d.ResolvedResources (canonical, path-free), clears d.Resources
// so local paths never leak into scene_data.json, and returns the runtime resource map.
func ResolveDeclarationResources(d *spec.Declaration, baseDir string, extraRoots []string) (map[string]map[string]string, error) {
	type binding struct {
		id, pointer string
		types       []string
	}
	var bindings []binding
	for i, o := range d.Objects {
		if o.Type == "resource" && o.ResourceUUID != "" {
			id := strings.ToLower(o.ResourceUUID)
			d.Objects[i].ResourceUUID = id
			bindings = append(bindings, binding{id, fmt.Sprintf("/objects/%d/resource_uuid", i), []string{"mesh", "collection"}})
		}
		if o.MaterialResourceUUID != "" {
			id := strings.ToLower(o.MaterialResourceUUID)
			d.Objects[i].MaterialResourceUUID = id
			bindings = append(bindings, binding{id, fmt.Sprintf("/objects/%d/material_resource_uuid", i), []string{"material", "texture_set"}})
		}
	}
	if d.Scene.WorldHDRI != nil && d.Scene.WorldHDRI.ResourceUUID != "" {
		id := strings.ToLower(d.Scene.WorldHDRI.ResourceUUID)
		d.Scene.WorldHDRI.ResourceUUID = id
		bindings = append(bindings, binding{id, "/scene/world_hdri/resource_uuid", []string{"hdri"}})
	}

	if len(bindings) == 0 && len(d.Resources) == 0 {
		return nil, nil
	}
	if len(bindings) > 0 && len(d.Resources) == 0 {
		return nil, diag.ErrorList{{
			Code:    "RESDEF_MISSING_ROOTS",
			Stage:   "semantic",
			Pointer: "/resources",
			Message: "declaration references resource_uuid but declares no resources roots",
		}}
	}

	allowed := make([]string, 0, 1+len(extraRoots))
	if baseDir != "" {
		allowed = append(allowed, baseDir)
	}
	allowed = append(allowed, extraRoots...)

	rootPaths := make([]string, 0, len(d.Resources))
	for _, r := range d.Resources {
		if filepath.IsAbs(r) {
			rootPaths = append(rootPaths, r)
		} else {
			rootPaths = append(rootPaths, filepath.Join(baseDir, filepath.FromSlash(r)))
		}
	}

	graph, err := resdef.LoadGraph(rootPaths, resdef.Options{
		AllowedRoots: allowed,
		VerifyHashes: true,
	})
	if err != nil {
		return nil, err
	}

	used := make(map[string]bool)
	var uuids []string
	var errs diag.ErrorList
	for _, b := range bindings {
		node, ok := graph.ByUUID[b.id]
		d := diag.Diagnostic{Stage: "semantic", Pointer: b.pointer}
		switch {
		case !ok:
			d.Code = "RESDEF_UNKNOWN_UUID"
			d.Message = fmt.Sprintf("referenced UUID %q not found in loaded resources", b.id)
		case node.Resdef.Kind != "asset":
			d.Code = "RESDEF_NOT_ASSET"
			d.Message = fmt.Sprintf("resource UUID %q has kind %q, expected asset", b.id, node.Resdef.Kind)
		case !slices.Contains(b.types, node.Resdef.AssetType):
			d.Code = "RESDEF_WRONG_TYPE"
			d.Message = fmt.Sprintf("resource UUID %q has asset_type %q (expected %s)", b.id, node.Resdef.AssetType, strings.Join(b.types, " or "))
		}
		if d.Code != "" {
			errs = append(errs, d)
		} else if !used[b.id] {
			used[b.id] = true
			uuids = append(uuids, b.id)
		}
	}
	slices.Sort(uuids)
	if len(errs) > 0 {
		return nil, errs
	}

	canonical, err := graph.CanonicalResources(uuids)
	if err != nil {
		return nil, err
	}
	d.ResolvedResources = canonical
	d.Resources = nil // keep local relative paths out of deterministic scene_data.json
	return graph.RuntimeResourceMap(uuids), nil
}
