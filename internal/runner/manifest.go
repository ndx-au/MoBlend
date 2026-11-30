package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/spec"
)

// Manifest is written only for successful jobs.
type Manifest struct {
	Status           string         `json:"status"`
	SchemaVersion    string         `json:"schema_version"`
	AssetPackVersion string         `json:"asset_pack_version"`
	PackSHA256       string         `json:"pack_sha256"`
	Mode             string         `json:"mode"`
	Blender          map[string]any `json:"blender"`
	Settings         map[string]any `json:"settings"`
	Outputs          map[string]any `json:"outputs"`
	CompletedAt      string         `json:"completed_at"`
}

const renderSettingsName = "render_settings.json"

type renderSettings struct {
	Engine      string `json:"engine"`
	Samples     int    `json:"samples"`
	Device      string `json:"device,omitempty"`
	GPUBackend  string `json:"gpu_backend,omitempty"`
	GPURenderer string `json:"gpu_renderer,omitempty"`
	GPUVersion  string `json:"gpu_version,omitempty"`
}

func readRenderSettings(outDir string, scene spec.Scene) (renderSettings, error) {
	var settings renderSettings
	raw, err := os.ReadFile(filepath.Join(outDir, renderSettingsName))
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(raw, &settings); err != nil {
		return settings, err
	}
	if settings.Engine != scene.RenderEngine() || settings.Samples != scene.Samples {
		return settings, fmt.Errorf("Blender reported engine=%s samples=%d, expected engine=%s samples=%d",
			settings.Engine, settings.Samples, scene.RenderEngine(), scene.Samples)
	}
	if settings.Engine == spec.EngineCycles && settings.Device != "CPU" {
		return settings, fmt.Errorf("Blender reported Cycles device %q, expected CPU", settings.Device)
	}
	return settings, nil
}

// WriteSuccessManifest writes out/manifest.json for a completed job.
func WriteSuccessManifest(outDir string, mode string, doc DoctorReport, decl spec.Declaration, effective renderSettings, outputs map[string]any) error {
	sha, err := resources.BasePackSHA256()
	if err != nil {
		return err
	}
	m := Manifest{
		Status:           "complete",
		SchemaVersion:    decl.SchemaVersion,
		AssetPackVersion: decl.AssetPackVersion,
		PackSHA256:       sha,
		Mode:             mode,
		Blender: map[string]any{
			"path":    doc.BlenderPath,
			"version": doc.VersionLine,
		},
		Settings: map[string]any{
			"frame_start": decl.Scene.FrameStart,
			"frame_end":   decl.Scene.FrameEnd,
			"fps":         decl.Scene.FPS,
			"resolution":  decl.Scene.Resolution,
			"samples":     effective.Samples,
			"engine":      effective.Engine,
		},
		Outputs:     outputs,
		CompletedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if hdri := decl.Scene.WorldHDRI; hdri != nil {
		asset, err := resources.WorldHDRIResource(hdri.AssetID)
		if err != nil {
			return err
		}
		m.Settings["world_hdri"] = map[string]any{
			"asset_id": hdri.AssetID, "sha256": asset.SHA256,
			"rotation_deg": hdri.Rotation, "strength": hdri.Strength,
		}
	}
	if effective.Device != "" {
		m.Settings["device"] = effective.Device
	}
	if effective.GPUBackend != "" {
		m.Settings["gpu_backend"] = effective.GPUBackend
	}
	if effective.GPURenderer != "" {
		m.Settings["gpu_renderer"] = effective.GPURenderer
	}
	if effective.GPUVersion != "" {
		m.Settings["gpu_version"] = effective.GPUVersion
	}
	if doc.BuildHash != "" {
		m.Blender["build_hash"] = doc.BuildHash
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeAtomic(filepath.Join(outDir, "manifest.json"), data)
}

// WriteFailedMarker writes manifest.failed.json without status complete.
func WriteFailedMarker(outDir string, code, message string, shot ...string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	payload := map[string]any{
		"status":  "failed",
		"code":    code,
		"message": message,
	}
	if len(shot) > 0 && shot[0] != "" {
		payload["shot"] = shot[0]
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeAtomic(filepath.Join(outDir, "manifest.failed.json"), data)
}
