package project

import (
	"fmt"
	"path/filepath"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resdef"
	"github.com/ndx-au/MoBlend/internal/spec"
	"github.com/ndx-au/MoBlend/internal/validate"
)

// LoadResult is either a single-file or project-resolved declaration.
type LoadResult struct {
	Decl        spec.Declaration
	SourceMap   *SourceMap
	ResourceMap map[string]map[string]string // runtime uuid -> role -> abs file path
	IsProject   bool
	RootDir     string
	Files       []string
	Shot        string
	Resolved    *Resolved // set for project loads
}

// LoadSceneOrProject loads path as scene JSON or project manifest using default env asset roots.
func LoadSceneOrProject(path, shot string) (LoadResult, error) {
	return LoadSceneOrProjectWithAssetDirs(path, shot, nil)
}

// LoadSceneOrProjectWithAssetDirs loads path as scene JSON or project manifest,
// resolving any declared *.res.json roots against the project/scene directory plus
// explicit extraAssetDirs and MOBLEND_ASSET_DIRS.
func LoadSceneOrProjectWithAssetDirs(path, shot string, extraAssetDirs []string) (LoadResult, error) {
	data, err := readBounded(path, MaxFileBytes)
	if err != nil {
		return LoadResult{}, err
	}
	kind, err := DetectKind(data)
	if err != nil {
		return LoadResult{}, err
	}
	allowedExtra := append([]string(nil), extraAssetDirs...)
	allowedExtra = append(allowedExtra, resdef.ParseAssetDirsEnv()...)

	if kind == KindScene {
		if shot != "" {
			return LoadResult{}, diag.ErrorList{{
				Code:    "PROJ_SHOT_ON_SCENE",
				Stage:   "semantic",
				Message: fmt.Sprintf("--shot %q is only valid for project manifests, not standalone scenes", shot),
			}}
		}
		res, err := validate.ParseAndValidate(data)
		if err != nil {
			return LoadResult{}, withSource(err, filepath.Base(path))
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return LoadResult{}, err
		}
		rmap, err := validate.ResolveDeclarationResources(&res.Decl, filepath.Dir(abs), allowedExtra)
		if err != nil {
			return LoadResult{}, withSource(err, filepath.Base(path))
		}
		return LoadResult{Decl: res.Decl, ResourceMap: rmap, IsProject: false}, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return LoadResult{}, err
	}
	resolved, err := resolveProjectSnapshot(abs, data, shot, false)
	if err != nil {
		return LoadResult{}, err
	}
	rmap, err := validate.ResolveDeclarationResources(&resolved.Decl, resolved.RootDir, allowedExtra)
	if err != nil {
		if ds, ok := err.(diag.ErrorList); ok {
			for i := range ds {
				ds[i] = annotateSource(ds[i], resolved.SourceMap, resolved.Decl)
			}
		}
		return LoadResult{}, withSource(err, filepath.Base(path))
	}
	sm := resolved.SourceMap
	selected := shot
	if selected == "" {
		selected = resolved.Shot
	}
	return LoadResult{
		Decl:        resolved.Decl,
		SourceMap:   &sm,
		ResourceMap: rmap,
		IsProject:   true,
		RootDir:     resolved.RootDir,
		Files:       resolved.Files,
		Shot:        selected,
		Resolved:    &resolved,
	}, nil
}

// CompileLoaded compiles a LoadResult and optionally writes a source map.
func CompileLoaded(lr LoadResult) (compile.Artifacts, error) {
	return compile.CompileDeclaration(lr.Decl)
}
