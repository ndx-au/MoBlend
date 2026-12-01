package resdef

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Refresh updates only payload sizes and SHA-256 values in a local definition.
func Refresh(source string, roots []string) (string, error) {
	allowed, err := canonicalRoots(roots)
	if err != nil {
		return "", err
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil {
		return "", err
	}
	if !isContained(source, allowed) {
		return "", fmt.Errorf("definition path escapes approved roots")
	}
	dir, err := os.OpenRoot(filepath.Dir(source))
	if err != nil {
		return "", err
	}
	defer dir.Close()
	name := filepath.Base(source)
	info, err := dir.Lstat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s: expected a regular definition", source)
	}
	original, err := readDefinition(dir, name)
	if err != nil {
		return "", err
	}
	doc, err := DecodeAndValidate(original, source)
	if err != nil {
		return "", err
	}
	if len(doc.Files) == 0 {
		return "", fmt.Errorf("%s: no local payload metadata to refresh", source)
	}
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(original))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		return "", err
	}
	files := fields["files"].([]any)
	definition := definitionFile{path: source, info: info}
	for index, file := range doc.Files {
		size, digest, err := refreshMetadata(definition, file.Path, allowed)
		if err != nil {
			return "", payloadError(source, file, err)
		}
		record := files[index].(map[string]any)
		record["sha256"], record["size_bytes"] = digest, size
	}
	result, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return "", err
	}
	if _, err := DecodeAndValidate(result, source); err != nil {
		return "", err
	}
	err = publishFile(dir, name, info.Mode().Perm(), func(file *os.File) error {
		if _, err := file.Write(append(result, '\n')); err != nil {
			return err
		}
		current, err := readDefinition(dir, name)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, original) {
			return fmt.Errorf("%s: definition changed during refresh", source)
		}
		return nil
	})
	return doc.ID, err
}

func refreshMetadata(definition definitionFile, path string, roots []string) (int64, string, error) {
	base, relative, err := scopedPath(definition.path, path, roots)
	if err != nil {
		return 0, "", err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return 0, "", err
	}
	defer root.Close()
	if err := rejectDefinitionPayload(root, relative, []definitionFile{definition}); err != nil {
		return 0, "", err
	}
	return hashScopedFile(root, relative)
}

func readDefinition(dir *os.Root, name string) ([]byte, error) {
	file, err := dir.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxResdefBytes+1))
	if int64(len(data)) > MaxResdefBytes {
		return nil, fmt.Errorf("resource definition exceeds %d bytes", MaxResdefBytes)
	}
	return data, err
}
