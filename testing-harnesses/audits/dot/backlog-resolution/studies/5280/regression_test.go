package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func cEqual5280(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) <= 1e-8+math.Abs(y)*1e-8
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i, v := range x {
			if !cEqual5280(v, y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			if z, ok := y[k]; !ok || !cEqual5280(v, z) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}
func TestCiftiNative5280(t *testing.T) {
	base := os.Getenv("ZS_ROOT_CIFTI5280")
	read := func(p string, out any) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(base, p))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, out); e != nil {
			t.Fatal(e)
		}
	}
	var projections []struct {
		Study   int
		Label   string
		Queries []struct {
			Selectors []CiftiSelector
			Positions [][]int64
			Shape     []int64
			Raw       string `json:"raw_sha"`
		}
	}
	read("studies/5274/out/expected.json", &projections)
	var scales []struct {
		Study     int
		Label     string
		Whole     string   `json:"whole_sha"`
		Projected []string `json:"projected_sha"`
	}
	read("studies/5279/out/scaled-projection.json", &scales)
	scaleMap := map[string][]string{}
	for _, x := range scales {
		scaleMap[fmt.Sprint(x.Study)+x.Label] = x.Projected
	}
	type axisExpected struct {
		Label string
		Shape []int64
		Raw   string `json:"raw_sha"`
		Axes  []map[string]any
	}
	owners := map[string]axisExpected{}
	for _, study := range []int{5269, 5271} {
		var rows []axisExpected
		read(fmt.Sprintf("studies/%d/out/producer.json", study), &rows)
		for _, x := range rows {
			owners[fmt.Sprint(study)+x.Label] = x
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct{ env, prefix string }{{"ZS_CIFTI_BASE5280", "base"}, {"ZS_CIFTI_INTENTS5280", "intent"}, {"ZS_CIFTI_SCALE5280", "scaled"}} {
		if _, e = w.SyncDir(os.Getenv(x.env), x.prefix, FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
			t.Fatal(e)
		}
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	var firstLabel string
	var first []byte
	var firstSel []CiftiSelector
	for _, x := range projections {
		key := fmt.Sprint(x.Study) + x.Label
		expected := owners[key]
		prefix := "base"
		if x.Study == 5271 {
			prefix = "intent"
		}
		label := prefix + "/" + x.Label
		b, p, e := rd.CiftiRead(label, CiftiReadOptions{InspectOnly: true})
		if e != nil || len(b) != 0 || p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) || fmt.Sprint(p.MatrixShape) != fmt.Sprint(expected.Shape) {
			t.Fatal("inspect", label, p, e)
		}
		j, e := json.Marshal(p.Axes)
		if e != nil {
			t.Fatal(e)
		}
		var actual []map[string]any
		if e = json.Unmarshal(j, &actual); e != nil {
			t.Fatal(e)
		}
		for i, a := range actual {
			if !cEqual5280(a, expected.Axes[i]) {
				t.Fatal("semantic axes", label, i, a, expected.Axes[i])
			}
		}
		b, p, e = rd.CiftiRead(label, CiftiReadOptions{})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != expected.Raw || p.RawSHA256 != expected.Raw {
			t.Fatal("whole", label, p, e)
		}
		for i, q := range x.Queries {
			b, p, e := rd.CiftiRead(label, CiftiReadOptions{Selectors: q.Selectors})
			if e != nil || fmt.Sprint(p.ResultShape) != fmt.Sprint(q.Shape) || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Raw {
				t.Fatal("semantic raw", label, i, q, p, e)
			}
			for j, rs := range p.SelectedAxisRuns {
				xs := []int64{}
				for _, a := range rs {
					if a.OutputStart != int64(len(xs)) {
						t.Fatal("run order")
					}
					for v := a.Start; v < a.End; v++ {
						xs = append(xs, v)
					}
				}
				if fmt.Sprint(xs) != fmt.Sprint(q.Positions[j]) {
					t.Fatal("run positions", label, i, j)
				}
			}
			if firstLabel == "" {
				firstLabel = label
				first = append([]byte(nil), b...)
				firstSel = append([]CiftiSelector(nil), q.Selectors...)
			}
			b, p, e = rd.CiftiRead(label, CiftiReadOptions{Selectors: q.Selectors, ScaledFloat64: true})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != scaleMap[key][i] || p.RawSHA256 != q.Raw {
				t.Fatal("semantic scaled", label, i, p, e)
			}
			n++
		}
		t.Logf("%s actual whole and %d semantic raw+scaled exact", label, len(x.Queries))
	}
	if n != 384 || len(projections) != 12 {
		t.Fatal(n, len(projections))
	}
	var scaled struct {
		Label, Raw, SHA string
		RawSHA          string `json:"raw_sha"`
		ScaledSHA       string `json:"scaled_sha"`
		Queries         []struct {
			Lo, Hi []int64
			Raw    string `json:"raw_sha"`
			Scaled string `json:"scaled_sha"`
		}
	}
	read("studies/5279/out/producer.json", &scaled)
	label := "scaled/" + scaled.Label
	for _, q := range scaled.Queries {
		sels := make([]CiftiSelector, len(q.Lo))
		for i := range sels {
			sels[i].Kind = "indices"
			for j := q.Lo[i]; j < q.Hi[i]; j++ {
				sels[i].Indices = append(sels[i].Indices, j)
			}
		}
		b, p, e := rd.CiftiRead(label, CiftiReadOptions{Selectors: sels})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Raw || p.Nifti.Slope != .25 || p.Nifti.Inter != 2.5 {
			t.Fatal("actual scaled raw", p, e)
		}
		b, p, e = rd.CiftiRead(label, CiftiReadOptions{Selectors: sels, ScaledFloat64: true})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Scaled {
			t.Fatal("actual scaled matrix", p, e)
		}
	}
	if len(scaled.Queries) != 64 {
		t.Fatal("scaled actual count")
	}
	t.Logf("actual nontrivial CIFTI scaling 64 exact")
	for _, o := range []CiftiReadOptions{{Selectors: []CiftiSelector{{Kind: "indices", Indices: []int64{1, 1}}, {Kind: "all"}}}, {Selectors: []CiftiSelector{{Kind: "indices", Indices: []int64{0, 2}}, {Kind: "indices", Indices: []int64{0, 2}}}, MaxRunProducts: 3}, {MaxResultBytes: 1}, {MaxMetadataBytes: 1}, {MaxInputBytes: 1}, {InspectOnly: true, ScaledFloat64: true}} {
		if b, _, e := rd.CiftiRead("base/source.dconn.nii", o); e == nil || b != nil {
			t.Fatal("budget/selector control", o)
		}
	}
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(firstLabel); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if b, _, e := rd.CiftiRead(firstLabel, CiftiReadOptions{Selectors: firstSel}); e != nil || !bytes.Equal(b, first) {
		t.Fatal("old semantic source pinned", e)
	}
	nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = nr.CiftiRead(firstLabel, CiftiReadOptions{}); e == nil {
		t.Fatal("new root missing")
	}
	nr.Close()
	rd.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	j, _ := json.Marshal(firstSel)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestCiftiCLIHelper5280$", "--", "cifti-read", "--store", dir, "--gen", fmt.Sprint(root.Gen), "--selectors", string(j), root.Tree, firstLabel)
	cmd.Env = append(os.Environ(), "ZS_CIFTI5280_CLI=1")
	b, e := cmd.Output()
	if e != nil || !bytes.Equal(b, first) {
		t.Fatal("CLI", e, len(b))
	}
}
func TestCiftiCLIHelper5280(t *testing.T) {
	if os.Getenv("ZS_CIFTI5280_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
