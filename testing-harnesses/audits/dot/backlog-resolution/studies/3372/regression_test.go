package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeVirtualOriginalClone3372(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	local := imgLocal{s}
	var fixtures []struct {
		path, sha string
		expect    int64
	}
	var p struct{ Results []struct{ File, SHA string } }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3361/out/result.json")
	must(e)
	must(json.Unmarshal(b, &p))
	for _, x := range p.Results {
		want := int64(4 << 20)
		if x.File == "ext2.vhd" {
			want = 0
		}
		fixtures = append(fixtures, struct {
			path, sha string
			expect    int64
		}{filepath.Join("/workspace/scratch/59970b1bf780/zs-vhd3360", x.File), x.SHA, want})
	}
	var q struct {
		Receipts []struct{ Name, File, SHA string }
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3369/out/result.json")
	must(e)
	must(json.Unmarshal(b, &q))
	for _, x := range q.Receipts {
		if x.Name == "vhdx-dynamic-1m" || x.Name == "vhd-fixed" || x.Name == "vhd-dynamic" {
			fixtures = append(fixtures, struct {
				path, sha string
				expect    int64
			}{filepath.Join("/workspace/scratch/59970b1bf780/zs-qemu-normal3368", x.File), x.SHA, -1})
		}
	}
	for _, x := range fixtures {
		source, e := os.ReadFile(x.path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(source)) != x.sha {
			t.Fatal("actual host source pin")
		}
		var baseline int64
		for i := 0; i < len(source); i += volDefaultBlock {
			b := source[i:min(i+volDefaultBlock, len(source))]
			if !volIsZeroAny(b) {
				baseline += int64(len(b))
			}
		}
		st, done, e := imgOpenStates(x.path, "", false, true)
		must(e)
		var predicted int64
		must(st[0].walk(0, st[0].size, func(z imgExt) error {
			if z.kind == volData && (z.off&(volDefaultBlock-1)) == (z.host&(volDefaultBlock-1)) {
				skip := (-z.off) & (volDefaultBlock - 1)
				if z.n > skip {
					predicted += (z.n - skip) &^ (volDefaultBlock - 1)
				}
			}
			return nil
		}))
		done()
		r, e := imgCapture(local, x.path, ImageCapture{Original: true, Verify: true})
		must(e)
		if len(r.Originals) != 1 {
			t.Fatal("native original capture")
		}
		o := r.Originals[0]
		if o.Cloned != predicted || x.expect >= 0 && o.Cloned != x.expect || o.Written > baseline {
			t.Fatal("exact clone economics", x.path, o.Cloned, predicted, o.Written, baseline)
		}
		f, e := os.CreateTemp(t.TempDir(), "exact")
		must(e)
		note, e := imgRestoreOriginal(local, o.Volume, o.Generation, f)
		must(e)
		_, e = f.Seek(0, 0)
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		must(f.Close())
		if fmt.Sprintf("%x", h.Sum(nil)) != x.sha || note.SHA256 != x.sha {
			t.Fatal("exact image original after clone")
		}
		t.Logf("actual %s baseline nonzero original=%d raw-written=%d cloned=%d exact original", filepath.Base(x.path), baseline, o.Written, o.Cloned)
	}
	// An immutable retained generation that does not contain the named actual
	// captured guest must not authorize a clone nor publish a false original.
	path := filepath.Join("/workspace/scratch/59970b1bf780/zs-vhd3360", "ext2.vhdx")
	r, e := imgCapture(local, path, ImageCapture{Verify: true})
	must(e)
	old := r.States[0].Generation
	w, e := s.VolumeOpenWriter(r.Volume, old)
	must(e)
	_, e = w.WriteAt([]byte{123, 45, 67}, 1024)
	must(e)
	g, e := w.Commit()
	must(e)
	must(w.Close())
	st, done, e := imgOpenStates(path, "vhdx", false, true)
	must(e)
	_, e = imgKeepOriginal(local, st[0], r.Volume, st, map[string]uint64{st[0].id: g.Gen})
	done()
	if !errors.Is(e, errImageDiff) {
		t.Fatal("mismatched captured bytes should refuse original", e)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
