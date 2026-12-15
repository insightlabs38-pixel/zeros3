package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma3786On bool
var ma3786TailRows atomic.Int64

type ma3786Reader struct {
	core  io.ReaderAt
	bytes int64
}

func (r *ma3786Reader) ReadAt(p []byte, off int64) (int, error) {
	r.bytes += int64(len(p))
	return r.core.ReadAt(p, off)
}

func TestMA3786Columns(t *testing.T) {
	defer func() { ma3786On = false }()
	bins := b9GoBinaries(t)
	for _, os := range []string{"linux", "windows"} {
		t.Run(os, func(t *testing.T) {
			raw := bins[os][0]
			im, e := exeParse(raw)
			mustOK(t, e)
			canon := bytes.Clone(raw)
			tb, e := exeNormalize(canon, im)
			mustOK(t, e)
			tb, e = exeParseTables(tb.marshal(), int64(len(raw)))
			mustOK(t, e)
			exercised, corrupt := 0, 0
			for i, r := range tb.regions {
				if !r.columns() {
					continue
				}
				cps := tb.pcp[i]
				if len(cps) < 2 {
					continue
				}
				ri := i
				k := 0
				for j, st := range cps[:len(cps)-1] {
					if cps[j+1].off-st.off > 4096 && st.u > r.pcln && st.off+512 < r.size {
						k = j
						break
					}
				}
				p, q := cps[k].off, cps[k+1].off
				if q-p <= 4096 {
					continue
				}
				exercised++
				widths := [][2]int64{{p + 7, min(p+1031, q)}, {max(p, q-4096), q - 3}, {p, min(r.size, p+128<<10)}}
				for shape, ab := range widths {
					if ab[0] >= ab[1] {
						continue
					}
					rounds, repeat := 5, 12
					if testRace {
						rounds, repeat = 1, 3
					}
					for rr := 0; rr < rounds; rr++ {
						arms := []int{0, 1, 2}
						if rr%2 != 0 {
							arms = []int{2, 1, 0}
						}
						var baseline int64
						for _, a := range arms {
							ma3786On = a == 1
							ma3786TailRows.Store(0)
							reader := &ma3786Reader{core: bytes.NewReader(canon)}
							var w bytes.Buffer
							w.Grow(int(ab[1] - ab[0]))
							var x, y runtime.MemStats
							runtime.ReadMemStats(&x)
							now := time.Now()
							for rep := 0; rep < repeat; rep++ {
								w.Reset()
								mustOK(t, tb.readRegion(ri, reader, ab[0], ab[1], &w))
								if !bytes.Equal(w.Bytes(), raw[r.off+ab[0]:r.off+ab[1]]) {
									t.Fatal("function or exception column clip changed")
								}
							}
							ns := time.Since(now).Nanoseconds()
							runtime.ReadMemStats(&y)
							if baseline == 0 {
								baseline = reader.bytes
							}
							if reader.bytes != baseline {
								t.Fatal("CPU-only trial changed checked byte demand")
							}
							if shape == 0 && ma3786On && ma3786TailRows.Load() == 0 {
								t.Fatal("no trailing column skip on early real clip")
							}
							t.Logf("MA3786 price os=%s pdata=%t shape=%d r=%d arm=%d ns=%d alloc=%d read=%d tailRows=%d", os, r.pdata, shape, rr, a, ns, y.TotalAlloc-x.TotalAlloc, reader.bytes, ma3786TailRows.Load())
						}
					}
				}
				if !r.pdata && cps[k].u > r.pcln {
					st := cps[k]
					n, e := st.step(canon[r.off:r.off+r.size], 0, r, nil)
					mustOK(t, e)
					if n >= 44 && n+st.off+44 < q {
						v := bytes.Clone(canon)
						binary.LittleEndian.PutUint32(v[r.off+st.off+n+28:], ^uint32(0))
						var errs [2]string
						for a := range errs {
							ma3786On = a == 1
							var w bytes.Buffer
							if e := tb.readRegion(ri, bytes.NewReader(v), st.off, st.off+8, &w); e == nil || w.Len() != 0 {
								t.Fatal("an invalid unrequested tail was accepted or emitted bytes")
							} else {
								errs[a] = e.Error()
							}
						}
						if errs[0] != errs[1] {
							t.Fatal("tail failure class changed")
						}
						corrupt++
					}
				}
			}
			if exercised == 0 || corrupt != 1 {
				t.Fatal(fmt.Sprintf("%d checked regions, %d tail controls", exercised, corrupt))
			}
			t.Log("MA3786 exact: executable columns, checked demand, and unused-tail rejection")
		})
	}
}
