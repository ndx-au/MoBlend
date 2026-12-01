package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/resdef"
)

// extractAssetDirs strips repeatable `--asset-dir DIR` / `--asset-dir=DIR` flags
// from args and returns (remainingArgs, assetDirs, error).
func extractAssetDirs(args []string) ([]string, []string, error) {
	var rest []string
	var dirs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--asset-dir" {
			if i+1 >= len(args) {
				return nil, nil, fmt.Errorf("--asset-dir requires a directory path")
			}
			dirs = append(dirs, args[i+1])
			i++
		} else if strings.HasPrefix(a, "--asset-dir=") {
			dirs = append(dirs, strings.TrimPrefix(a, "--asset-dir="))
		} else {
			rest = append(rest, a)
		}
	}
	return rest, dirs, nil
}

func cmdResdef(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: blendctl resdef <init|validate|inspect|index> ...")
	}
	sub := args[0]
	rest, assetDirs, err := extractAssetDirs(args[1:])
	if err != nil {
		return err
	}
	assetDirs = append(assetDirs, resdef.ParseAssetDirsEnv()...)

	switch sub {
	case "init":
		path := firstNonFlag(rest)
		if path == "" {
			return fmt.Errorf("usage: blendctl resdef init <asset-file> [--out PATH] [--no-probe]")
		}
		noProbe := hasFlag(rest, "--no-probe")
		outPath := flagValue(rest, "--out")
		blender := os.Getenv("MOBLEND_BLENDER")
		if blender == "" {
			blender, _ = exec.LookPath("blender")
		}
		doc, err := resdef.InitSidecar(context.Background(), path, blender, !noProbe)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if outPath == "" {
			stem := strings.TrimSuffix(path, filepath.Ext(path))
			outPath = stem + ".res.json"
		}
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return err
		}
		fmt.Printf("wrote %s (id=%s)\n", outPath, doc.ID)
		return nil

	case "validate":
		path := firstNonFlag(rest)
		if path == "" {
			return fmt.Errorf("usage: blendctl resdef validate <path.res.json> [--verify-hashes] [--asset-dir DIR]... [--json]")
		}
		wantJSON := hasFlag(rest, "--json")
		verifyHashes := hasFlag(rest, "--verify-hashes")
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		roots := append([]string{filepath.Dir(abs)}, assetDirs...)
		g, err := resdef.LoadGraph([]string{abs}, resdef.Options{
			AllowedRoots: roots,
			VerifyHashes: verifyHashes,
		})
		if err != nil {
			elist, ok := err.(diag.ErrorList)
			if !ok {
				elist = diag.ErrorList{{Code: "RESDEF_ERROR", Stage: "semantic", Source: path, Message: err.Error()}}
			}
			if wantJSON {
				_ = encodeJSON(map[string]any{"ok": false, "diagnostics": elist})
			} else {
				for _, d := range elist {
					fmt.Fprintln(os.Stderr, d.Error())
				}
			}
			return err
		}
		if wantJSON {
			return encodeJSON(map[string]any{"ok": true, "nodes": len(g.ByUUID), "roots": g.Roots})
		}
		fmt.Printf("OK (%d resource node(s))\n", len(g.ByUUID))
		return nil

	case "inspect":
		path := firstNonFlag(rest)
		if path == "" {
			return fmt.Errorf("usage: blendctl resdef inspect <path.res.json> [--asset-dir DIR]... [--json]")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		roots := append([]string{filepath.Dir(abs)}, assetDirs...)
		g, err := resdef.LoadGraph([]string{abs}, resdef.Options{
			AllowedRoots: roots,
			VerifyHashes: false,
		})
		if err != nil {
			return err
		}
		return encodeJSON(g)

	case "index":
		dir := firstNonFlag(rest)
		if dir == "" {
			dir = "."
		}
		entries, err := resdef.BuildIndex(dir)
		if err != nil {
			return err
		}
		return encodeJSON(entries)

	default:
		return fmt.Errorf("unknown resdef subcommand %q (init|validate|inspect|index)", sub)
	}
}
