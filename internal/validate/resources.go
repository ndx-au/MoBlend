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
		id, pointer    string
		types          []string
		materialTarget *spec.Object
	}
	var bindings []binding
	for i, o := range d.Objects {
		if o.Type == "resource" && o.ResourceUUID != "" {
			id := strings.ToLower(o.ResourceUUID)
			d.Objects[i].ResourceUUID = id
			bindings = append(bindings, binding{id: id, pointer: fmt.Sprintf("/objects/%d/resource_uuid", i), types: []string{"mesh", "collection"}})
		}
		if o.MaterialResourceUUID != "" {
			id := strings.ToLower(o.MaterialResourceUUID)
			d.Objects[i].MaterialResourceUUID = id
			bindings = append(bindings, binding{
				id: id, pointer: fmt.Sprintf("/objects/%d/material_resource_uuid", i),
				types: []string{"material", "texture_set"}, materialTarget: &d.Objects[i],
			})
		}
	}
	if d.Scene.WorldHDRI != nil && d.Scene.WorldHDRI.ResourceUUID != "" {
		id := strings.ToLower(d.Scene.WorldHDRI.ResourceUUID)
		d.Scene.WorldHDRI.ResourceUUID = id
		bindings = append(bindings, binding{id: id, pointer: "/scene/world_hdri/resource_uuid", types: []string{"hdri"}})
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
		case node.Resdef.AssetType == "texture_set" && targetKnownWithoutUV(b.materialTarget, graph):
			d.Code = "RESDEF_MISSING_UV"
			d.Message = fmt.Sprintf("object %q does not provide mesh UVs for texture set %s; use a native plane or an imported mesh with an active UV layer", b.materialTarget.ID, b.id)
		default:
			if problem := bindingPayloadProblem(node); problem != "" {
				d.Code = "RESDEF_BINDING_PAYLOAD"
				d.Message = fmt.Sprintf("resource UUID %q in %s: %s", b.id, filepath.Base(node.AbsPath), problem)
			}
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

func targetKnownWithoutUV(o *spec.Object, graph *resdef.Graph) bool {
	if o == nil {
		return false
	}
	switch o.Type {
	case "text", "asset":
		return true
	case "form":
		return o.Form != "plane"
	case "resource":
		// An appended collection is placed with an empty. For object
		// bindings and glTF files, Blender inspects the imported mesh.
		node := graph.ByUUID[o.ResourceUUID]
		if node == nil || !slices.ContainsFunc(node.Files, func(f resdef.ResolvedFile) bool {
			return f.Role == "primary" && strings.EqualFold(f.Format, "blend")
		}) {
			return false
		}
		if binding := node.Resdef.Bindings; binding != nil && binding.Blender != nil && binding.Blender.DatablockType != "" {
			return binding.Blender.DatablockType == "collection"
		}
		return node.Resdef.AssetType == "collection"
	}
	return false
}

func bindingPayloadProblem(node *resdef.ResolvedNode) string {
	// Validate only the roles consumed by this binding. Other files can be
	// companions or metadata for another tool and are still verified by LoadGraph.
	role := "primary"
	var formats []string
	switch node.Resdef.AssetType {
	case "mesh", "collection":
		formats = []string{"blend", "glb", "gltf"}
	case "material":
		formats = []string{"blend"}
	case "hdri":
		if slices.ContainsFunc(node.Files, func(f resdef.ResolvedFile) bool { return f.Role == "hdri" }) {
			role = "hdri"
		}
		formats = blenderStillFormats
	case "texture_set":
		haveTexture := false
		for _, textureRole := range []string{"texture_albedo", "texture_roughness", "texture_metallic", "texture_normal"} {
			found, problem := bindingRole(node.Files, textureRole, blenderStillFormats)
			if problem != "" {
				return problem
			}
			haveTexture = haveTexture || found
		}
		if !haveTexture {
			return "texture_set requires at least one of texture_albedo, texture_roughness, texture_metallic, or texture_normal"
		}
		return ""
	}
	found, problem := bindingRole(node.Files, role, formats)
	if problem != "" {
		return problem
	}
	if !found {
		if node.Resdef.AssetType == "hdri" {
			return "missing hdri or primary payload"
		}
		return fmt.Sprintf("missing %s payload", role)
	}
	return ""
}

// Still formats supported by Blender's image loader.
var blenderStillFormats = []string{
	"png", "jpg", "jpeg", "jpe", "j2c", "j2k", "jp2", "tga", "targa",
	"bmp", "cin", "dpx", "exr", "hdr", "pic", "tiff", "tif", "webp", "sgi", "rgb", "rgba", "bw",
}

func bindingRole(files []resdef.ResolvedFile, role string, formats []string) (found bool, problem string) {
	for _, file := range files {
		if file.Role != role {
			continue
		}
		if found {
			return true, fmt.Sprintf("multiple %s payloads are ambiguous", role)
		}
		if !slices.Contains(formats, strings.ToLower(file.Format)) {
			return true, fmt.Sprintf("unsupported %s payload format %q for %s", role, file.Format, file.Path)
		}
		found = true
	}
	return found, ""
}
