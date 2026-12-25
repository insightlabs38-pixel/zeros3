package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type read770 struct {
	r      io.ReaderAt
	n, ops int64
}

func (r *read770) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.n += int64(n)
	r.ops++
	return n, e
}

type shape770 struct {
	lm         liveMan
	shape      [32]byte
	bytes, ops int64
}

func nativeShape770(s *Store, lm liveMan) (shape770, error) {
	r := s.newManifestReaderAt(lm.man)
	defer r.close()
	meter := &read770{r: r}
	f, e := repSTParse(meter, lm.man.TotalLength, repSTOptions{MaxHeader: 1 << 20, MaxTensors: 4096})
	if e != nil {
		return shape770{lm: lm, bytes: meter.n, ops: meter.ops}, e
	}
	// Shape is only a candidate filter, not proof of common training ancestry.
	// Use exact tensor name, dtype and dimensions, not offsets or metadata.
	order := append([]repSTTensor(nil), f.Tensors...)
	sort.Slice(order, func(i, j int) bool { return order[i].Name < order[j].Name })
	h := sha256.New()
	var b [8]byte
	num := func(n uint64) { binary.LittleEndian.PutUint64(b[:], n); h.Write(b[:]) }
	txt := func(s string) { num(uint64(len(s))); io.WriteString(h, s) }
	txt("zeros3/reference/tensor-schema/1")
	num(uint64(len(order)))
	for _, t := range order {
		txt(t.Name)
		txt(t.DType)
		num(uint64(len(t.Shape)))
		for _, n := range t.Shape {
			num(uint64(n))
		}
	}
	var sum [32]byte
	h.Sum(sum[:0])
	return shape770{lm: lm, shape: sum, bytes: meter.n, ops: meter.ops}, nil
}
func put770(s *Store, bucket, key, path string) ([32]byte, error) {
	var sum [32]byte
	f, e := os.Open(path)
	if e != nil {
		return sum, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return sum, e
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return sum, e
	}
	h.Sum(sum[:0])
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		return sum, e
	}
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(f, true, ingestOptions{size: st.Size()})
	if e != nil {
		return sum, e
	}
	_, e = s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
	return sum, e
}
func select770(target shape770, all []shape770) []string {
	var out []string
	seen := map[string]bool{target.lm.man.ObjectSHA256: true}
	// Actual production scope extension would need independent internal-policy
	// admission. This reference considers same bucket only, no explicit policy
	// expansion and no authorization/ACL claim.
	xs := append([]shape770(nil), all...)
	sort.Slice(xs, func(i, j int) bool {
		a, b := xs[i].lm, xs[j].lm
		if !a.man.CreatedAt.Equal(b.man.CreatedAt) {
			return a.man.CreatedAt.After(b.man.CreatedAt)
		}
		return a.key < b.key
	})
	bytes := int64(0)
	for _, x := range xs {
		lm := x.lm
		if lm.bucket != target.lm.bucket || x.shape != target.shape || seen[lm.man.ObjectSHA256] {
			continue
		}
		d := lm.man.TotalLength - target.lm.man.TotalLength
		if d < 0 {
			d = -d
		}
		if d > max(int64(1<<20), target.lm.man.TotalLength/20) {
			continue
		}
		if len(out) >= 8 || lm.man.TotalLength > int64(1<<30)-bytes {
			continue
		}
		seen[lm.man.ObjectSHA256] = true
		bytes += lm.man.TotalLength
		out = append(out, lm.key)
	}
	sort.Strings(out)
	return out
}
func TestBacklogTrainingFamily770(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_770_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"b", "other"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	fixtures := []struct{ bucket, key, path string }{
		{"b", "models/amber/model.safetensors", "/tmp/zs-qwen572/base-subset.safetensors"},
		{"b", "models/cedar/model.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"},
		{"b", "models/ivory/model.safetensors", "/tmp/zs-coder584/coder-base-subset.safetensors"},
		{"b", "models/onyx/model.safetensors", "/tmp/zs-coder584/coder-instruct-subset.safetensors"},
		{"b", "models/small-base/model.safetensors", "/tmp/zs289-corpus/base-subset.safetensors"},
		{"b", "models/small-instruct/model.safetensors", "/tmp/zs289-corpus/instruct-subset.safetensors"},
		{"b", "models/layout/model.safetensors", "/tmp/zs289-corpus/different-layout.safetensors"},
		{"b", "numeric/step-000/model.safetensors", "/tmp/zs-qwen572/base-subset.safetensors"},
		{"b", "numeric/step-001/model.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"},
		{"other", "models/cedar/model.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"},
		{"b", "opaque/compiler.bin", filepath.Join(root, "ext94", "treeA", "bin", "zeros3")},
	}
	for j := 0; j < 4; j++ {
		fixtures = append(fixtures, struct{ bucket, key, path string }{"b", fmt.Sprintf("shards/%d/part.safetensors", j), fmt.Sprintf("/tmp/zs700-safetensors-fixture-JguA/rank-%05d.safetensors", j)})
	}
	original := map[string][32]byte{}
	for _, f := range fixtures {
		h, e := put770(s, f.bucket, f.key, f.path)
		if e != nil {
			t.Fatal(f.key, e)
		}
		original[f.bucket+"\x00"+f.key] = h
	}
	var all []liveMan
	if e = s.eachLiveManifest(nil, func(lm liveMan) error {
		// Restore exact complete native original before any classifier result.
		r := s.newManifestReaderAt(lm.man)
		defer r.close()
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(r, 0, lm.man.TotalLength))
		want := original[lm.bucket+"\x00"+lm.key]
		if e != nil || n != lm.man.TotalLength || !bytes.Equal(h.Sum(nil), want[:]) {
			return fmt.Errorf("original body %s %v", lm.key, e)
		}
		all = append(all, lm)
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if len(all) != len(fixtures) {
		t.Fatal("live manifest count", len(all), len(fixtures))
	}
	if vr, e := s.Verify(true); e != nil || !vr.OK() {
		t.Fatal("native deep", vr, e)
	}
	scan := func() ([]shape770, int64, int64, error) {
		var xs []shape770
		var n, ops int64
		for _, lm := range all {
			if lm.bucket != "b" || !strings.HasSuffix(lm.key, ".safetensors") {
				continue
			}
			x, e := nativeShape770(s, lm)
			n += x.bytes
			ops += x.ops
			if e != nil {
				return nil, n, ops, e
			}
			xs = append(xs, x)
		}
		return xs, n, ops, nil
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	xs, n, ops, e := scan()
	if e != nil {
		t.Fatal(e)
	}
	wall := time.Since(at)
	runtime.ReadMemStats(&b)
	t.Logf("family770 actual_native=%d parsed=%d header_logical_bytes=%d read_calls=%d buildalloc=%d buildwall=%s", len(all), len(xs), n, ops, b.TotalAlloc-a.TotalAlloc, wall)
	byKey := map[string]shape770{}
	for _, x := range xs {
		byKey[x.lm.key] = x
	}
	byShape := map[[32]byte][]shape770{}
	for _, x := range xs {
		byShape[x.shape] = append(byShape[x.shape], x)
	}
	want := map[string][]string{}
	for _, key := range []string{"models/amber/model.safetensors", "models/cedar/model.safetensors", "models/ivory/model.safetensors", "models/onyx/model.safetensors", "models/small-base/model.safetensors", "models/small-instruct/model.safetensors", "numeric/step-000/model.safetensors"} {
		tar := byKey[key]
		sc := optScopeOf("b\x00" + key)
		sib := newOptSiblings([]optScope{sc})
		for _, lm := range all {
			if lm.bucket == "b" && !strings.HasPrefix(lm.key, sc.Prefix) {
				sib.add(lm)
			}
		}
		near, _ := sib.pick()
		var dirs []string
		for _, d := range near {
			dirs = append(dirs, d.scope.Prefix)
		}
		selected := select770(tar, byShape[tar.shape])
		want[key] = selected
		t.Logf("target=%s numeric_native_dirs=%v same_schema_candidates=%v schema=%x", key, dirs, selected, tar.shape[:8])
	}
	// General/coder same exact schema may be independent variants, so treat
	// all as candidates (later actual native pricing decides).
	if len(want["models/amber/model.safetensors"]) != 3 {
		t.Fatal("expected actual same-schema nonduplicate candidates", want)
	}
	if len(want["models/small-base/model.safetensors"]) < 1 {
		t.Fatal("actual small family not recalled", want)
	}
	for rep := 0; rep < 5; rep++ {
		for arm := 0; arm < 2; arm++ {
			mode := (rep + arm) % 2
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var bytes, ops int64
			for _, key := range []string{"models/amber/model.safetensors", "models/cedar/model.safetensors", "models/ivory/model.safetensors", "models/onyx/model.safetensors", "models/small-base/model.safetensors", "models/small-instruct/model.safetensors"} {
				all := xs
				if mode == 0 {
					var e error
					var n, r int64
					all, n, r, e = scan()
					if e != nil {
						t.Fatal(e)
					}
					bytes += n
					ops += r
				} else {
					all = byShape[byKey[key].shape]
				}
				got := select770(byKey[key], all)
				if fmt.Sprint(got) != fmt.Sprint(want[key]) {
					t.Fatal("catalog equivalence", key, got, want[key])
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&b)
			t.Logf("family770 mode=%d rep=%d queries=6 header_logical_bytes=%d calls=%d alloc=%d wall=%s", mode, rep, bytes, ops, b.TotalAlloc-a.TotalAlloc, wall)
		}
	}
}
