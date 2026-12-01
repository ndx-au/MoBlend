package resdef

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type PrepareFile struct {
	Source       string `json:"source"`
	Role         string `json:"role"`
	Path         string `json:"path"`
	SHA256       string `json:"sha256"`
	SizeBytes    int64  `json:"size_bytes"`
	Status       string `json:"status"`
	location     *url.URL
	rootPath     string
	relativePath string
}

type PrepareResult struct {
	Files            []PrepareFile `json:"files"`
	TotalBytes       int64         `json:"total_bytes"`
	DownloadBytes    int64         `json:"download_bytes"`
	TransferredBytes int64         `json:"transferred_bytes"`
	Requests         int           `json:"requests"`
}

func Prepare(ctx context.Context, source string, roots []string, planOnly bool) (PrepareResult, error) {
	result := PrepareResult{Files: []PrepareFile{}}
	allowed, err := canonicalRoots(roots)
	if err != nil {
		return result, err
	}
	graph, err := LoadGraph([]string{source}, Options{AllowedRoots: allowed, metadataOnly: true})
	if err != nil {
		return result, err
	}
	definitions := make([]definitionFile, 0, len(graph.Order))
	for _, id := range graph.Order {
		path := graph.ByUUID[id].AbsPath
		info, err := os.Stat(path)
		if err != nil {
			return result, fmt.Errorf("stat resource definition %q: %w", path, err)
		}
		definitions = append(definitions, definitionFile{path: path, info: info})
	}
	var planErrors []error
	targets := make(map[string]FileEntry)
	for _, id := range graph.Order {
		node := graph.ByUUID[id]
		for _, file := range node.Resdef.Files {
			item, err := planPayload(node, file, allowed, definitions)
			if err == nil {
				target := filepath.Join(item.rootPath, item.relativePath)
				if previous, ok := targets[target]; ok && (!strings.EqualFold(previous.SHA256, file.SHA256) || previous.SizeBytes != file.SizeBytes) {
					err = fmt.Errorf("conflicting pins for the same destination")
				}
				targets[target] = file
			}
			if err != nil {
				planErrors = append(planErrors, payloadError(node.AbsPath, file, err))
				continue
			}
			if result.TotalBytes > math.MaxInt64-item.SizeBytes {
				return result, fmt.Errorf("library payload byte total overflows")
			}
			result.TotalBytes += item.SizeBytes
			if item.Status == "download" {
				result.DownloadBytes += item.SizeBytes
			}
			result.Files = append(result.Files, item)
		}
	}
	if err := errors.Join(planErrors...); err != nil || planOnly {
		return result, err
	}

	client := &http.Client{
		Timeout:   2 * time.Minute,
		Transport: countedTransport{requests: &result.Requests},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many HTTPS redirects")
			}
			return checkHTTPS(req.URL)
		},
	}
	for i := range result.Files {
		item := &result.Files[i]
		written, err := preparePayload(ctx, client, item, definitions)
		result.TransferredBytes += written
		if err != nil {
			return result, fmt.Errorf("%s: %s payload %q: %w", item.Source, item.Role, item.Path, err)
		}
	}
	// Different declarations can address one file through different directory
	// aliases. Confirm the final library satisfies every pin before success.
	if result.Requests != 0 {
		for _, item := range result.Files {
			root, err := os.OpenRoot(item.rootPath)
			if err != nil {
				return result, err
			}
			ok, verifyErr := matchesPayload(root, item.relativePath, &item)
			root.Close()
			if verifyErr != nil || !ok {
				return result, fmt.Errorf("%s: %s payload %q no longer matches the planned pin", item.Source, item.Role, item.Path)
			}
		}
	}
	return result, nil
}

func planPayload(node *ResolvedNode, file FileEntry, roots []string, definitions []definitionFile) (PrepareFile, error) {
	item := PrepareFile{Source: node.AbsPath, Role: file.Role, Path: file.Path, SHA256: strings.ToLower(file.SHA256), SizeBytes: file.SizeBytes}
	if file.SHA256 == "" || !file.hasSize || file.SizeBytes == math.MaxInt64 {
		return item, fmt.Errorf("needs a usable size_bytes and sha256 pin")
	}
	var err error
	item.rootPath, item.relativePath, err = scopedPath(node.AbsPath, file.Path, roots)
	if err != nil {
		return item, err
	}
	root, err := os.OpenRoot(item.rootPath)
	if err != nil {
		return item, err
	}
	defer root.Close()
	if err := rejectDefinitionPayload(root, item.relativePath, definitions); err != nil {
		return item, err
	}
	ok, err := matchesPayload(root, item.relativePath, &item)
	if err != nil {
		return item, err
	}
	if ok {
		item.Status = "verified"
		return item, nil
	}
	var raw string
	if urls, ok := node.Resdef.Extras["download_urls"].(map[string]any); ok {
		raw, _ = urls[file.Path].(string)
	}
	if raw == "" && node.authoredProvenance != nil && (file.Role == "primary" || len(node.Resdef.Files) == 1) {
		raw = node.authoredProvenance.DownloadURL
	}
	item.location, err = url.Parse(raw)
	if err != nil {
		return item, fmt.Errorf("needs a usable HTTPS file location")
	}
	if err := checkHTTPS(item.location); err != nil {
		return item, err
	}
	item.Status = "download"
	return item, nil
}

func checkHTTPS(target *url.URL) error {
	if target.Scheme != "https" || target.Hostname() == "" || target.User != nil || target.Fragment != "" {
		return fmt.Errorf("needs a direct HTTPS file location without credentials or fragments")
	}
	return nil
}

type countedTransport struct{ requests *int }

func (transport countedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	(*transport.requests)++
	return http.DefaultTransport.RoundTrip(req)
}

func preparePayload(ctx context.Context, client *http.Client, item *PrepareFile, definitions []definitionFile) (int64, error) {
	root, err := os.OpenRoot(item.rootPath)
	if err != nil {
		return 0, err
	}
	defer root.Close()
	if err := rejectDefinitionPayload(root, item.relativePath, definitions); err != nil {
		return 0, err
	}
	ok, err := matchesPayload(root, item.relativePath, item)
	if err != nil || ok {
		if ok {
			item.Status = "verified"
		}
		return 0, err
	}
	if item.location == nil {
		return 0, fmt.Errorf("previously verified file changed after planning")
	}
	parent := filepath.Dir(item.relativePath)
	if err := root.MkdirAll(parent, 0755); err != nil {
		return 0, err
	}
	dir, err := root.OpenRoot(parent)
	if err != nil {
		return 0, err
	}
	defer dir.Close()
	name := filepath.Base(item.relativePath)
	if err := rejectDefinitionPayload(dir, name, definitions); err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, item.location.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTPS response status %d", resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != item.SizeBytes {
		return 0, fmt.Errorf("size mismatch: expected %d, HTTPS response advertises %d", item.SizeBytes, resp.ContentLength)
	}
	var bytes int64
	err = publishFile(dir, name, 0644, func(output *os.File) error {
		hash := sha256.New()
		var err error
		bytes, err = io.Copy(io.MultiWriter(output, hash), io.LimitReader(resp.Body, item.SizeBytes+1))
		if err != nil {
			return fmt.Errorf("incomplete download: %w", err)
		}
		if bytes != item.SizeBytes {
			return fmt.Errorf("size mismatch: expected %d, got %d", item.SizeBytes, bytes)
		}
		if digest := hex.EncodeToString(hash.Sum(nil)); digest != item.SHA256 {
			return fmt.Errorf("sha256 mismatch: expected %s, got %s", item.SHA256, digest)
		}
		return rejectDefinitionPayload(dir, name, definitions)
	})
	if err == nil {
		item.Status = "downloaded"
	}
	return bytes, err
}

func matchesPayload(root *os.Root, path string, item *PrepareFile) (bool, error) {
	info, err := root.Stat(path)
	if os.IsNotExist(err) {
		// A dangling leaf link is not an absent writable destination.
		if link, linkErr := root.Lstat(path); linkErr == nil && link.Mode()&os.ModeSymlink != 0 {
			return false, fmt.Errorf("destination is a dangling symlink")
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("destination is not a regular file")
	}
	if info.Size() != item.SizeBytes {
		return false, nil
	}
	size, digest, err := hashScopedFile(root, path)
	return size == item.SizeBytes && digest == item.SHA256, err
}

func scopedPath(sidecar, path string, roots []string) (string, string, error) {
	path = filepath.FromSlash(path)
	if filepath.IsAbs(path) {
		return "", "", fmt.Errorf("payload path must be relative to its definition")
	}
	target := filepath.Join(filepath.Dir(sidecar), path)
	for _, root := range roots {
		if isContained(target, []string{root}) {
			name, err := filepath.Rel(root, target)
			return root, name, err
		}
	}
	return "", "", fmt.Errorf("payload path escapes approved roots")
}

func payloadError(source string, file FileEntry, err error) error {
	return fmt.Errorf("%s: %s payload %q: %w", source, file.Role, file.Path, err)
}

func hashScopedFile(root *os.Root, name string) (int64, string, error) {
	info, err := root.Stat(name)
	if err != nil {
		return 0, "", err
	}
	if !info.Mode().IsRegular() {
		return 0, "", fmt.Errorf("expected a regular file")
	}
	file, err := root.Open(name)
	if err != nil {
		return 0, "", err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	return size, hex.EncodeToString(hash.Sum(nil)), err
}

func publishFile(dir *os.Root, name string, mode os.FileMode, writeFile func(*os.File) error) error {
	id, err := NewUUIDv4()
	if err != nil {
		return err
	}
	pending := ".moblend-pending-" + id
	file, err := dir.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer dir.Remove(pending)
	if err := writeFile(file); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return dir.Rename(pending, name)
}
