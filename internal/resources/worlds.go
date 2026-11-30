package resources

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// WorldHDRIFile is the fixed name used by the runner and trusted Blender glue.
const WorldHDRIFile = "world_environment.hdr"

// WorldHDRIBytes returns the embedded bytes after verifying their catalogue identity.
func WorldHDRIBytes(asset Asset) ([]byte, error) {
	if asset.ID != "quarry_04_puresky" || asset.Type != "world_hdri" || asset.Resource == nil {
		return nil, fmt.Errorf("unsupported environment asset %q", asset.ID)
	}
	data, err := contentFS.ReadFile("worlds/quarry_04_puresky_1k.hdr")
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != asset.Resource.SHA256 {
		return nil, fmt.Errorf("environment asset %q digest differs from the catalogue", asset.ID)
	}
	return data, nil
}

// WorldHDRIResource verifies a selected environment and returns its identity.
func WorldHDRIResource(id string) (WorldResource, error) {
	cat, err := LoadCatalogue()
	if err != nil {
		return WorldResource{}, err
	}
	asset := cat.ByID[id]
	if _, err := WorldHDRIBytes(asset); err != nil {
		return WorldResource{}, err
	}
	return *asset.Resource, nil
}

// ExtractWorldHDRI writes only the selected, trusted environment into a new job.
func ExtractWorldHDRI(dir, id string) error {
	cat, err := LoadCatalogue()
	if err != nil {
		return err
	}
	data, err := WorldHDRIBytes(cat.ByID[id])
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, WorldHDRIFile), data, 0o644)
}
