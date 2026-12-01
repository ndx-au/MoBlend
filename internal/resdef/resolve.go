package resdef

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ndx-au/MoBlend/internal/diag"
)

var (
	uuidRe   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	sha256Re = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

// Options controls resdef DAG loading and verification.
type Options struct {
	AllowedRoots []string // canonical directories files may resolve inside (project root + --asset-dir / MOBLEND_ASSET_DIRS)
	VerifyHashes bool     // when true, verify every asset file exists and matches recorded sha256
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
	allowedReal := make([]string, 0, len(opt.AllowedRoots))
	for _, r := range opt.AllowedRoots {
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

	g := &Graph{
		ByUUID: map[string]*ResolvedNode{},
	}
	byPath := map[string]string{} // canonical abs path -> uuid
	active := map[string]bool{}   // canonical abs path -> on current recursion stack

	var loadOne func(path string, depth int, inheritedProv *Provenance, expectedUUID string) (string, error)
	loadOne = func(path string, depth int, inheritedProv *Provenance, expectedUUID string) (string, error) {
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
		doc.Provenance = mergeProvenance(inheritedProv, doc.Provenance)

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
			cid, err := loadOne(chPath, depth+1, doc.Provenance, ch.UUID)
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
			if _, err := loadOne(depPath, depth+1, nil, dep.UUID); err != nil {
				if dep.Optional {
					continue
				}
				return "", err
			}
		}

		node := &ResolvedNode{
			Resdef:     doc,
			AbsPath:    realPath,
			Files:      resolvedFiles,
			ChildUUIDs: childUUIDs,
		}
		g.ByUUID[normID] = node
		byPath[realPath] = normID
		return normID, nil
	}

	for _, rf := range rootFiles {
		id, err := loadOne(rf, 0, nil, "")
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

// DecodeAndValidate parses a single .res.json document and validates core rules
// while preserving unknown keys inside extensions and extras.
func DecodeAndValidate(data []byte, source string) (Resdef, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var doc Resdef
	if err := dec.Decode(&doc); err != nil {
		return Resdef{}, diag.ErrorList{{
			Code:    "RESDEF_SCHEMA",
			Stage:   "schema",
			Source:  source,
			Message: err.Error(),
		}}
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Resdef{}, diag.ErrorList{{
			Code: "RESDEF_SCHEMA", Stage: "schema", Source: source, Message: "expected one resource definition",
		}}
	}
	var fields struct {
		Files    []map[string]json.RawMessage `json:"files"`
		Children []map[string]json.RawMessage `json:"children"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return Resdef{}, err
	}
	var errs diag.ErrorList
	if doc.ResdefVersion != Version {
		errs = append(errs, diag.Diagnostic{
			Code: "RESDEF_VERSION", Stage: "schema", Source: source, Pointer: "/resdef_version",
			Message: fmt.Sprintf("unsupported resdef_version %q (expected %q)", doc.ResdefVersion, Version),
		})
	}
	if !uuidRe.MatchString(doc.ID) {
		errs = append(errs, diag.Diagnostic{
			Code: "RESDEF_ID", Stage: "schema", Source: source, Pointer: "/id",
			Message: fmt.Sprintf("invalid UUID %q", doc.ID),
		})
	}
	switch doc.Kind {
	case "asset", "collection", "pack":
	default:
		errs = append(errs, diag.Diagnostic{
			Code: "RESDEF_KIND", Stage: "schema", Source: source, Pointer: "/kind",
			Message: fmt.Sprintf("unsupported kind %q (expected asset|collection|pack)", doc.Kind),
		})
	}
	if strings.TrimSpace(doc.Name) == "" {
		errs = append(errs, diag.Diagnostic{
			Code: "RESDEF_NAME", Stage: "schema", Source: source, Pointer: "/name",
			Message: "name is required",
		})
	}
	if doc.Kind == "asset" {
		switch doc.AssetType {
		case "mesh", "collection", "material", "texture_set", "hdri", "node_group":
		default:
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_ASSET_TYPE", Stage: "schema", Source: source, Pointer: "/asset_type",
				Message: fmt.Sprintf("unsupported or missing asset_type %q for asset", doc.AssetType),
			})
		}
		if len(doc.Files) == 0 {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_FILES_EMPTY", Stage: "semantic", Source: source, Pointer: "/files",
				Message: "asset resdef requires at least one file entry",
			})
		}
	}
	for i, f := range doc.Files {
		fp := fmt.Sprintf("/files/%d", i)
		if f.Role == "" || f.Format == "" || f.Path == "" {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_FILE_FIELDS", Stage: "schema", Source: source, Pointer: fp,
				Message: "file entry requires role, format, and path",
			})
		}
		if f.SizeBytes < 0 || string(fields.Files[i]["size_bytes"]) == "null" {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_SIZE", Stage: "schema", Source: source, Pointer: fp + "/size_bytes",
				Message: "size_bytes must be nonnegative",
			})
		}
		if _, present := fields.Files[i]["sha256"]; present && !sha256Re.MatchString(f.SHA256) {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_SHA256", Stage: "schema", Source: source, Pointer: fp + "/sha256",
				Message: "sha256 must be 64 hex characters",
			})
		}
	}
	for i, ch := range doc.Children {
		if _, present := fields.Children[i]["uuid"]; present && !uuidRe.MatchString(ch.UUID) {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_ID", Stage: "schema", Source: source, Pointer: fmt.Sprintf("/children/%d/uuid", i),
				Message: fmt.Sprintf("invalid child UUID %q", ch.UUID),
			})
		}
		if ch.Path == "" {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_CHILD_PATH", Stage: "schema", Source: source, Pointer: fmt.Sprintf("/children/%d/path", i),
				Message: "child path is required",
			})
		}
	}
	for i, dep := range doc.Dependencies {
		if !uuidRe.MatchString(dep.UUID) {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_ID", Stage: "schema", Source: source, Pointer: fmt.Sprintf("/dependencies/%d/uuid", i),
				Message: fmt.Sprintf("invalid dependency UUID %q", dep.UUID),
			})
		}
		if dep.Path == "" {
			errs = append(errs, diag.Diagnostic{
				Code: "RESDEF_DEP_PATH", Stage: "schema", Source: source, Pointer: fmt.Sprintf("/dependencies/%d/path", i),
				Message: "dependency path is required",
			})
		}
	}
	if len(errs) > 0 {
		return Resdef{}, errs
	}
	return doc, nil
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
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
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
