package resources

import (
	"encoding/json"
	"fmt"
)

// AssetInput describes one declared input parameter on a catalogue asset.
type AssetInput struct {
	Name       string   `json:"name"`
	ValueType  string   `json:"value_type"`
	Unit       string   `json:"unit,omitempty"`
	Min        *float64 `json:"min,omitempty"`
	Max        *float64 `json:"max,omitempty"`
	MinItems   *int     `json:"min_items,omitempty"`
	MaxItems   *int     `json:"max_items,omitempty"`
	Default    any      `json:"default,omitempty"`
	Binding    string   `json:"binding,omitempty"`
	Animatable bool     `json:"animatable"`
}

// Asset is one catalogue entry (exact-ID lookup).
type Asset struct {
	Resource *WorldResource
	ID       string
	Type     string
	Status   string
	Inputs   []AssetInput
}

// Catalogue is the embedded exact-ID asset table.
type Catalogue struct {
	PackVersion string
	ByID        map[string]Asset
}

// WorldResource is the package identity of a catalogue HDRI.
type WorldResource struct {
	SHA256  string `json:"sha256"`
	License string `json:"license"`
	Source  string `json:"source"`
}

type catalogueFile struct {
	AssetPackVersion string `json:"asset_pack_version"`
	Assets           []struct {
		ID       string         `json:"id"`
		Type     string         `json:"type"`
		Status   string         `json:"status"`
		Resource *WorldResource `json:"resource,omitempty"`
		Inputs   []AssetInput   `json:"inputs"`
	} `json:"assets"`
}

// LoadCatalogue returns the embedded exact-ID catalogue.
func LoadCatalogue() (Catalogue, error) {
	data, err := contentFS.ReadFile("catalogue/v1.json")
	if err != nil {
		return Catalogue{}, err
	}
	var file catalogueFile
	if err := json.Unmarshal(data, &file); err != nil {
		return Catalogue{}, err
	}
	out := Catalogue{
		PackVersion: file.AssetPackVersion,
		ByID:        make(map[string]Asset, len(file.Assets)),
	}
	for _, a := range file.Assets {
		if a.ID == "" {
			return Catalogue{}, fmt.Errorf("catalogue asset missing id")
		}
		out.ByID[a.ID] = Asset{
			Resource: a.Resource,
			ID:       a.ID,
			Type:     a.Type,
			Status:   a.Status,
			Inputs:   a.Inputs,
		}
	}
	return out, nil
}

// SchemaJSON returns the embedded scene JSON Schema bytes.
func SchemaJSON() ([]byte, error) {
	return contentFS.ReadFile("schema/v1.json")
}

// SchemaProjectJSON returns the embedded project manifest schema.
func SchemaProjectJSON() ([]byte, error) {
	return contentFS.ReadFile("schema/project_v1.json")
}

// SchemaModuleJSON returns the embedded module/entry schema.
func SchemaModuleJSON() ([]byte, error) {
	return contentFS.ReadFile("schema/module_v1.json")
}

// SchemaResdefJSON returns the embedded resource definition schema.
func SchemaResdefJSON() ([]byte, error) {
	return contentFS.ReadFile("schema/resdef_v1.json")
}

// SchemaKindJSON returns schema bytes for kind: scene (default), project, module, or resdef.
func SchemaKindJSON(kind string) ([]byte, error) {
	switch kind {
	case "", "scene":
		return SchemaJSON()
	case "project":
		return SchemaProjectJSON()
	case "module", "entry":
		return SchemaModuleJSON()
	case "resdef":
		return SchemaResdefJSON()
	default:
		return nil, fmt.Errorf("unknown schema kind %q (scene|project|module|resdef)", kind)
	}
}

// CatalogueJSON returns the embedded catalogue bytes.
func CatalogueJSON() ([]byte, error) {
	return contentFS.ReadFile("catalogue/v1.json")
}
