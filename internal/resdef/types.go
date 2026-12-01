// Package resdef implements the Open Resource Definition (*.res.json) v1.0.0
// loader, validator, DAG resolver, catalog indexer, and sidecar generator.
package resdef

import "encoding/json"

const (
	Version        = "1.0.0"
	MaxResdefDepth = 16
	MaxResdefBytes = 512 * 1024 // 512 KiB per .res.json file
	MaxResdefNodes = 1024
)

// Resdef is the core universal resource definition document (*.res.json).
type Resdef struct {
	ResdefVersion string         `json:"resdef_version"`
	ID            string         `json:"id"`
	Kind          string         `json:"kind"` // asset | collection | pack
	AssetType     string         `json:"asset_type,omitempty"`
	Name          string         `json:"name"`
	Summary       string         `json:"summary,omitempty"`
	Category      []string       `json:"category,omitempty"`
	Tags          []string       `json:"tags,omitempty"`
	Version       string         `json:"version,omitempty"`
	Lifecycle     *Lifecycle     `json:"lifecycle,omitempty"`
	Provenance    *Provenance    `json:"provenance,omitempty"`
	Spatial       *Spatial       `json:"spatial,omitempty"`
	Technical     *Technical     `json:"technical,omitempty"`
	Files         []FileEntry    `json:"files,omitempty"`
	Bindings      *Bindings      `json:"bindings,omitempty"`
	Children      []Ref          `json:"children,omitempty"`
	Dependencies  []Dependency   `json:"dependencies,omitempty"`
	AgentNotes    string         `json:"agent_notes,omitempty"`
	Extensions    map[string]any `json:"extensions,omitempty"`
	Extras        map[string]any `json:"extras,omitempty"`
}

type Lifecycle struct {
	CreatedAt  string `json:"created_at,omitempty"`
	ModifiedAt string `json:"modified_at,omitempty"`
	Generator  string `json:"generator,omitempty"`
}

type Provenance struct {
	Provider        string   `json:"provider,omitempty"`
	ProviderAssetID string   `json:"provider_asset_id,omitempty"`
	SourceURL       string   `json:"source_url,omitempty"`
	DownloadURL     string   `json:"download_url,omitempty"`
	CopyrightOwner  string   `json:"copyright_owner,omitempty"`
	Authors         []string `json:"authors,omitempty"`
	License         *License `json:"license,omitempty"`
	Pricing         *Pricing `json:"pricing,omitempty"`
}

type License struct {
	SPDX                string `json:"spdx,omitempty"`
	URL                 string `json:"url,omitempty"`
	AttributionRequired bool   `json:"attribution_required,omitempty"`
	AttributionText     string `json:"attribution_text,omitempty"`
}

type Pricing struct {
	Model       string  `json:"model,omitempty"` // free | paid | subscription | internal
	Amount      float64 `json:"amount,omitempty"`
	Currency    string  `json:"currency,omitempty"`
	PurchasedAt string  `json:"purchased_at,omitempty"`
}

type Spatial struct {
	Units       string      `json:"units,omitempty"`
	DimensionsM *[3]float64 `json:"dimensions_m,omitempty"`
	BoundsMin   *[3]float64 `json:"bounds_min,omitempty"`
	BoundsMax   *[3]float64 `json:"bounds_max,omitempty"`
	Origin      string      `json:"origin,omitempty"` // base_center | geometry_center | custom
	UpAxis      string      `json:"up_axis,omitempty"`
	ForwardAxis string      `json:"forward_axis,omitempty"`
}

type Technical struct {
	PolyCount     int      `json:"poly_count,omitempty"`
	MaterialSlots []string `json:"material_slots,omitempty"`
	Rigged        bool     `json:"rigged,omitempty"`
	Animated      bool     `json:"animated,omitempty"`
	LODLevels     int      `json:"lod_levels,omitempty"`
}

type FileEntry struct {
	Role      string `json:"role"`
	Format    string `json:"format"`
	Path      string `json:"path"`
	SHA256    string `json:"sha256,omitempty"`
	SizeBytes int64  `json:"size_bytes,omitempty"`
	hasSize   bool
}

type Bindings struct {
	Blender *BlenderBinding `json:"blender,omitempty"`
}

// UnmarshalJSON reads only the exact Blender binding key. The resource schema
// allows other consumer bindings, including keys with different casing.
func (b *Bindings) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	b.Blender = nil
	if raw, ok := fields["blender"]; ok {
		return json.Unmarshal(raw, &b.Blender)
	}
	return nil
}

type BlenderBinding struct {
	DatablockType string `json:"datablock_type,omitempty"` // object | collection | material | node_group | world
	DatablockName string `json:"datablock_name,omitempty"`
	LinkMode      string `json:"link_mode,omitempty"` // append | link
	MinVersion    string `json:"min_version,omitempty"`
}

type Ref struct {
	UUID string `json:"uuid,omitempty"`
	Path string `json:"path"`
}

type Dependency struct {
	UUID     string `json:"uuid"`
	Path     string `json:"path"`
	Role     string `json:"role,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

// ResolvedFile pairs a canonical FileEntry with its verified local absolute path and computed digest.
type ResolvedFile struct {
	Role      string `json:"role"`
	Format    string `json:"format"`
	Path      string `json:"path"` // original resdef-relative path
	AbsPath   string `json:"-"`    // never serialized into deterministic Runbooks
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}

// ResolvedNode is one loaded node in a validated resdef DAG.
type ResolvedNode struct {
	Resdef             Resdef         `json:"resdef"`
	AbsPath            string         `json:"abs_path"`
	Files              []ResolvedFile `json:"files,omitempty"`
	ChildUUIDs         []string       `json:"child_uuids,omitempty"`
	provenanceSources  provenanceSources
	authoredProvenance *Provenance
}

// Graph is the resolved, acyclic DAG of resource definitions keyed by UUID.
type Graph struct {
	Roots  []string                 `json:"roots"`
	ByUUID map[string]*ResolvedNode `json:"by_uuid"`
	Order  []string                 `json:"order"` // deterministic sorted UUIDs
}

// CanonicalResource is the deterministic, path-free descriptor emitted into scene_data.json.
type CanonicalResource struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	AssetType string          `json:"asset_type"`
	Bindings  *Bindings       `json:"bindings,omitempty"`
	Files     []CanonicalFile `json:"files"`
}

// CanonicalFile is path-free (identified by role, format, sha256) so scene_data.json stays byte-stable.
type CanonicalFile struct {
	Role   string `json:"role"`
	Format string `json:"format"`
	SHA256 string `json:"sha256"`
}

// CatalogEntry is a compact, token-efficient summary returned by `blendctl resdef index`.
type CatalogEntry struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`
	AssetType   string      `json:"asset_type,omitempty"`
	Name        string      `json:"name"`
	Summary     string      `json:"summary,omitempty"`
	Category    []string    `json:"category,omitempty"`
	Tags        []string    `json:"tags,omitempty"`
	DimensionsM *[3]float64 `json:"dimensions_m,omitempty"`
	Origin      string      `json:"origin,omitempty"`
	License     string      `json:"license,omitempty"`
	AgentNotes  string      `json:"agent_notes,omitempty"`
	Path        string      `json:"path"`
}
