package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func cpu940() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type req940 struct{ off, n int64 }

func TestBacklogRepPrefetch943(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_943_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	defer func() { repFetchObserver = nil }()
	for f, fn := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3", "rows122/data/pdal-autzen-real.laz"} {
		t.Run(fmt.Sprint(f), func(t *testing.T) {
			q, e := os.Open(filepath.Join(w, fn))
			must(e)
			defer q.Close()
			fi, e := q.Stat()
			must(e)
			size := min(int64(32<<20), fi.Size())
			if size < 32<<20 {
				t.Fatal("source too short")
			}
			var raw bytes.Buffer
			tw := tar.NewWriter(&raw)
			must(tw.WriteHeader(&tar.Header{Name: "source-body.dat", Mode: 0600, Size: size}))
			_, e = io.CopyN(tw, q, size)
			must(e)
			must(tw.Close())
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			s.setRepMode(repModePrefer)
			must(s.CreateBucket("b"))
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw.Bytes()), true, ingestOptions{size: int64(raw.Len()), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "carrier.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			must(e)
			ent, _, e := s.HeadObject("b", "carrier.tar")
			must(e)
			root, e := s.loadRepRoot(ent.manifestUUID)
			must(e)
			if root.ObjSize != int64(raw.Len()) || root.ObjSHA != sha256.Sum256(raw.Bytes()) {
				t.Fatal("root native identity")
			}
			must(s.Close())
			co := defaultCompactOptions()
			co.TargetBytes = 2 << 20
			co.MinBytes = 1
			co.Compress = true
			co.PackSmall = true
			_, e = compactStore(dir, co)
			must(e)
			rp, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
			must(e)
			if !rp.LiveSetOK {
				t.Fatal("recode proof")
			}
			s, e = OpenStore(dir)
			must(e)
			src := s.newRepSource(root.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(root.Rep)
			must(e)
			if c.Rep.Kind != repKindConcat {
				t.Fatal("native concat")
			}
			var m repMember
			for _, x := range c.Rep.Members {
				if x.Role == repStored && x.Size == size {
					m = x
					break
				}
			}
			d := src.desc(m.SHA)
			if d == nil || len(d.Refs) < 100 {
				t.Fatal("virtual descriptor")
			}
			var out bytes.Buffer
			n, sum, e := env.reconstruct(root.Rep, &out)
			must(e)
			if n != root.ObjSize || sum != root.ObjSHA || !bytes.Equal(out.Bytes(), raw.Bytes()) {
				t.Fatal("original exact")
			}
			src.close()
			body := raw.Bytes()[512 : 512+size]
			offs := make([]int64, len(d.Refs)+1)
			lengths := map[[32]byte]int64{}
			for i, x := range d.Refs {
				offs[i+1] = offs[i] + int64(x.Len)
				lengths[x.SHA] = int64(x.Len)
			}
			if offs[len(d.Refs)] != size {
				t.Fatal("descriptor extent")
			}
			for _, mode := range []string{"seq4k", "seq64k", "seq1m", "scattered4k", "shifted4k"} {
				var req []req940
				if mode == "seq4k" || mode == "seq64k" || mode == "seq1m" {
					step := int64(4096)
					if mode == "seq64k" {
						step = 65536
					}
					if mode == "seq1m" {
						step = 1 << 20
					}
					for off := int64(0); off < size; off += step {
						req = append(req, req940{off, min(step, size-off)})
					}
				} else {
					for k := 0; k < 512; k++ {
						i := (k*17 + f*23) % len(d.Refs)
						if mode == "shifted4k" {
							i = (k%8*7 + (k/128)*31) % len(d.Refs)
						}
						off := min(offs[i]+int64(k%17), size-4096)
						req = append(req, req940{off, 4096})
					}
				}
				policies := []int{0, 1, 1, 0, 0, 1}
				if os.Getenv("ZEROS3_943_RACE_SMALL") != "" {
					policies = []int{0, 1}
				}
				for _, policy := range policies {
					src = s.newRepSource(root.Descs, nil)
					tr := &packTrace{}
					s.packTrace = tr
					fetch := map[[32]byte]int{}
					demand := map[[32]byte]int{}
					var events, peak, shrinks int
					repFetchObserver = func(sum [32]byte) { fetch[sum]++; events++ }
					runtime.GC()
					var ma, mb runtime.MemStats
					runtime.ReadMemStats(&ma)
					at, cpu := time.Now(), cpu940()
					buf := make([]byte, 1<<20)
					for _, r := range req {
						first := sort.Search(len(d.Refs), func(i int) bool { return offs[i+1] > r.off })
						for i := first; i < len(d.Refs) && offs[i] < r.off+r.n; i++ {
							demand[d.Refs[i].SHA]++
						}
						before := src.preB
						var n int
						var e error
						if policy == 0 || os.Getenv("ZEROS3_943_AA") != "" {
							n, e = src.ReadAt940(m.SHA, buf[:r.n], r.off, 0)
						} else {
							n, e = src.ReadAt(m.SHA, buf[:r.n], r.off)
						}
						if e != nil || int64(n) != r.n || !bytes.Equal(buf[:n], body[r.off:r.off+r.n]) {
							t.Fatal("exact selected body", mode, r, e)
						}
						peak = max(peak, src.preB)
						if src.preB > repPrefetchCap+packRunMaxLogical {
							t.Fatal("existing bound", src.preB)
						}
						if src.preB < before {
							shrinks++
						}
					}
					elapsed, spent := time.Since(at), cpu940()-cpu
					runtime.ReadMemStats(&mb)
					repFetchObserver = nil
					var repeat, unused, missing int
					var allB, repeatB, unusedB int64
					for id, n := range fetch {
						if lengths[id] == 0 {
							t.Fatal("unexpected read identity")
						}
						allB += lengths[id] * int64(n)
						if n > 1 {
							repeat += n - 1
							repeatB += lengths[id] * int64(n-1)
						}
						if demand[id] == 0 {
							unused += n
							unusedB += lengths[id] * int64(n)
						}
					}
					for id := range demand {
						if fetch[id] == 0 {
							missing++
						}
					}
					if missing != 0 {
						t.Fatal("missing demand fetch", missing)
					}
					src.close()
					s.packTrace = nil
					t.Logf("prefetch940 file=%d mode=%s policy=%d req=%d refs=%d demand=%d fetched=%d events=%d repeat=%d repeatB=%d unused=%d unusedB=%d fetchedB=%d peak=%d shrinks=%d stored=%d calls=%d cpu=%s wall=%s alloc=%d", f, mode, policy, len(req), len(d.Refs), len(demand), len(fetch), events, repeat, repeatB, unused, unusedB, allB, peak, shrinks, tr.StoredBytes.Load(), tr.ReadAts.Load(), spent, elapsed, mb.TotalAlloc-ma.TotalAlloc)
				}
			}

			// Concurrent calls share one native request source. Global experimental observers
			// and pack tracing are off in this control; each returned range remains exact.
			shared := s.newRepSource(root.Descs, nil)
			var wg sync.WaitGroup
			errs := make(chan error, 4)
			for worker := 0; worker < 4; worker++ {
				wg.Go(func() {
					buf := make([]byte, 4096)
					for j := 0; j < 128; j++ {
						off := int64((worker*113+j*17)%(len(body)/4096)) * 4096
						n, e := shared.ReadAt(m.SHA, buf, off)
						if e != nil || n != len(buf) || !bytes.Equal(buf, body[off:off+int64(len(buf))]) {
							errs <- fmt.Errorf("shared source exact: worker %d: %v", worker, e)
							return
						}
					}
				})
			}
			wg.Wait()
			close(errs)
			for err := range errs {
				t.Fatal(err)
			}
			shared.close()
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
