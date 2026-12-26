package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeZIP641569(t *testing.T) {
	counts := []int{65534, 65535, 65536}
	for _, count := range counts {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1567_FIXTURES"), fmt.Sprintf("count-%d.zip", count)))
		if e != nil {
			t.Fatal(e)
		}
		a, off, e := zipEntries(bytes.NewReader(raw), int64(len(raw)))
		if e != nil || len(a) != count {
			t.Fatal("native count", count, len(a), off, e)
		}
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", "original")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		runtime.GC()
		var x, y runtime.MemStats
		runtime.ReadMemStats(&x)
		st := time.Now()
		root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
		runtime.ReadMemStats(&y)
		if e != nil || canon.File == nil {
			t.Fatal("actual native ZIP count construction", count, e)
		}
		rebuilt, e := s.canonInflate(m, canon.SHA, canon.Size, canon.zip)
		if e != nil {
			t.Fatal("canonical cache exact replay", e)
		}
		rebuilt.close()
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(canon.File, 0, canon.Size))
		if e != nil || n != canon.Size || !bytes.Equal(h.Sum(nil), canon.SHA[:]) {
			t.Fatal("exact canonical")
		}
		src := s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != canon.SHA || size != canon.Size {
				return nil, fmt.Errorf("wrong body")
			}
			return canon.File, nil
		}}
		c, e := env.open(root.Rep)
		if e != nil || c.Rep.Kind != repKindZip {
			t.Fatal("native ZIP root", e)
		}
		segs, e := zipParse(c)
		if e != nil {
			t.Fatal(e)
		}
		stored := 0
		for _, z := range segs {
			if z.kind == zipSegStored {
				stored++
			}
		}
		if stored != count {
			t.Fatal("actual native stored entries", stored, count)
		}
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("whole native original exact", e)
		}
		t.Logf("zip641569 count=%d original=%d canonical=%d segments=%d root=%x canonical_sha=%x alloc=%d wall_ns=%d", count, len(raw), canon.Size, len(segs), root.Rep, canon.SHA, y.TotalAlloc-x.TotalAlloc, time.Since(st).Nanoseconds())
		src.close()
		canon.close()
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		_, p, e := s.GetObject("b", "original")
		if e != nil || !bytes.Equal(p, raw) {
			t.Fatal("reopen exact original", e)
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("deep", e, v.Issues)
		}
		s.Close()
		os.RemoveAll(dir)
	}
}
