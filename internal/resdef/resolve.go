package resdef

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ndx-au/MoBlend/internal/diag"
)

// Options controls resdef DAG loading and verification.
type Options struct {
	AllowedRoots []string // canonical directories files may resolve inside (project root + --asset-dir / MOBLEND_ASSET_DIRS)
	VerifyHashes bool     // when true, verify every asset file exists and matches recorded sha256
	metadataOnly bool     // validate declarations without opening payloads
}

// ParseAssetDirsEnv splits MOBLEND_ASSET_DIRS using the OS path-list separator.
func ParseAssetDirsEnv() []string {
	raw := os.Getenv("MOBLEND_ASSET_DIRS")
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, p := range filepath.SplitList(raw) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// LoadGraph loads one or more root .res.json files, validates their schema and DAG
// acyclicity, applies pack/collection provenance inheritance, and resolves files.
func LoadGraph(rootFiles []string, opt Options) (*Graph, error) {
	allowedReal, err := canonicalRoots(opt.AllowedRoots)
	if err != nil {
		return nil, err
	}

	g := &Graph{
		ByUUID: map[string]*ResolvedNode{},
	}
	byPath := map[string]string{} // canonical abs path -> uuid
	active := map[string]bool{}   // canonical abs path -> on current recursion stack

	var loadOne func(path string, depth int, inheritedProv *Provenance, sources provenanceSources, expectedUUID string) (string, error)
	loadOne = func(path string, depth int, inheritedProv *Provenance, sources provenanceSources, expectedUUID string) (string, error) {

		if depth > MaxResdefDepth {
			return "", diag.ErrorList{{
				Code:    "RESDEF_DEPTH",
				Stage:   "semantic",
				Source:  path,
				Message: fmt.Sprintf("resdef nesting depth exceeds %d", MaxResdefDepth),
			}}
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		realPath, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return "", diag.ErrorList{{
				Code:    "RESDEF_FILE_MISSING",
				Stage:   "semantic",
				Source:  path,
				Message: fmt.Sprintf("cannot resolve resdef file: %v", err),
			}}
		}
		if len(allowedReal) > 0 && !isContained(realPath, allowedReal) {
			return "", diag.ErrorList{{
				Code:    "RESDEF_PATH_ESCAPE",
				Stage:   "semantic",
				Source:  path,
				Message: "resdef path escapes allowed project/asset roots",
			}}
		}
		if active[realPath] {
			return "", diag.ErrorList{{
				Code:    "RESDEF_CYCLE",
				Stage:   "semantic",
				Source:  path,
				Message: "cyclic or self-referencing resdef graph detected",
			}}
		}
		if existingUUID, loaded := byPath[realPath]; loaded {
			if expectedUUID != "" && !strings.EqualFold(expectedUUID, existingUUID) {
				return "", diag.ErrorList{{
					Code:    "RESDEF_UUID_MISMATCH",
					Stage:   "semantic",
					Source:  path,
					Message: fmt.Sprintf("expected UUID %s but file declares %s", expectedUUID, existingUUID),
				}}
			}
			return existingUUID, nil
		}
		if len(g.ByUUID) >= MaxResdefNodes {
			return "", diag.ErrorList{{
				Code:    "RESDEF_LIMIT",
				Stage:   "semantic",
				Source:  path,
				Message: fmt.Sprintf("resdef graph exceeds %d nodes", MaxResdefNodes),
			}}
		}

		data, err := readBoundedFile(realPath, MaxResdefBytes)
		if err != nil {
			return "", diag.ErrorList{{
				Code:    "RESDEF_READ",
				Stage:   "parse",
				Source:  path,
				Message: err.Error(),
			}}
		}
		doc, err := DecodeAndValidate(data, path)
		if err != nil {
			return "", err
		}
		normID := strings.ToLower(doc.ID)
		doc.ID = normID
		if expectedUUID != "" && !strings.EqualFold(expectedUUID, normID) {
			return "", diag.ErrorList{{
				Code:    "RESDEF_UUID_MISMATCH",
				Stage:   "semantic",
				Source:  path,
				Message: fmt.Sprintf("reference expected UUID %s but %s declares %s", expectedUUID, path, normID),
			}}
		}
		if prev, dup := g.ByUUID[normID]; dup && prev.AbsPath != realPath {
			return "", diag.ErrorList{{
				Code:    "RESDEF_DUP_UUID",
				Stage:   "semantic",
				Source:  path,
				Pointer: "/id",
				Message: fmt.Sprintf("duplicate resdef UUID %s (already defined in %s)", normID, prev.AbsPath),
			}}
		}

		// Apply inherited provenance defaults from parent pack/collection.
		authoredProvenance := doc.Provenance
		if authoredProvenance != nil {
			source := &provenanceSource{ID: normID, Path: realPath}
			if authoredProvenance.Provider != "" {
				sources.Provider = source
			}
			if authoredProvenance.License != nil {
				sources.License = source
			}
		}
		doc.Provenance = mergeProvenance(inheritedProv, authoredProvenance)

		// Resolve and verify payload files (anchored relative to this .res.json's directory).
		baseDir := filepath.Dir(realPath)
		resolvedFiles := make([]ResolvedFile, 0, len(doc.Files))
		for i, f := range doc.Files {
			if filepath.IsAbs(f.Path) {
				return "", diag.ErrorList{{
					Code:    "RESDEF_PATH_ESCAPE",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/files/%d/path", i),
					Message: "file path must be relative to the .res.json file",
				}}
			}
			if opt.metadataOnly {
				continue
			}
			cand := filepath.Join(baseDir, filepath.FromSlash(f.Path))
			realFile, err := filepath.EvalSymlinks(cand)
			if err != nil {
				return "", diag.ErrorList{{
					Code:    "RESDEF_FILE_MISSING",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/files/%d/path", i),
					Message: fmt.Sprintf("referenced asset file missing: %s", f.Path),
				}}
			}
			if len(allowedReal) > 0 && !isContained(realFile, allowedReal) {
				return "", diag.ErrorList{{
					Code:    "RESDEF_PATH_ESCAPE",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/files/%d/path", i),
					Message: fmt.Sprintf("asset file %q escapes allowed project/asset roots", f.Path),
				}}
			}
			info, err := os.Stat(realFile)
			if err != nil || !info.Mode().IsRegular() {
				return "", diag.ErrorList{{
					Code:    "RESDEF_FILE_MISSING",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/files/%d/path", i),
					Message: fmt.Sprintf("asset file %q is not a regular file", f.Path),
				}}
			}
			digest := strings.ToLower(f.SHA256)
			if opt.VerifyHashes || digest == "" {
				computed, err := fileSHA256(realFile)
				if err != nil {
					return "", err
				}
				if digest != "" && digest != computed {
					return "", diag.ErrorList{{
						Code:    "RESDEF_SHA256_MISMATCH",
						Stage:   "semantic",
						Source:  path,
						Pointer: fmt.Sprintf("/files/%d/sha256", i),
						Message: fmt.Sprintf("sha256 mismatch for %s: expected %s, got %s", f.Path, digest, computed),
					}}
				}
				digest = computed
			}
			resolvedFiles = append(resolvedFiles, ResolvedFile{
				Role:      f.Role,
				Format:    f.Format,
				Path:      f.Path,
				AbsPath:   realFile,
				SHA256:    digest,
				SizeBytes: info.Size(),
			})
		}

		active[realPath] = true
		defer delete(active, realPath)

		var childUUIDs []string
		for i, ch := range doc.Children {
			if filepath.IsAbs(ch.Path) {
				return "", diag.ErrorList{{
					Code:    "RESDEF_PATH_ESCAPE",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/children/%d/path", i),
					Message: "child path must be relative to the .res.json file",
				}}
			}
			chPath := filepath.Join(baseDir, filepath.FromSlash(ch.Path))
			cid, err := loadOne(chPath, depth+1, doc.Provenance, sources, ch.UUID)
			if err != nil {
				return "", err
			}
			childUUIDs = append(childUUIDs, cid)
		}
		for i, dep := range doc.Dependencies {
			if filepath.IsAbs(dep.Path) {
				return "", diag.ErrorList{{
					Code:    "RESDEF_PATH_ESCAPE",
					Stage:   "semantic",
					Source:  path,
					Pointer: fmt.Sprintf("/dependencies/%d/path", i),
					Message: "dependency path must be relative to the .res.json file",
				}}
			}
			depPath := filepath.Join(baseDir, filepath.FromSlash(dep.Path))
			if _, err := loadOne(depPath, depth+1, nil, provenanceSources{}, dep.UUID); err != nil {
				if dep.Optional {
					continue
				}
				return "", err
			}
		}

		node := &ResolvedNode{
			Resdef:             doc,
			AbsPath:            realPath,
			Files:              resolvedFiles,
			ChildUUIDs:         childUUIDs,
			provenanceSources:  sources,
			authoredProvenance: authoredProvenance,
		}
		g.ByUUID[normID] = node
		byPath[realPath] = normID
		return normID, nil
	}

	for _, rf := range rootFiles {
		id, err := loadOne(rf, 0, nil, provenanceSources{}, "")
		if err != nil {
			return nil, err
		}
		g.Roots = append(g.Roots, id)
	}
	g.Order = make([]string, 0, len(g.ByUUID))
	for id := range g.ByUUID {
		g.Order = append(g.Order, id)
	}
	sort.Strings(g.Order)
	return g, nil
}

func canonicalRoots(roots []string) ([]string, error) {
	allowedReal := make([]string, 0, len(roots))
	for _, r := range roots {
		if r == "" {
			continue
		}
		abs, err := filepath.Abs(r)
		if err != nil {
			return nil, err
		}
		real, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, fmt.Errorf("allowed asset root %q: %w", r, err)
		}
		allowedReal = append(allowedReal, real)
	}
	return allowedReal, nil
}

func mergeProvenance(parent, child *Provenance) *Provenance {
	if parent == nil {
		return child
	}
	out := *parent
	if child == nil {
		return &out
	}
	if child.Provider != "" {
		out.Provider = child.Provider
	}
	if child.ProviderAssetID != "" {
		out.ProviderAssetID = child.ProviderAssetID
	}
	if child.SourceURL != "" {
		out.SourceURL = child.SourceURL
	}
	if child.DownloadURL != "" {
		out.DownloadURL = child.DownloadURL
	}
	if child.CopyrightOwner != "" {
		out.CopyrightOwner = child.CopyrightOwner
	}
	if len(child.Authors) > 0 {
		out.Authors = child.Authors
	}
	if child.License != nil {
		out.License = child.License
	}
	if child.Pricing != nil {
		out.Pricing = child.Pricing
	}
	return &out
}

func isContained(target string, roots []string) bool {
	for _, root := range roots {
		rel, err := filepath.Rel(root, target)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func readBoundedFile(path string, limit int64) ([]byte, error) {
	f, err := openDefinition(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: expected a regular resource definition file", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file exceeds %d byte limit", limit)
	}
	return data, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
