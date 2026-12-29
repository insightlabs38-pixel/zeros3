package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

func TestBacklogNativeProofCacheNoCopy3937(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var ap []struct{ File string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3909/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &ap))
	s, e := OpenStore(t.TempDir())
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	for _, x := range ap {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS3927_ARROW"), x.File))
		must(e)
		f, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(raw, 0)
		must(e)
		if n != len(raw) {
			t.Fatal("source")
		}
		must(f.Close())
	}
	f, e := w.OpenFile("/hole", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	must(f.Truncate(32 << 20))
	must(f.Close())
	root, e := w.Commit()
	must(e)
	must(w.Close())
	var cases []struct {
		File         string
		SourceRanges []struct{ Offset, Length int64 } `json:"source_ranges"`
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3909/out/result.json")
	must(e)
	must(json.Unmarshal(b, &cases))
	type frame struct {
		name    string
		q       []FileTreeProofRange
		logical int64
		raw     []byte
	}
	frames := []frame{{name: "sparse32MiB", q: []FileTreeProofRange{{"/hole", 0, 32 << 20}}, logical: 32 << 20}}
	for _, i := range []int{0, 7, 20, 28, 39} {
		v := cases[i]
		f := frame{name: fmt.Sprintf("actual-%d", i)}
		for _, r := range v.SourceRanges {
			f.q = append(f.q, FileTreeProofRange{"/" + v.File, r.Offset, r.Length})
			f.logical += r.Length
		}
		frames = append(frames, f)
	}
	for i := range frames {
		f := &frames[i]
		f.raw, e = s.FileTreeRangeProof(root.Tree, root.Gen, f.q, 32<<20, f.logical)
		must(e)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	must(s.Close())
	alloc := func(op func() error) uint64 {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		must(op())
		runtime.ReadMemStats(&b)
		return b.TotalAlloc - a.TotalAlloc
	}
	for _, f := range frames {
		cache, e := NewFileTreeProofCache(root.Tree, root.Gen, root.commit, 4<<20)
		must(e)
		oldEncode := func() ([]byte, *FileTreeProofCache, error) {
			if _, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, f.q, f.raw, int64(len(f.raw)), f.logical); e != nil {
				return nil, nil, e
			}
			return ftProofDeltaEnvelope(cache, f.q, f.raw, int64(len(f.raw)), 32<<20, f.logical, true)
		}
		newEncode := func() ([]byte, *FileTreeProofCache, error) {
			return EncodeFileTreeProofDelta(cache, f.q, f.raw, int64(len(f.raw)), 32<<20, f.logical)
		}
		old, os, e := oldEncode()
		must(e)
		new, ns, e := newEncode()
		must(e)
		if !bytes.Equal(old, new) || os.RetainedBytes() != ns.RetainedBytes() || cache.RetainedBytes() != 0 {
			t.Fatal("encode exact")
		}
		oldDecode := func() ([]FileTreeProofResult, *FileTreeProofCache, error) {
			raw, next, e := ftProofDeltaEnvelope(cache, f.q, new, int64(len(f.raw)), int64(len(new)), f.logical, false)
			if e != nil {
				return nil, nil, e
			}
			v, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, f.q, raw, int64(len(raw)), f.logical)
			return v, next, e
		}
		newDecode := func() ([]FileTreeProofResult, *FileTreeProofCache, error) {
			return VerifyFileTreeProofDelta(cache, f.q, new, int64(len(f.raw)), int64(len(new)), f.logical)
		}
		a, ac, e := oldDecode()
		must(e)
		b, bc, e := newDecode()
		must(e)
		if !reflect.DeepEqual(a, b) || ac.RetainedBytes() != bc.RetainedBytes() {
			t.Fatal("decode exact")
		}
		// Rotate matched operation order; allocation only, not elapsed claims.
		var results [4][]uint64
		ops := []func() error{
			func() error { v, c, e := oldEncode(); runtime.KeepAlive(v); runtime.KeepAlive(c); return e },
			func() error { v, c, e := newEncode(); runtime.KeepAlive(v); runtime.KeepAlive(c); return e },
			func() error { v, c, e := oldDecode(); runtime.KeepAlive(v); runtime.KeepAlive(c); return e },
			func() error { v, c, e := newDecode(); runtime.KeepAlive(v); runtime.KeepAlive(c); return e },
		}
		for r := 0; r < 3; r++ {
			for j := 0; j < 4; j++ {
				k := (r + j) % 4
				results[k] = append(results[k], alloc(ops[k]))
			}
		}
		var med [4]uint64
		for i := range results {
			slices.Sort(results[i])
			med[i] = results[i][1]
		}
		if f.name == "sparse32MiB" && med[0] < med[1]+(16<<20) {
			t.Fatal("missing sparse output allocation", med)
		}
		t.Logf("actual direct proof case=%s logical=%d raw=%d delta=%d encodeOld=%d encodeNew=%d verifyOld=%d verifyNew=%d", f.name, f.logical, len(f.raw), len(new), med[0], med[1], med[2], med[3])
	}
}
