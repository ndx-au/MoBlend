package runner

import (
	"testing"

	"github.com/ndx-au/MoBlend/internal/spec"
)

func TestReuseProofIsBoundToStepColorAndUnaffectedFrames(t *testing.T) {
	base := spec.Declaration{
		Objects: []spec.Object{{ID: "title", Type: "text", Material: &spec.Material{BaseColor: "#112233"}}},
	}
	edit := base
	edit.Animation = []spec.Track{{
		TargetID: "title", Property: "material.base_color", Interpolation: "step",
		Keys: []spec.Key{{Frame: 1, Value: "#112233"}, {Frame: 5, Value: "#FFFFFF"}, {Frame: 7, Value: "#112233"}},
	}}
	proof, err := proveColorEdit(base, edit)
	if err != nil {
		t.Fatal(err)
	}
	for frame := 1; frame <= 8; frame++ {
		if want := frame < 5 || frame >= 7; proof.unchanged(frame) != want {
			t.Errorf("frame %d reuse = %t, want %t", frame, proof.unchanged(frame), want)
		}
	}
	edit.Scene.Samples++
	if _, err := proveColorEdit(base, edit); err == nil {
		t.Error("accepted changed shared sample count")
	}
	edit.Scene = base.Scene
	edit.Animation[0].Interpolation = "ease_in_out"
	if _, err := proveColorEdit(base, edit); err == nil {
		t.Error("accepted non-step interpolation")
	}
	edit.Animation[0].Interpolation = "step"
	second := edit.Animation[0]
	second.ParamName = "ignored-by-Blender"
	edit.Animation = append(edit.Animation, second)
	if _, err := proveColorEdit(base, edit); err == nil {
		t.Error("accepted two tracks affecting the same Blender channel")
	}
}
