package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeBrotliPageReserve1879(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(hcBrotliEnsureDict())
	dir := os.Getenv("ZS_DOT_BROTLI1869")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1869/data"
	}
	actual := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4110/data/pa_brotli.parquet"
	paths := []string{actual, filepath.Join(dir, "go-lines-32768.parquet"), filepath.Join(dir, "go-lines-262144.parquet"), filepath.Join(dir, "go-lines-1048576.parquet")}
	type entry struct {
		payload, plain []byte
		want, first    int
		trace          *hcBrotliz3Trace
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			ok(e)
			r := bytes.NewReader(raw)
			f, e := repPQOpen(r, int64(len(raw)), repPQLimits{})
			ok(e)
			var all []entry
			for i := range f.RowGroups {
				for j := range f.RowGroups[i].Chunks {
					c := &f.RowGroups[i].Chunks[j]
					if c.Codec != repPQCodecBrotli {
						continue
					}
					e := f.Pages(r, c, func(p *repPQPage, hdr []byte) error {
						payload, e := repPQReadPayload(r, p)
						if e != nil {
							return e
						}
						want := int(p.Uncomp)
						if p.Type == repPQPageDataV2 {
							if !p.IsComp {
								return nil
							}
							lv := int(p.DefLen) + int(p.RepLen)
							if lv < 0 || lv > len(payload) || lv > want {
								return fmt.Errorf("v2 bounds")
							}
							payload = payload[lv:]
							want -= lv
						}
						if want == 0 {
							return nil
						}
						plain, tr, e := hcBrotliz3DecodeTrace(payload, want)
						if e != nil {
							return e
						}
						if len(plain) != want {
							return fmt.Errorf("page length")
						}
						first := 0
						if len(tr.Blocks) > 0 {
							first = tr.Blocks[0].End - tr.Blocks[0].Start
						}
						all = append(all, entry{payload, plain, want, first, tr})
						return nil
					})
					ok(e)
				}
			}
			if len(all) == 0 {
				t.Fatal("no native pages")
			}
			sort.SliceStable(all, func(i, j int) bool { return all[i].first < all[j].first })
			var totalPlain, small, medium, large int64
			for _, p := range all {
				totalPlain += int64(p.want)
				if p.first <= 64<<10 {
					small++
				}
				if p.first <= 256<<10 {
					medium++
				}
				if p.first <= 1<<20 {
					large++
				}
				tr := &hcBrotliz3Trace{}
				got, e := stockBrotliDecode1879(p.payload, p.want, tr)
				ok(e)
				if !bytes.Equal(got, p.plain) || !reflect.DeepEqual(tr, p.trace) {
					t.Fatal("stock/candidate page exact")
				}

			}
			t.Logf("file=%s sha=%x pages=%d bodyBytes=%d firstMin=%d med=%d max=%d <=64K=%d <=256K=%d <=1M=%d", filepath.Base(path), sha256.Sum256(raw), len(all), totalPlain, all[0].first, all[len(all)/2].first, all[len(all)-1].first, small, medium, large)
			var selected []entry
			n := min(24, len(all))
			for i := range n {
				selected = append(selected, all[i*(len(all)-1)/max(1, n-1)])
			}
			usage := func() int64 {
				var r syscall.Rusage
				ok(syscall.Getrusage(syscall.RUSAGE_SELF, &r))
				return r.Utime.Nano() + r.Stime.Nano()
			}
			eligible := 0
			for _, p := range all {
				if hcBrotliz3_reserveFirst(p.first, len(p.payload)) {
					eligible++
				}
			}
			t.Logf("file=%s eligible=%d/%d", filepath.Base(path), eligible, len(all))
			for pair := range 4 {
				for arm := range 2 {
					stock := (pair+arm)%2 == 0
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := usage()
					start := time.Now()
					hash := sha256.New()
					var liveCap int64
					for _, p := range selected {
						tr := &hcBrotliz3Trace{}
						var got []byte
						var e error
						if stock {
							got, e = stockBrotliDecode1879(p.payload, p.want, tr)
						} else {
							got, e = hcBrotliz3_decode(p.payload, p.want, tr)
						}
						ok(e)
						if !bytes.Equal(got, p.plain) || !reflect.DeepEqual(tr, p.trace) {
							t.Fatal("panel exact")
						}
						hash.Write(got)
						liveCap = max(liveCap, int64(cap(got)))
					}
					elapsed := time.Since(start)
					c := usage() - cpu
					runtime.ReadMemStats(&z)
					t.Logf("file=%s stock=%t pair=%d wall=%v cpu=%d alloc=%d max_output_capacity=%d exact=%x", filepath.Base(path), stock, pair, elapsed, c, z.TotalAlloc-a.TotalAlloc, liveCap, hash.Sum(nil))
				}
			}
			// Four independent actual page decodes held simultaneously;
			// exact output storage and post-GC live heap, not process RSS.
			for _, stock := range []bool{true, false} {
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				var wg sync.WaitGroup
				out := make([][]byte, 4)
				errs := make(chan error, 4)
				for i := range 4 {
					p := selected[(len(selected)-1)*i/3]
					wg.Add(1)
					go func(i int, p entry) {
						defer wg.Done()
						if stock {
							v, e := stockBrotliDecode1879(p.payload, p.want, &hcBrotliz3Trace{})
							out[i] = v
							errs <- e
						} else {
							v, e := hcBrotliz3Decode(p.payload, p.want)
							out[i] = v
							errs <- e
						}
					}(i, p)
				}
				wg.Wait()
				close(errs)
				for e := range errs {
					ok(e)
				}
				runtime.GC()
				runtime.ReadMemStats(&z)
				var held int64
				for i, v := range out {
					p := selected[(len(selected)-1)*i/3]
					if !bytes.Equal(v, p.plain) {
						t.Fatal("concurrent exact")
					}
					held += int64(cap(v))
				}
				t.Logf("file=%s heldStock=%t lanes=4 outputCapacity=%d liveHeapDelta=%d", filepath.Base(path), stock, held, int64(z.HeapAlloc)-int64(a.HeapAlloc))
				runtime.KeepAlive(out)
			}
			// Exercise native compression analysis/replay of actual
			// selected pages; unsupported profile remains explicitly held.
			supported := 0
			for i := range 4 {
				p := selected[(len(selected)-1)*i/3]
				cp := repPQNewCompressor(repPQCodecBrotli, repPQLimits{})
				body, rec, e := cp.Analyze(p.payload, int64(p.want))
				if e != nil {
					t.Logf("file=%s analyzer refusal=%v", filepath.Base(path), e)
					continue
				}
				got, e := cp.Replay(rec, body)
				ok(e)
				if !bytes.Equal(body, p.plain) || !bytes.Equal(got, p.payload) {
					t.Fatal("native page replay")
				}
				supported++
			}
			t.Logf("actual page analyze/replay file=%s exact=%d/4", filepath.Base(path), supported)

			// A natural truncation and smaller legitimate declared output limit; ensure
			// all reference capacity policies preserve the stock error/output behavior.
			for _, p := range []entry{all[0], all[len(all)-1]} {
				for _, x := range []struct {
					src   []byte
					limit int
				}{{p.payload[:len(p.payload)-1], p.want}, {p.payload, p.want - 1}} {
					old, oe := stockBrotliDecode1879(x.src, x.limit, &hcBrotliz3Trace{})
					got, e := hcBrotliz3Decode(x.src, x.limit)
					if fmt.Sprint(e) != fmt.Sprint(oe) || !bytes.Equal(old, got) {
						t.Fatal("failure equivalence")
					}

				}
			}
		})
	}
}
