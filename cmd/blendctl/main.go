// Command blendctl is the MoBlend CLI.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/diag"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/runner"
	"github.com/ndx-au/MoBlend/internal/spec"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println(versionString())
	case "smoke":
		if err := cmdSmoke(); err != nil {
			fmt.Fprintf(os.Stderr, "smoke: %v\n", err)
			os.Exit(1)
		}
	case "pack-sha256":
		sum, err := resources.BasePackSHA256()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pack-sha256: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(sum)
	case "schema":
		_, kind, err := parseCommandOptions(os.Args[2:], map[string]bool{"--json": false})
		if err != nil {
			fmt.Fprintf(os.Stderr, "schema: %v\n", err)
			os.Exit(1)
		}
		if kind == "" {
			kind = "scene"
		}
		data, err := resources.SchemaKindJSON(kind)
		if err != nil {
			fmt.Fprintf(os.Stderr, "schema: %v\n", err)
			os.Exit(1)
		}
		os.Stdout.Write(data)
		if len(data) == 0 || data[len(data)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
	case "assets":
		if err := cmdAssets(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "assets: %v\n", err)
			os.Exit(1)
		}
	case "resdef":
		if err := cmdResdef(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "resdef: %v\n", err)
			os.Exit(1)
		}
	case "validate":
		if err := cmdValidate(os.Args[2:]); err != nil {
			os.Exit(1)
		}
	case "compile":
		if err := cmdCompile(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "compile: %v\n", err)
			os.Exit(1)
		}
	case "doctor":
		code := cmdDoctor(os.Args[2:])
		os.Exit(code)
	case "guide":
		data, err := resources.GuideMarkdown()
		if err != nil {
			fmt.Fprintf(os.Stderr, "guide: %v\n", err)
			os.Exit(1)
		}
		os.Stdout.Write(data)
		if len(data) == 0 || data[len(data)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
	case "preview":
		if err := cmdPreview(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "preview: %v\n", err)
			os.Exit(1)
		}
	case "render":
		if err := cmdRender(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "render: %v\n", err)
			os.Exit(1)
		}
	case "export":
		if err := cmdExport(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "export: %v\n", err)
			os.Exit(1)
		}
	case "storage":
		if err := cmdStorage(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "storage: %v\n", err)
			os.Exit(1)
		}
	case "prune":
		if err := cmdPrune(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "prune: %v\n", err)
			os.Exit(1)
		}
	case "inspect":
		if err := cmdInspect(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "inspect: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `blendctl — MoBlend CLI (provisional)

Usage:
  blendctl version
  blendctl pack-sha256
  blendctl schema [scene|project|module|resdef] [--json]
  blendctl assets list [--json]
  blendctl assets describe <asset-id> [--json]
  blendctl validate <scene-or-project.json> [--json] [--shot ID | --all-shots] [--asset-dir DIR]...
  blendctl compile <scene-or-project.json> --out DIR [--shot ID] [--asset-dir DIR]...
  blendctl resdef validate RESOURCE.res.json [--verify-hashes] [--asset-dir DIR]... [--json]
  blendctl resdef inspect RESOURCE.res.json [--asset-dir DIR]... [--json]
  blendctl resdef index DIR [--json]
  blendctl resdef index --root RESOURCE.res.json [--asset-dir DIR]... [--json]
  blendctl resdef prepare RESOURCE.res.json [--plan] [--asset-dir DIR]... [--json]
  blendctl resdef refresh RESOURCE.res.json [--asset-dir DIR]...
  blendctl resdef init PAYLOAD [--out RESOURCE.res.json] [--no-probe]
  blendctl inspect <project.json> [--json]
  blendctl doctor [--json] [--blender PATH]
  blendctl guide
  blendctl preview <scene-or-project.json> [--frame N] [--out DIR] [--shot ID] [--blender PATH] [--asset-dir DIR]...
  blendctl render <scene-or-project.json> [--out DIR] [--shot ID] [--blender PATH] [--timeout DURATION] [--resume JOB | --reuse-from JOB] [--asset-dir DIR]...
  blendctl export JOB --out MOVIE.mp4
  blendctl storage MOVIE --project DIR [--output DIR] [--job JOB | --frames-dir DIR]
  blendctl prune MOVIE --project DIR [--output DIR] [--job JOB]
  blendctl prune --apply PLAN.json --approve SHA256
  blendctl smoke [--out DIR]

Environment:
  MOBLEND_BLENDER     absolute path to Blender (else BLENDER, else PATH)
  MOBLEND_ASSET_DIRS  additional approved library directories (colon-separated on Linux)

validate / schema / assets / compile / guide never launch Blender.
`)
}

// version is set via -ldflags "-X main.version=..." for releases.
var version = ""

func versionString() string {
	v := version
	if v == "" {
		v = "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
	}
	return fmt.Sprintf("blendctl %s schema=%s pack=%s", v, spec.SchemaVersion, resources.PackVersion)
}

func cmdSmoke() error {
	outParent := ""
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--out" && i+1 < len(args) {
			outParent = args[i+1]
			i++
		}
	}
	if outParent != "" {
		if err := os.MkdirAll(outParent, 0o755); err != nil {
			return fmt.Errorf("create --out parent: %w", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := runner.RunSmoke(ctx, runner.SmokeOptions{
		Parent: outParent,
	})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if encErr := enc.Encode(res); encErr != nil && err == nil {
		return encErr
	}
	return err
}

func cmdAssets(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: blendctl assets list|describe ...")
	}
	raw, err := resources.CatalogueJSON()
	if err != nil {
		return err
	}
	var cat struct {
		AssetPackVersion string           `json:"asset_pack_version"`
		Assets           []map[string]any `json:"assets"`
	}
	if err := json.Unmarshal(raw, &cat); err != nil {
		return err
	}
	asJSON := hasFlag(args, "--json")
	switch args[0] {
	case "list":
		if asJSON {
			return encodeJSON(cat.Assets)
		}
		for _, a := range cat.Assets {
			fmt.Printf("%s\t%v\n", a["id"], a["type"])
		}
		return nil
	case "describe":
		rest := args[1:]
		id := firstNonFlag(rest)
		if id == "" {
			return fmt.Errorf("usage: blendctl assets describe <asset-id>")
		}
		for _, a := range cat.Assets {
			if a["id"] == id {
				return encodeJSON(a)
			}
		}
		return fmt.Errorf("unknown asset_id %q", id)
	default:
		return fmt.Errorf("unknown assets subcommand %q", args[0])
	}
}

type budgetUsage struct {
	Used    int `json:"used"`
	Maximum int `json:"maximum"`
}

type validationBudget struct {
	Objects         budgetUsage `json:"objects"`
	AnimationTracks budgetUsage `json:"animation_tracks"`
	Groups          budgetUsage `json:"groups"`
}

func measureBudget(d spec.Declaration) validationBudget {
	return validationBudget{
		Objects:         budgetUsage{Used: len(d.Objects), Maximum: spec.MaxObjects},
		AnimationTracks: budgetUsage{Used: len(d.Animation), Maximum: spec.MaxTracks},
		Groups:          budgetUsage{Used: len(d.Groups), Maximum: spec.MaxGroups},
	}
}

func printBudget(shot string, budget validationBudget) {
	if shot != "" {
		fmt.Printf("shot %s: ", shot)
	}
	fmt.Printf("objects %d/%d, animation tracks %d/%d, groups %d/%d\n", budget.Objects.Used, budget.Objects.Maximum,
		budget.AnimationTracks.Used, budget.AnimationTracks.Maximum, budget.Groups.Used, budget.Groups.Maximum)
}

func cmdValidate(args []string) error {
	options, assetDirs, path, err := parseOptions(args, map[string]bool{
		"--json": false, "--shot": true, "--all-shots": false, "--asset-dir": true,
	}, "--asset-dir")
	if err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		return err
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "usage: blendctl validate <scene-or-project.json> [--json] [--shot ID | --all-shots] [--asset-dir DIR]...")
		return fmt.Errorf("missing path")
	}
	_, wantJSON := options["--json"]
	_, allShots := options["--all-shots"]
	shot := options["--shot"]
	if allShots && shot != "" {
		err := fmt.Errorf("--shot and --all-shots are mutually exclusive")
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		return err
	}
	if allShots {
		return cmdValidateAllShots(path, wantJSON, assetDirs)
	}
	lr, err := project.LoadSceneOrProjectWithAssetDirs(path, shot, assetDirs)
	if err != nil {
		return reportValidationError(err, wantJSON)
	}
	if wantJSON {
		return encodeJSON(map[string]any{
			"ok":             true,
			"schema_version": lr.Decl.SchemaVersion,
			"project":        lr.IsProject,
			"shot":           lr.Shot,
			"files":          lr.Files,
			"budget":         measureBudget(lr.Decl),
		})
	}
	fmt.Println("OK")
	printBudget(lr.Shot, measureBudget(lr.Decl))
	return nil
}

func reportValidationError(err error, wantJSON bool) error {
	list, ok := err.(diag.ErrorList)
	if !ok {
		list = diag.ErrorList{{Code: "SPEC_JSON", Stage: "parse", Message: err.Error()}}
	}
	if wantJSON {
		_ = encodeJSON(map[string]any{"ok": false, "diagnostics": list})
	} else {
		for _, d := range list {
			fmt.Fprintln(os.Stderr, d.Error())
		}
	}
	return err
}

func cmdValidateAllShots(path string, wantJSON bool, assetDirs []string) error {
	shots, err := project.ListShots(path)
	if err != nil {
		return reportValidationError(err, wantJSON)
	}
	if len(shots) == 0 {
		args := []string{path}
		if wantJSON {
			args = append(args, "--json")
		}
		for _, dir := range assetDirs {
			args = append(args, "--asset-dir", dir)
		}
		return cmdValidate(args)
	}
	type shotBudget struct {
		Shot   string           `json:"shot"`
		Budget validationBudget `json:"budget"`
	}
	budgets := make([]shotBudget, 0, len(shots))
	var all diag.ErrorList
	for _, s := range shots {
		resolved, err := project.LoadSceneOrProjectWithAssetDirs(path, s.ID, assetDirs)
		if err != nil {
			if el, ok := err.(diag.ErrorList); ok {
				for i := range el {
					el[i].Hint = "shot " + s.ID + ": " + el[i].Hint
				}
				all = append(all, el...)
			} else {
				all = append(all, diag.Diagnostic{Code: "SHOT_VALIDATE", Stage: "semantic", Message: err.Error(), Hint: "shot " + s.ID})
			}
		} else {
			budgets = append(budgets, shotBudget{Shot: s.ID, Budget: measureBudget(resolved.Decl)})
		}
	}
	// Once every selected closure passes, check orphan listed graph inputs too.
	if len(all) == 0 {
		if _, err := project.LoadAndResolveAllListed(path, shots[0].ID); err != nil {
			if el, ok := err.(diag.ErrorList); ok {
				all = append(all, el...)
			} else {
				all = append(all, diag.Diagnostic{Code: "PROJ_VALIDATE", Stage: "semantic", Message: err.Error()})
			}
		}
	}
	if len(all) > 0 {
		return reportValidationError(all, wantJSON)
	}
	if wantJSON {
		return encodeJSON(map[string]any{"ok": true, "shots": len(shots), "shot_budgets": budgets})
	}
	fmt.Println("OK")
	for _, shot := range budgets {
		printBudget(shot.Shot, shot.Budget)
	}
	return nil
}

func cmdCompile(args []string) error {
	options, assetDirs, path, err := parseOptions(args, map[string]bool{
		"--out": true, "--shot": true, "--asset-dir": true,
	}, "--asset-dir")
	if err != nil {
		return err
	}
	outDir := options["--out"]
	if path == "" || outDir == "" {
		return fmt.Errorf("usage: blendctl compile <scene-or-project.json> --out DIR [--shot ID] [--asset-dir DIR]...")
	}
	lr, err := project.LoadSceneOrProjectWithAssetDirs(path, options["--shot"], assetDirs)
	if err != nil {
		return err
	}
	art, err := compile.CompileDeclaration(lr.Decl)
	if err != nil {
		return err
	}
	outDir, err = outputParent(outDir, lr.Shot)
	if err != nil {
		return err
	}
	outDir, err = runner.JobDir(outDir)
	if err != nil {
		return err
	}
	if err := compile.WriteToDir(outDir, art); err != nil {
		return err
	}
	if lr.SourceMap != nil {
		data, err := json.MarshalIndent(lr.SourceMap, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(outDir, "source_map.json"), append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	if lr.Resolved != nil {
		if _, err := project.WriteDependencyManifest(outDir, *lr.Resolved); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %s\nwrote %s\n", filepath.Join(outDir, art.ScriptName), filepath.Join(outDir, art.DataName))
	return nil
}

func cmdInspect(args []string) error {
	_, path, err := parseCommandOptions(args, map[string]bool{"--json": false})
	if err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("usage: blendctl inspect <project.json> [--json]")
	}
	rep, err := project.Inspect(path)
	if err != nil {
		return err
	}
	return encodeJSON(rep)
}

func cmdDoctor(args []string) int {
	options, operand, err := parseCommandOptions(args, map[string]bool{"--blender": true, "--json": false})
	if err != nil || operand != "" {
		if err == nil {
			err = fmt.Errorf("unexpected argument %q", operand)
		}
		fmt.Fprintf(os.Stderr, "doctor: %v\n", err)
		return 2
	}
	blender := options["--blender"]
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rep, err := runner.Doctor(ctx, blender)
	if _, jsonOutput := options["--json"]; jsonOutput {
		os.Stdout.Write(runner.DoctorJSON(rep))
	} else if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		if rep.Hint != "" {
			fmt.Fprintln(os.Stderr, rep.Hint)
		}
	} else {
		fmt.Printf("OK %s (%s)\n", rep.BlenderPath, rep.VersionLine)
	}
	if err != nil {
		return 3
	}
	return 0
}

func cmdPreview(args []string) error {
	return cmdApply(args, "preview", "usage: blendctl preview <scene.json> [--frame N] [--out DIR]")
}

func cmdRender(args []string) error {
	return cmdApply(args, "render", "usage: blendctl render <scene.json> [--out DIR] [--resume JOB | --reuse-from JOB]")
}

func cmdApply(args []string, mode, usage string) error {
	args, assetDirs, err := extractAssetDirs(args)
	if err != nil {
		return err
	}
	flags := map[string]bool{"--blender": true, "--out": true, "--shot": true}
	if mode == "preview" {
		flags["--frame"] = true
	} else {
		flags["--timeout"] = true
		flags["--resume"] = true
		flags["--reuse-from"] = true
	}
	options, path, err := parseCommandOptions(args, flags)
	if err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("%s", usage)
	}
	var timeout time.Duration
	if value := options["--timeout"]; value != "" {
		timeout, err = time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return fmt.Errorf("bad --timeout %q: expected a positive duration such as 15m", value)
		}
	}
	frame := 0
	frameValue, frameSpecified := options["--frame"]
	if frameSpecified {
		frame, err = strconv.Atoi(frameValue)
		if err != nil {
			return fmt.Errorf("bad --frame %q: expected an integer", frameValue)
		}
	}
	if options["--resume"] != "" && (options["--out"] != "" || options["--reuse-from"] != "") {
		return fmt.Errorf("--resume cannot be combined with --out or --reuse-from")
	}
	lr, err := project.LoadSceneOrProjectWithAssetDirs(path, options["--shot"], assetDirs)
	if err != nil {
		return err
	}
	art, err := compile.CompileDeclaration(lr.Decl)
	if err != nil {
		return err
	}
	outParent, err := outputParent(options["--out"], lr.Shot)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := runner.RunApply(ctx, runner.ApplyOptions{
		Blender:        options["--blender"],
		Parent:         outParent,
		Resolved:       lr.Resolved,
		ResourceMap:    lr.ResourceMap,
		Artifacts:      art,
		Decl:           lr.Decl,
		Mode:           mode,
		RenderFrame:    frame,
		FrameSpecified: frameSpecified,
		Timeout:        timeout,
		Resume:         options["--resume"],
		ReuseFrom:      options["--reuse-from"],
		Progress:       os.Stderr,
	})
	if encErr := encodeJSON(res); encErr != nil && err == nil {
		return encErr
	}
	return err
}

// parseCommandOptions accepts flag/operand order used by the public CLI. A
// true entry in flags requires a value. Use -- to terminate flag parsing.
func parseCommandOptions(args []string, flags map[string]bool) (map[string]string, string, error) {
	options, _, operand, err := parseOptions(args, flags, "")
	return options, operand, err
}

func parseOptions(args []string, flags map[string]bool, repeatable string) (map[string]string, []string, string, error) {
	options := make(map[string]string)
	var repeated []string
	operand := ""
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" && flags != nil {
			flags = nil
			continue
		}
		if flags == nil || !strings.HasPrefix(arg, "-") {
			if arg == "" || operand != "" {
				return nil, nil, "", fmt.Errorf("unexpected argument %q", arg)
			}
			operand = arg
			continue
		}
		name, value, inline := strings.Cut(arg, "=")
		requiresValue, allowed := flags[name]
		if !allowed {
			return nil, nil, "", fmt.Errorf("unknown option %q", name)
		}
		if _, duplicate := options[name]; duplicate {
			return nil, nil, "", fmt.Errorf("duplicate option %q", name)
		}
		if requiresValue && !inline {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return nil, nil, "", fmt.Errorf("%s requires a value", name)
			}
			value, args = args[0], args[1:]
		}
		if requiresValue && value == "" {
			return nil, nil, "", fmt.Errorf("%s requires a value", name)
		}
		if !requiresValue && inline {
			return nil, nil, "", fmt.Errorf("%s does not take a value", name)
		}
		if name == repeatable {
			repeated = append(repeated, value)
		} else {
			options[name] = value
		}
	}
	return options, repeated, operand, nil
}

func flagValue(args []string, name string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func firstNonFlag(args []string) string {
	for _, a := range args {
		if a != "" && a[0] != '-' {
			return a
		}
	}
	return ""
}

func encodeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// outputParent only accepts a validated, single-component shot directory.
func outputParent(parent, shot string) (string, error) {
	if shot != "" && !project.ValidShotID(shot) {
		return "", fmt.Errorf("invalid shot id %q", shot)
	}
	if parent == "" {
		return "", nil
	}
	root, err := filepath.Abs(parent)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	dest := root
	if shot != "" {
		dest = filepath.Join(root, shot)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(dest)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, real)
	if err != nil || relative == ".." || (len(relative) > 3 && relative[:3] == "../") {
		return "", fmt.Errorf("shot output escapes --out root")
	}
	return real, nil
}
