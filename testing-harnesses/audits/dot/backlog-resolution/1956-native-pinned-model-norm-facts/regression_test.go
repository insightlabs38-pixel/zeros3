package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeModelFacts1956(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1945/manifest.json")
	ok(e)
	type source struct {
		File, SHA256 string
		Bytes        int
	}
	type expected struct {
		File, Name, Type, Acc string
		Offset, Bytes         int64
		Values, Nan, Inf      uint64
		Unit                  int
	}
	var manifest struct {
		Sources []source
		Tensors []expected
	}
	ok(json.Unmarshal(raw, &manifest))
	want := map[string]map[string]expected{}
	for _, v := range manifest.Tensors {
		if want[v.File] == nil {
			want[v.File] = map[string]expected{}
		}
		want[v.File][v.Name] = v
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("data"))
	out, e := os.Create("/tmp/zs-resume/studies/1956/out/actual.jsonl")
	ok(e)
	defer out.Close()
	enc := json.NewEncoder(out)
	type observed struct {
		File string
		ModelTensorFact
	}
	seen := 0
	var lastTree, lastFile string
	var last []ModelTensorFact
	for _, src := range manifest.Sources {
		t.Run(src.File, func(t *testing.T) {
			root := "/tmp/zs-resume/studies/1860/data"
			if strings.HasSuffix(src.File, ".safetensors") {
				root = "/tmp/zs-resume/studies/1872/data"
			}
			b, e := os.ReadFile(filepath.Join(root, src.File))
			ok(e)
			if len(b) != src.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != src.SHA256 {
				t.Fatal("actual source identity")
			}
			_, e = s.PutObject("data", src.File, b, "application/octet-stream", nil)
			ok(e)
			layout, e := authZN7Layout(bytes.NewReader(b), int64(len(b)))
			ok(e)
			var ranges []ComposeRange
			zero := 0
			at := int64(0)
			add := func(off, n int64) {
				if n > 0 {
					x := n
					ranges = append(ranges, ComposeRange{Source: &zero, Offset: off, Length: &x})
				}
			}
			for _, tt := range layout.T {
				add(at, tt.Off-at)
				add(tt.Off, tt.Len)
				at = tt.Off + tt.Len
			}
			add(at, int64(len(b))-at)
			aligned := src.File + ".aligned"
			res, e := s.Compose(t.Context(), ComposeRequest{Version: 2, Bucket: "data", Key: aligned, Sources: []ComposeSource{{Bucket: "data", Key: src.File}}, Ranges: ranges, CutAtRanges: true, SHA256: src.SHA256})
			ok(e)
			if res.SHA256 != src.SHA256 {
				t.Fatal("native aligned source")
			}
			id := newUUIDv7()
			apply := func(key, sha string, opt FileTreeApplyOptions) (FileTreeApplied, error) {
				from := ComposeSource{Bucket: "data", Key: key}
				op := FileTreeOp{Op: "compose", Path: src.File, All: true, From: &from, SHA256: sha}
				return s.FileTreeApply(id, opt, func(fn func(int, *FileTreeOp) error) error { return fn(1, &op) })
			}
			first, e := apply(aligned, src.SHA256, FileTreeApplyOptions{Create: true})
			ok(e)
			if first.Status != "committed" {
				t.Fatal("tree create")
			}
			read := func(gen uint64) []ModelTensorFact {
				var rows []ModelTensorFact
				ok(s.WalkModelFacts(t.Context(), id, gen, src.File, func(x ModelTensorFact) error { rows = append(rows, x); return nil }))
				return rows
			}
			cold := read(first.Root.Gen)
			warm := read(first.Root.Gen)
			if len(cold) != len(layout.T) || len(warm) != len(cold) {
				t.Fatal("layout row count")
			}
			hits, misses := 0, 0
			for i, r := range cold {
				x := warm[i]
				hits += x.Hits
				misses += x.Misses
				x.Hits, x.Misses = r.Hits, r.Misses
				if x != r {
					t.Fatal("cached facts changed", r.Name)
				}
				if w, yes := want[src.File][r.Name]; yes {
					seen++
					if r.Unsupported || !strings.EqualFold(w.Type, r.Type) || r.Offset != w.Offset || r.Bytes != w.Bytes || r.Count != w.Values || r.NaNs != w.Nan || r.PositiveInf+r.NegativeInf != w.Inf || r.Unit != w.Unit || r.NormSquaredUnits != w.Acc {
						t.Fatal("independent exact norm", r, w)
					}
				}
				ok(enc.Encode(observed{src.File, r}))
			}
			if hits == 0 || misses > hits/10+1 {
				t.Fatal("aligned warm native reuse", hits, misses)
			}
			t.Logf("file=%s tensors=%d warm_cached=%d warm_decoded=%d", src.File, len(warm), hits, misses)
			lastTree, lastFile, last = id, src.File, warm
			// Controlled single actual BF16 tensor change, exact old generation and
			// expected rational delta, unchanged tensor contents and cached windows.
			if src.File == "deepseek-v3-797.safetensors" {
				var pick ncNumcoreTensor
				for _, tt := range layout.T {
					if tt.DT == ncNumcoreDBF16 && tt.Len > pick.Len {
						pick = tt
					}
				}
				if pick.Len < 2 {
					t.Fatal("actual selected tensor")
				}
				var offset int64 = -1
				for j := int64(0); j < pick.Len; j += 2 {
					v := binary.LittleEndian.Uint16(b[pick.Off+j:])
					if (v>>7)&255 != 255 {
						offset = pick.Off + j
						break
					}
				}
				if offset < 0 {
					t.Fatal("finite actual value")
				}
				old := binary.LittleEndian.Uint16(b[offset:])
				next := old ^ 1
				edit := bytes.Clone(b)
				binary.LittleEndian.PutUint16(edit[offset:], next)
				sum := fmt.Sprintf("%x", sha256.Sum256(edit))
				left, right := offset, int64(len(b))-offset-2
				change := []ComposeRange{{Source: &zero, Length: &left}, {Data: edit[offset : offset+2]}, {Source: &zero, Offset: offset + 2, Length: &right}}
				changed := src.File + ".changed"
				_, e = s.Compose(t.Context(), ComposeRequest{Version: 2, Bucket: "data", Key: changed, Sources: []ComposeSource{{Bucket: "data", Key: aligned}}, Ranges: change, CutAtRanges: true, SHA256: sum})
				ok(e)
				second, e := apply(changed, sum, FileTreeApplyOptions{Expect: first.Root.Gen, Commitment: first.Root.commit})
				ok(e)
				if second.Status != "committed" {
					t.Fatal("edit generation")
				}
				now := read(second.Root.Gen)
				oldGen := read(first.Root.Gen)
				delta := func(v uint16) *big.Int {
					sq, sh, _, _, _ := mfParts(uint32(v), 7, 8)
					return new(big.Int).Lsh(new(big.Int).SetUint64(sq), sh)
				}
				changedRows, changedMiss := 0, 0
				for i, r := range now {
					changedMiss += r.Misses
					expected := cold[i]
					pinned := oldGen[i]
					pinned.Hits, pinned.Misses = expected.Hits, expected.Misses
					if pinned != expected {
						t.Fatal("old generation changed")
					}
					if r.Name == pick.Name {
						changedRows++
						z, ok := new(big.Int).SetString(expected.NormSquaredUnits, 16)
						if !ok {
							t.Fatal("expected norm")
						}
						z.Sub(z, delta(old))
						z.Add(z, delta(next))
						expected.NormSquaredUnits = z.Text(16)
					}
					r.Hits, r.Misses = expected.Hits, expected.Misses
					if r != expected {
						t.Fatal("edited coordinate or unrelated tensor mismatch", r.Name)
					}
				}
				if changedRows != 1 || changedMiss == 0 || changedMiss > hits/10+2 {
					t.Fatal("edit reuse", changedRows, changedMiss, hits)
				}
				t.Logf("actual edited tensor=%s decoded_windows=%d previous_cached=%d exact_old_and_new=true", pick.Name, changedMiss, hits)
			}
		})
	}
	if seen != len(manifest.Tensors) {
		t.Fatal("independent reference coverage", seen)
	}
	// Explicit arithmetic/nonfinite controls.
	v, e := mfCompute(ncNumcoreDF32, []byte{1, 0, 0, 0, 0, 0, 0x80, 0x7f, 0, 0, 0x80, 0xff, 1, 0, 0x80, 0x7f})
	ok(e)
	if v.hex() != "1" || v.count != 4 || v.pos != 1 || v.neg != 1 || v.nan != 1 {
		t.Fatal("float control", v)
	}
	invalid := make([]byte, 18)
	binary.LittleEndian.PutUint16(invalid, 0x7c00)
	if _, e = mfCompute(ncNumcoreDQ4_0, invalid); e == nil {
		t.Fatal("nonfinite quantized scale accepted")
	}
	if _, ok := mfDecode(v.encode(), 9); ok {
		t.Fatal("wrong cached count")
	}
	cancel, stop := context.WithCancel(t.Context())
	stop()
	if e = s.WalkModelFacts(cancel, lastTree, 0, lastFile, func(ModelTensorFact) error { return nil }); e == nil {
		t.Fatal("cancel")
	}
	vfy, e := s.Verify(true)
	ok(e)
	if !vfy.OK() {
		t.Fatal(vfy.Issues)
	}
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	var reopened []ModelTensorFact
	ok(s.WalkModelFacts(t.Context(), lastTree, 0, lastFile, func(r ModelTensorFact) error { reopened = append(reopened, r); return nil }))
	if len(reopened) != len(last) {
		t.Fatal("reopen coverage")
	}
	for i, r := range reopened {
		r.Hits, r.Misses = last[i].Hits, last[i].Misses
		if r != last[i] {
			t.Fatal("reopen fact identity")
		}
	}
}
