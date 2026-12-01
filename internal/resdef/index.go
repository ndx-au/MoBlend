package resdef

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// NewUUIDv4 generates a random RFC 4122 v4 UUID string.
func NewUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// BuildIndex walks dir for *.res.json files and returns a compact, sorted catalog index.
func BuildIndex(dir string) ([]CatalogEntry, error) {
	absRoot, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var entries []CatalogEntry
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".res.json") {
			return nil
		}
		data, err := readBoundedFile(path, MaxResdefBytes)
		if err != nil {
			return err
		}
		doc, err := DecodeAndValidate(data, path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			rel = path
		}
		ce := catalogEntry(doc, filepath.ToSlash(rel))
		entries = append(entries, ce)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Path != entries[j].Path {
			return entries[i].Path < entries[j].Path
		}
		return entries[i].ID < entries[j].ID
	})
	return entries, nil
}

type provenanceSource struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type provenanceSources struct {
	Provider *provenanceSource `json:"provider,omitempty"`
	License  *provenanceSource `json:"license,omitempty"`
}

type RootedCatalogEntry struct {
	CatalogEntry
	Provider          string            `json:"provider,omitempty"`
	ProvenanceSources provenanceSources `json:"provenance_sources"`
}

// BuildRootedIndex resolves exactly one context, so a shared leaf can inherit
// different provenance when queried through different roots.
func BuildRootedIndex(file string, roots []string) ([]RootedCatalogEntry, error) {
	graph, err := LoadGraph([]string{file}, Options{AllowedRoots: roots, metadataOnly: true})
	if err != nil {
		return nil, err
	}
	entries := make([]RootedCatalogEntry, 0, len(graph.Order))
	for _, id := range graph.Order {
		node := graph.ByUUID[id]
		entry := RootedCatalogEntry{
			CatalogEntry:      catalogEntry(node.Resdef, filepath.ToSlash(node.AbsPath)),
			ProvenanceSources: node.provenanceSources,
		}
		if node.Resdef.Provenance != nil {
			entry.Provider = node.Resdef.Provenance.Provider
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func catalogEntry(doc Resdef, path string) CatalogEntry {
	ce := CatalogEntry{
		ID:         strings.ToLower(doc.ID),
		Kind:       doc.Kind,
		AssetType:  doc.AssetType,
		Name:       doc.Name,
		Summary:    doc.Summary,
		Category:   doc.Category,
		Tags:       doc.Tags,
		AgentNotes: doc.AgentNotes,
		Path:       path,
	}
	if doc.Spatial != nil {
		ce.DimensionsM = doc.Spatial.DimensionsM
		ce.Origin = doc.Spatial.Origin
	}
	if doc.Provenance != nil && doc.Provenance.License != nil {
		ce.License = doc.Provenance.License.SPDX
	}
	return ce
}

// CanonicalResources converts referenced UUIDs into deterministic, path-free
// descriptors suitable for embedding in scene_data.json.
func (g *Graph) CanonicalResources(uuids []string) (map[string]CanonicalResource, error) {
	out := make(map[string]CanonicalResource, len(uuids))
	for _, raw := range uuids {
		id := strings.ToLower(raw)
		node, ok := g.ByUUID[id]
		if !ok {
			return nil, fmt.Errorf("unknown resource UUID %q", raw)
		}
		files := make([]CanonicalFile, 0, len(node.Files))
		for _, f := range node.Files {
			files = append(files, CanonicalFile{
				Role:   f.Role,
				Format: f.Format,
				SHA256: f.SHA256,
			})
		}
		out[id] = CanonicalResource{
			ID:        id,
			Name:      node.Resdef.Name,
			AssetType: node.Resdef.AssetType,
			Bindings:  node.Resdef.Bindings,
			Files:     files,
		}
	}
	return out, nil
}

// RuntimeResourceMap builds the runtime UUID -> role -> absolute file path map
// passed to apply_scene.py via --resource-map (never embedded in scene_data.json).
func (g *Graph) RuntimeResourceMap(uuids []string) map[string]map[string]string {
	out := make(map[string]map[string]string, len(uuids))
	for _, raw := range uuids {
		id := strings.ToLower(raw)
		node, ok := g.ByUUID[id]
		if !ok {
			continue
		}
		roles := make(map[string]string, len(node.Files))
		for _, f := range node.Files {
			roles[f.Role] = f.AbsPath
		}
		out[id] = roles
	}
	return out
}

const blendProbeScript = `
import bpy, json, mathutils
meshes = [o for o in bpy.data.objects if o.type == "MESH"]
res = {"datablock_type": "object", "datablock_name": "", "poly_count": 0, "material_slots": []}
if meshes:
    obj = meshes[0]
    res["datablock_name"] = obj.name
    res["poly_count"] = sum(len(o.data.polygons) for o in meshes)
    res["material_slots"] = sorted({m.name for o in meshes for m in o.data.materials if m})
    pts = [obj.matrix_world @ mathutils.Vector(c) for c in obj.bound_box]
    mn = [min(p[i] for p in pts) for i in range(3)]
    mx = [max(p[i] for p in pts) for i in range(3)]
    dims = [round(mx[i] - mn[i], 4) for i in range(3)]
    res["bounds_min"] = [round(v, 4) for v in mn]
    res["bounds_max"] = [round(v, 4) for v in mx]
    res["dimensions_m"] = dims
    res["origin"] = "base_center" if abs(mn[2]) < 0.01 else ("geometry_center" if abs(mn[2] + mx[2]) < 0.01 else "custom")
elif bpy.data.collections:
    res["datablock_type"] = "collection"
    res["datablock_name"] = bpy.data.collections[0].name
print("RESDEF_PROBE:" + json.dumps(res))
`

// InitSidecar generates a .res.json Resdef for assetPath, computing SHA-256 and
// optionally probing a .blend file with headless Blender for spatial/datablock metadata.
func InitSidecar(ctx context.Context, assetPath, blenderPath string, probe bool) (Resdef, error) {
	abs, err := filepath.Abs(assetPath)
	if err != nil {
		return Resdef{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Resdef{}, err
	}
	digest, err := fileSHA256(abs)
	if err != nil {
		return Resdef{}, err
	}
	id, err := NewUUIDv4()
	if err != nil {
		return Resdef{}, err
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(abs)), ".")
	stem := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	assetType := "mesh"
	role := "primary"
	switch ext {
	case "exr", "hdr":
		assetType = "hdri"
		role = "hdri"
	case "png", "jpg", "jpeg", "webp":
		assetType = "texture_set"
		role = "texture_albedo"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	doc := Resdef{
		ResdefVersion: Version,
		ID:            id,
		Kind:          "asset",
		AssetType:     assetType,
		Name:          stem,
		Version:       "1.0.0",
		Lifecycle: &Lifecycle{
			CreatedAt:  now,
			ModifiedAt: now,
			Generator:  "blendctl-resdef-init/1.0",
		},
		Files: []FileEntry{{
			Role:      role,
			Format:    ext,
			Path:      filepath.Base(abs),
			SHA256:    digest,
			SizeBytes: info.Size(),
		}},
		Extensions: map[string]any{},
		Extras:     map[string]any{},
	}

	if probe && ext == "blend" && blenderPath != "" {
		if probed, err := probeBlend(ctx, abs, blenderPath); err == nil {
			if probed.DimensionsM != nil {
				doc.Spatial = &Spatial{
					Units:       "meters",
					DimensionsM: probed.DimensionsM,
					BoundsMin:   probed.BoundsMin,
					BoundsMax:   probed.BoundsMax,
					Origin:      probed.Origin,
					UpAxis:      "Z",
					ForwardAxis: "-Y",
				}
			}
			doc.Technical = &Technical{
				PolyCount:     probed.PolyCount,
				MaterialSlots: probed.MaterialSlots,
			}
			if probed.DatablockName != "" {
				doc.Bindings = &Bindings{
					Blender: &BlenderBinding{
						DatablockType: probed.DatablockType,
						DatablockName: probed.DatablockName,
						LinkMode:      "append",
						MinVersion:    "5.3",
					},
				}
			}
		}
	}
	return doc, nil
}

type probeResult struct {
	DatablockType string      `json:"datablock_type"`
	DatablockName string      `json:"datablock_name"`
	PolyCount     int         `json:"poly_count"`
	MaterialSlots []string    `json:"material_slots"`
	DimensionsM   *[3]float64 `json:"dimensions_m"`
	BoundsMin     *[3]float64 `json:"bounds_min"`
	BoundsMax     *[3]float64 `json:"bounds_max"`
	Origin        string      `json:"origin"`
}

func probeBlend(ctx context.Context, blendPath, blenderPath string) (probeResult, error) {
	tf, err := os.CreateTemp("", "moblend-resdef-probe-*.py")
	if err != nil {
		return probeResult{}, err
	}
	defer os.Remove(tf.Name())
	if _, err := tf.WriteString(blendProbeScript); err != nil {
		tf.Close()
		return probeResult{}, err
	}
	tf.Close()

	pctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(pctx, blenderPath,
		"--background", "--factory-startup", "--disable-autoexec",
		blendPath, "--python", tf.Name(),
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return probeResult{}, fmt.Errorf("blender probe failed: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "RESDEF_PROBE:") {
			var pr probeResult
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "RESDEF_PROBE:")), &pr); err != nil {
				return probeResult{}, err
			}
			return pr, nil
		}
	}
	return probeResult{}, fmt.Errorf("no RESDEF_PROBE output")
}
