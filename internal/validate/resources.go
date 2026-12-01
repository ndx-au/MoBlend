package validate

import (
	"fmt"
	"path/filepath"
	"sort"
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
	needed := map[string]string{} // lower uuid -> expected category ("object"|"material"|"hdri")
	for i, o := range d.Objects {
		if o.Type == "resource" && o.ResourceUUID != "" {
			id := strings.ToLower(o.ResourceUUID)
			d.Objects[i].ResourceUUID = id
			needed[id] = "object"
		}
		if o.MaterialResourceUUID != "" {
			id := strings.ToLower(o.MaterialResourceUUID)
			d.Objects[i].MaterialResourceUUID = id
			needed[id] = "material"
		}
	}
	if d.Scene.WorldHDRI != nil && d.Scene.WorldHDRI.ResourceUUID != "" {
		id := strings.ToLower(d.Scene.WorldHDRI.ResourceUUID)
		d.Scene.WorldHDRI.ResourceUUID = id
		needed[id] = "hdri"
	}

	if len(needed) == 0 && len(d.Resources) == 0 {
		return nil, nil
	}
	if len(needed) > 0 && len(d.Resources) == 0 {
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

	uuids := make([]string, 0, len(needed))
	for id := range needed {
		uuids = append(uuids, id)
	}
	sort.Strings(uuids)

	var errs diag.ErrorList
	for _, id := range uuids {
		role := needed[id]
		node, ok := graph.ByUUID[id]
		if !ok {
			errs = append(errs, diag.Diagnostic{
				Code:    "RESDEF_UNKNOWN_UUID",
				Stage:   "semantic",
				Message: fmt.Sprintf("referenced resource_uuid %q not found in loaded resources", id),
			})
			continue
		}
		if node.Resdef.Kind != "asset" {
			errs = append(errs, diag.Diagnostic{
				Code:    "RESDEF_NOT_ASSET",
				Stage:   "semantic",
				Message: fmt.Sprintf("resource_uuid %q has kind %q, expected \"asset\"", id, node.Resdef.Kind),
			})
			continue
		}
		at := node.Resdef.AssetType
		switch role {
		case "object":
			if at != "mesh" && at != "collection" {
				errs = append(errs, diag.Diagnostic{
					Code:    "RESDEF_WRONG_TYPE",
					Stage:   "semantic",
					Message: fmt.Sprintf("object resource_uuid %q has asset_type %q (expected mesh|collection)", id, at),
				})
			}
		case "material":
			if at != "material" && at != "texture_set" {
				errs = append(errs, diag.Diagnostic{
					Code:    "RESDEF_WRONG_TYPE",
					Stage:   "semantic",
					Message: fmt.Sprintf("material_resource_uuid %q has asset_type %q (expected material|texture_set)", id, at),
				})
			}
		case "hdri":
			if at != "hdri" {
				errs = append(errs, diag.Diagnostic{
					Code:    "RESDEF_WRONG_TYPE",
					Stage:   "semantic",
					Message: fmt.Sprintf("world_hdri resource_uuid %q has asset_type %q (expected hdri)", id, at),
				})
			}
		}
	}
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
