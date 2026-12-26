package delta

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGoDeltaClosure1965(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1964/data/expected.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []Checkpoint
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	cp := map[string]Checkpoint{}
	for _, x := range rows {
		cp[x.File] = x
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/1963/results.json")
	if e != nil {
		t.Fatal(e)
	}
	var res struct {
		Snapshots []struct {
			Table                                     string
			Version, Checkpoint, Active, ClosureBytes int64
			Paths                                     []string
		}
	}
	if e = json.Unmarshal(raw, &res); e != nil {
		t.Fatal(e)
	}
	// The previous reference emitted snake_case closure_bytes. Decode that field
	// separately to retain the exact prior receipt.
	var aux struct{ Snapshots []map[string]json.RawMessage }
	if e = json.Unmarshal(raw, &aux); e != nil {
		t.Fatal(e)
	}
	for i, r := range res.Snapshots {
		t.Run(fmt.Sprintf("%s/%d", r.Table, r.Version), func(t *testing.T) {
			path := filepath.Join("/tmp/zs-resume/studies/1963/data", r.Table)
			state, paths, chosen, e := Plan(path, r.Version, cp, false)
			if e != nil {
				t.Fatal(e)
			}
			ref := map[string]bool{}
			for _, p := range r.Paths {
				ref[p] = true
			}
			if chosen != r.Checkpoint || int64(len(state.Live)) != r.Active || !reflect.DeepEqual(ref, paths) {
				t.Fatal("independent path/active/checkpoint mismatch", chosen, len(state.Live), r.Checkpoint, r.Active)
			}
			fresh, _, _, e := Plan(path, r.Version, cp, true)
			if e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(state, fresh) {
				t.Fatal("independent current logical descriptors mismatch")
			}
			var size int64
			for p := range paths {
				f, e := os.Stat(filepath.Join(path, p))
				if e != nil {
					t.Fatal(e)
				}
				size += f.Size()
			}
			var want int64
			if e = json.Unmarshal(aux.Snapshots[i]["closure_bytes"], &want); e != nil || size != want {
				t.Fatal("actual physical closure bytes", size, want, e)
			}
			t.Logf("checkpoint=%d physical_files=%d active=%d exact_bytes=%d", chosen, len(paths), len(state.Live), size)
		})
	}
	for _, x := range []struct {
		name string
		v    int64
		want int
	}{{"dv-checkpoint", 6, 3}, {"large", 0, 1024}} {
		t.Run(x.name, func(t *testing.T) {
			root := filepath.Join("/tmp/zs-resume/studies/1964/data", x.name)
			s, p, c, e := Plan(root, x.v, cp, false)
			if e != nil || c != x.v || len(s.Live) != x.want {
				t.Fatal("actual checkpoint path", c, len(s.Live), e)
			}
			fresh, _, _, e := Plan(root, x.v, cp, true)
			if e != nil || !reflect.DeepEqual(s, fresh) {
				t.Fatal("actual checkpoint/genesis exact descriptors", e)
			}
			t.Logf("actual checkpoint=%d active=%d files=%d", c, len(s.Live), len(p))
		})
	}
}
