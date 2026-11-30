package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/ndx-au/MoBlend/internal/runner"
)

func cmdExport(args []string) error {
	options, job, err := parseCommandOptions(args, map[string]bool{"--out": true})
	if err != nil {
		return err
	}
	if job == "" || options["--out"] == "" {
		return fmt.Errorf("usage: blendctl export JOB --out MOVIE.mp4")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	result, err := runner.ExportVideo(ctx, job, options["--out"])
	if err != nil {
		return err
	}
	return encodeJSON(result)
}

func cmdStorage(args []string) error {
	options, movie, err := parseCommandOptions(args, map[string]bool{
		"--project": true, "--output": true, "--job": true, "--frames-dir": true,
	})
	if err != nil {
		return err
	}
	report, err := runner.MeasureStorage(runner.StorageOptions{
		Project: options["--project"], Output: options["--output"], Movie: movie,
		Job: options["--job"], Frames: options["--frames-dir"],
	})
	if err != nil {
		return err
	}
	return encodeJSON(report)
}

func cmdPrune(args []string) error {
	options, movie, err := parseCommandOptions(args, map[string]bool{
		"--project": true, "--output": true, "--job": true, "--apply": true, "--approve": true,
	})
	if err != nil {
		return err
	}
	if options["--apply"] == "" && options["--approve"] == "" {
		plan, err := runner.PlanPrune(runner.StorageOptions{
			Project: options["--project"], Output: options["--output"], Movie: movie, Job: options["--job"],
		})
		if err != nil {
			return err
		}
		return encodeJSON(plan)
	}
	if movie != "" || len(options) != 2 || options["--apply"] == "" || options["--approve"] == "" {
		return fmt.Errorf("usage: blendctl prune --apply PLAN.json --approve SHA256")
	}
	file, err := os.Open(options["--apply"])
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var plan runner.PrunePlan
	if err := decoder.Decode(&plan); err != nil {
		return fmt.Errorf("read prune plan: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("unexpected data after prune plan")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	result, err := runner.ApplyPrune(ctx, plan, options["--approve"])
	if err != nil {
		return err
	}
	return encodeJSON(result)
}
