package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type cramCostSource2907 struct {
	*storeRepSource
	logical int64
	calls   int
}

func (s *cramCostSource2907) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := s.storeRepSource.ReadAt(id, p, off)
	s.logical += int64(n)
	s.calls++
	return n, e
}
func cramCPU2907() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogNativeCRAMReplayCost2907(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("cram"))
	names := []string{"largeaux-java-original.cram", "largeaux-java-order0.cram", "quickcheck30-original.cram", "quickcheck30-order1.cram", "range-original.cram"}
	for _, name := range names {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cram2905", name))
		must(e)
		n, e := s.PutObject("cram", name, b, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		must(s.repBuild(m))
		root, e := s.loadRepRoot(m.ManifestUUID)
		must(e)
		src := s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		rep, e := env.loadRep(root.Rep)
		must(e)
		var at int64
		for j, x := range rep.Members {
			offset := at
			at += x.Size
			if x.Role != repDerived {
				continue
			}
			ch, e := env.loadRep(x.Child)
			must(e)
			if ch.Kind != repKindCRAMRANS {
				t.Fatal("new primitive")
			}
			if len(ch.Members) != 1 {
				t.Fatal("child")
			}
			plain := ch.Members[0].Size
			cl, e := repClosureFromSource(&repRoot{Rep: x.Child, Descs: root.Descs}, src)
			must(e)
			var logical int64
			for _, c := range cl.chunks {
				logical += c.Length
			}
			off := x.Size / 2
			count := min(int64(4096), x.Size-off)
			// Recreate a native source for each selected call. No forced GC inside timed
			// interval. Record CPU and logical component requests, independently verify bytes.
			for rep := 0; rep < 4; rep++ {
				runtime.GC()
				cpu := cramCPU2907()
				wall := time.Now()
				var fetched int64
				var calls int
				for k := 0; k < 8; k++ {
					base := s.newRepSource(root.Descs, nil)
					q := &cramCostSource2907{storeRepSource: base}
					ee := &repEnv{Src: q, Limits: repProdLimits}
					c, e := ee.open(x.Child)
					must(e)
					fn, e := repRangeReader(c, off, count)
					must(e)
					if fn == nil {
						t.Fatal("native range")
					}
					var out bytes.Buffer
					must(fn(&out))
					if !bytes.Equal(out.Bytes(), b[offset+off:offset+off+count]) {
						t.Fatal("actual selected exact", name, j)
					}
					fetched += q.logical
					calls += q.calls
					base.close()
				}
				t.Logf("actual native source=%s child=%d compressed=%d plain=%d selected=%d closure logical=%d samples=8 cpu_ns=%d wall=%s logical requested=%d calls=%d", name, j, x.Size, plain, count, logical, cramCPU2907()-cpu, time.Since(wall), fetched, calls)
			}
		}
		src.close()
	}
}
