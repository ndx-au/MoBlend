package runner

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/ndx-au/MoBlend/internal/spec"
)

func prepareEditReuse(opt ApplyOptions, progress *SequenceProgress, destination string) error {
	source, err := filepath.Abs(opt.ReuseFrom)
	if err != nil {
		return err
	}
	if err := checkJobFolders(source); err != nil {
		return err
	}
	lock, err := LockJob(source)
	if err != nil {
		return err
	}
	defer lock.Close()
	prior, err := ReadSequenceProgress(source)
	if err != nil {
		return fmt.Errorf("read source job: %w", err)
	}
	before := prior.Identity
	before.RunbookSHA256 = progress.Identity.RunbookSHA256
	if !reflect.DeepEqual(before, progress.Identity) {
		return fmt.Errorf("reuse source and destination differ in shared render inputs")
	}
	if err := prior.checkReusableRuntime(); err != nil {
		return err
	}
	if err := verifyJobInputs(source, opt, prior.Identity); err != nil {
		return err
	}
	var manifest Manifest
	if err := readRegularJSON(filepath.Join(source, "out", "manifest.json"), &manifest); err != nil {
		return err
	}
	scene := prior.Identity.Workload
	if manifest.Status != "complete" || manifest.Mode != "render" ||
		manifest.Outputs["sequence_identity_sha256"] != prior.IdentitySHA256 ||
		len(prior.Frames) != scene.FrameEnd-scene.FrameStart+1 {
		return fmt.Errorf("reuse source must be a completed render with its full verified inventory")
	}
	var original spec.Declaration
	if err := readRegularJSON(filepath.Join(source, "out", opt.Artifacts.DataName), &original); err != nil {
		return err
	}
	proof, err := proveColorEdit(original, opt.Decl)
	if err != nil {
		return err
	}
	for _, record := range prior.Frames {
		if !proof.unchanged(record.Frame) {
			continue
		}
		if err := CheckSequenceFrame(source, record); err != nil {
			return fmt.Errorf("verify source frame %d: %w", record.Frame, err)
		}
		input := filepath.Join(source, "out", "frames", record.File)
		output := filepath.Join(destination, record.File)
		if err := writeAtomicTo(output, func(f *os.File) error {
			src, err := openRegular(input)
			if err != nil {
				return err
			}
			defer src.Close()
			_, err = io.Copy(f, src)
			return err
		}); err != nil {
			return err
		}
		if digest, err := hashRegularFile(output); err != nil || digest != record.SHA256 {
			return fmt.Errorf("copied frame %d does not match source record", record.Frame)
		}
		record.SourceIdentity = prior.IdentitySHA256
		progress.Frames = append(progress.Frames, record)
	}
	progress.Effective = prior.Effective
	return nil
}

type stepColorEdit struct {
	before, after *spec.Track
	base          string
}

// proveColorEdit compares the entire remaining declaration after isolating one
// text material channel. It deliberately admits only constant interpolation.
func proveColorEdit(before, after spec.Declaration) (stepColorEdit, error) {
	bad := fmt.Errorf("reuse requires one text base-color step track edit with unchanged shared inputs")
	var proof stepColorEdit
	bTracks, aTracks := before.Animation, after.Animation
	before.Animation, after.Animation = nil, nil
	b, err := json.Marshal(before)
	if err != nil {
		return proof, err
	}
	a, err := json.Marshal(after)
	if err != nil {
		return proof, err
	}
	if !reflect.DeepEqual(b, a) {
		return proof, bad
	}
	proven := false
	for _, obj := range before.Objects {
		if obj.Type != "text" || obj.Material == nil {
			continue
		}
		bTrack, bref, bUnique := extractColorTrack(bTracks, obj.ID)
		aTrack, aref, aUnique := extractColorTrack(aTracks, obj.ID)
		if !bUnique || !aUnique {
			return proof, bad
		}
		if reflect.DeepEqual(bTrack, aTrack) {
			continue
		}
		if proven || !isStepColor(bTrack) || !isStepColor(aTrack) || !reflect.DeepEqual(bref, aref) {
			return proof, bad
		}
		proof = stepColorEdit{before: bTrack, after: aTrack, base: obj.Material.BaseColor}
		proven = true
	}
	if !proven {
		return proof, bad
	}
	return proof, nil
}

func extractColorTrack(tracks []spec.Track, id string) (*spec.Track, []spec.Track, bool) {
	var result *spec.Track
	var remainder []spec.Track
	for i := range tracks {
		t := &tracks[i]
		if t.TargetID == id && t.Property == "material.base_color" {
			if result != nil || t.ParamName != "" {
				return nil, nil, false
			}
			result = t
		} else {
			remainder = append(remainder, *t)
		}
	}
	return result, remainder, true
}

func isStepColor(track *spec.Track) bool {
	if track == nil {
		return true
	}
	if track.Interpolation != "step" || len(track.Keys) == 0 {
		return false
	}
	for i, key := range track.Keys {
		if _, ok := key.Value.(string); !ok || (i > 0 && key.Frame <= track.Keys[i-1].Frame) {
			return false
		}
	}
	return true
}

func (p stepColorEdit) unchanged(frame int) bool {
	return strings.EqualFold(p.colorAt(p.before, frame), p.colorAt(p.after, frame))
}

func (p stepColorEdit) colorAt(track *spec.Track, frame int) string {
	if track == nil {
		return p.base
	}
	i := sort.Search(len(track.Keys), func(i int) bool { return track.Keys[i].Frame > frame })
	if i > 0 {
		i--
	}
	return track.Keys[i].Value.(string)
}
