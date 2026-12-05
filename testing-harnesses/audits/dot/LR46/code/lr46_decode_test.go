package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

type l46Ready struct {
	c      ncNumcore_nrcCfg
	eb     int
	flat   [][ncNumcore_ransM]uint32
	stream []byte
}

func l46Prepare(p []byte) (l46Ready, error) {
	if len(p) < 2 {
		return l46Ready{}, ncNumcoreErrCorrupt
	}
	c, ok := ncNumcore_cfgFromByte(p[0])
	if !ok {
		return l46Ready{}, ncNumcoreErrCorrupt
	}
	r := l46Ready{c: c, eb: int(p[1]), flat: make([][ncNumcore_ransM]uint32, c.nc)}
	pos := 2
	for i := range r.flat {
		f, n, e := ncNumcore_readFreqs(p[pos:], ncNumcoreNRCSyms)
		if e != nil {
			return l46Ready{}, e
		}
		pos += n
		t, e := ncNumcore_newTab(f)
		if e != nil {
			return l46Ready{}, e
		}
		for slot, sy := range t.dec {
			r.flat[i][slot] = uint32(t.freq[sy])<<19 | (uint32(slot)-uint32(t.start[sy]))<<7 | uint32(sy)
		}
	}
	r.stream = p[pos:]
	return r, nil
}

func BenchmarkLR46Replay(b *testing.B) {
	fit, held := l46Pairs(b, os.Getenv("LR46_CORPUS"))
	for _, width := range []int{4096, 16384, 65536} {
		glob := l46Train(fit, width, false)
		for _, cohort := range []string{"pythia-near", "smol-tuned"} {
			var chosen []l46Pair
			for _, p := range held {
				if p.tech == cohort && len(p.left) >= width {
					chosen = append(chosen, p)
				}
			}
			if len(chosen) == 0 {
				b.Fatalf("no %s windows of %d bytes", cohort, width)
			}
			for _, mode := range []string{"local-full", "local-prepared", "bank-full", "bank-prepared"} {
				b.Run(fmt.Sprintf("%s/%d/%s", cohort, width, mode), func(b *testing.B) {
					type job struct {
						pred, res, native []byte
						dt                ncNumcoreDType
						prepared          l46Ready
					}
					const jobs = 8
					frames := make([]job, 0, jobs)
					for j := 0; j < jobs; j++ {
						p := chosen[j%len(chosen)]
						start := ((j / len(chosen)) % (len(p.left) / width)) * width
						g := job{pred: p.left[start : start+width], dt: p.d}
						g.res = ncNumcoreMakeResidual(ncNumcoreRKey, p.d.Width(), p.right[start:start+width], g.pred)
						if mode == "local-full" || mode == "local-prepared" {
							g.native = ncNumcoreNRCEncode(p.d, g.res, g.pred)
							var e error
							g.prepared, e = l46Prepare(g.native)
							if e != nil {
								b.Fatal(e)
							}
						} else {
							var sel *l46Bank
							best := int(^uint(0) >> 1)
							var stream []byte
							var eb int
							for _, bank := range glob[p.dt] {
								e, y := bank.encode(p.d, g.pred, g.res)
								if y != nil && len(y) < best {
									eb, sel, stream, best = e, bank, y, len(y)
								}
							}
							if sel == nil {
								b.Fatal("benchmark requires a supported dense table")
							}
							g.native = append(append([]byte{sel.c.byte(), byte(eb)}, sel.header...), stream...)
							g.prepared = l46Ready{c: sel.c, eb: eb, flat: sel.flat, stream: stream}
						}
						check, e := l46NRCDecodeFlat(g.dt, g.prepared.stream, g.pred, len(g.pred)/g.dt.Width(), g.prepared.c, g.prepared.eb, g.prepared.flat)
						if e != nil || !bytes.Equal(check, g.res) {
							b.Fatalf("bad prepared bitstream, %v", e)
						}
						frames = append(frames, g)
					}
					b.ReportAllocs()
					b.SetBytes(int64(width))
					j := 0
					for b.Loop() {
						g := frames[j%jobs]
						j++
						var out []byte
						var e error
						if mode == "local-full" || mode == "bank-full" {
							out, e = ncNumcoreNRCDecode(g.dt, g.native, g.pred, len(g.pred)/g.dt.Width())
						} else {
							p := g.prepared
							out, e = l46NRCDecodeFlat(g.dt, p.stream, g.pred, len(g.pred)/g.dt.Width(), p.c, p.eb, p.flat)
						}
						if e != nil || !bytes.Equal(out, g.res) {
							b.Fatal("replay differs")
						}
					}
				})
			}
		}
	}
}
