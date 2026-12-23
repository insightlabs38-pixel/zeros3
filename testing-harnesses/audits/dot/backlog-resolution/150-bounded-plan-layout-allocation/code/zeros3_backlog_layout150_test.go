package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func (r *rgPR) layout150Legacy(o *rgOpt) bool {
	np := uint64(len(o.pieces))
	for range r.n(1) {
		p := r.u()
		if p >= np {
			return false
		}
		o.hdr = append(o.hdr, o.pieces[p])
	}
	var end, p1 int64
	for range r.n(4) {
		t := end + r.i()
		n := r.i()
		p0 := p1 + r.i()
		dp := r.u()
		if n < 0 || p0 < 0 || uint64(p0) > np || dp > np-uint64(p0) {
			return false
		}
		o.units = append(o.units, rgUnit{t, t + n, int32(p0), int32(uint64(p0) + dp)})
		end, p1 = t+n, int64(uint64(p0)+dp)
	}
	for _, dst := range []*[]rgCopy{&o.copies, &o.dicts} {
		var end, off int64
		for range r.n(4) {
			c := rgCopy{tpos: end + r.i(), n: r.i()}
			c.off = off + r.i()
			b := r.u()
			if b >= uint64(max(len(o.bases), 1)) || c.n < 0 {
				return false
			}
			c.base = int32(b)
			*dst = append(*dst, c)
			end, off = c.tpos+c.n, c.off+c.n
		}
	}
	for range r.n(1) {
		o.dictN = append(o.dictN, r.i())
	}
	return !r.bad
}

func layout150Decode(t *testing.T, raw []byte, seed rgOpt, want *rgOpt) *rgOpt {
	t.Helper()
	o := seed
	r := rgPR{b: raw}
	if !r.layout(&o) || !r.done() {
		t.Fatal("valid layout refused")
	}
	if !reflect.DeepEqual(o.hdr, want.hdr) || !reflect.DeepEqual(o.units, want.units) || !reflect.DeepEqual(o.copies, want.copies) || !reflect.DeepEqual(o.dicts, want.dicts) || !reflect.DeepEqual(o.dictN, want.dictN) {
		t.Fatal("decoded geometry differs")
	}
	return &o
}
func TestBacklogLayout150(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"}
	for _, family := range []string{"source", "elf"} {
		var in [][]byte
		for _, id := range ids {
			p := filepath.Join(root, "wholetrace47", "corpus", id+".go.txt")
			if family == "elf" {
				p = filepath.Join(root, "exe71", id, "zeros3")
			}
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			in = append(in, b[:4<<20])
		}
		for _, mode := range []struct {
			name         string
			coded, resid bool
		}{{"zw2", false, false}, {"zw3", true, false}, {"zw3r", true, true}} {
			t.Run(family+"/"+mode.name, func(t *testing.T) {
				rec := layout143Encode(t, in[0], in[1], mode.coded, mode.resid)
				g, o := layout143Graph(rec)
				if e := g.layoutDelta(o, rec.b, int64(len(in[1])), nil); e != nil {
					t.Fatal(e)
				}
				seed := rgOpt{pieces: o.pieces, bases: []int32{0}}
				var w rgPW
				w.layout(o)
				got := layout150Decode(t, w.b, seed, o)
				var w2 rgPW
				w2.layout(got)
				if !bytes.Equal(w.b, w2.b) {
					t.Fatal("physical layout payload changed")
				}
				sum := sha256.Sum256(w.b)
				for rep := 0; rep < 6; rep++ {
					for k := 0; k < 2; k++ {
						old := (k+rep)%2 == 0
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						n := 0
						for i := 0; i < 40; i++ {
							x := seed
							r := rgPR{b: w.b}
							var ok bool
							if old {
								ok = r.layout150Legacy(&x)
							} else {
								ok = r.layout(&x)
							}
							if !ok || !r.done() {
								t.Fatal("layout decode")
							}
							n += len(x.copies) + len(x.units)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						if n != 40*(len(o.copies)+len(o.units)) {
							t.Fatal("count")
						}
						t.Logf("rep=%d legacy=%t bytes=%d sha=%x copies=%d units=%d ns/op=%d B/op=%d allocs/op=%d", rep, old, len(w.b), sum, len(o.copies), len(o.units), elapsed.Nanoseconds()/40, (b.TotalAlloc-a.TotalAlloc)/40, (b.Mallocs-a.Mallocs)/40)
					}
				}
			})
		}
	}
	t.Run("append-and-empty-control", func(t *testing.T) {
		o := &rgOpt{pieces: []int32{0, 1}, bases: []int32{0, 1}, hdr: []int32{0}, units: []rgUnit{{0, 64, 0, 1}}, copies: []rgCopy{{0, 32, 128, 0}, {32, 32, 64, 1}}, dicts: []rgCopy{{0, 64, 512, 1}}, dictN: []int64{64}}
		var w rgPW
		w.layout(o)
		seed := rgOpt{pieces: o.pieces, bases: o.bases, hdr: []int32{1}, units: []rgUnit{{64, 128, 1, 2}}, copies: []rgCopy{{64, 32, 32, 0}}, dicts: []rgCopy{{64, 64, 64, 0}}, dictN: []int64{32}}
		want := seed
		want.hdr = append([]int32{1}, o.hdr...)
		want.units = append([]rgUnit{{64, 128, 1, 2}}, o.units...)
		want.copies = append([]rgCopy{{64, 32, 32, 0}}, o.copies...)
		want.dicts = append([]rgCopy{{64, 64, 64, 0}}, o.dicts...)
		want.dictN = append([]int64{32}, o.dictN...)
		layout150Decode(t, w.b, seed, &want)
		var empty rgPW
		empty.layout(&rgOpt{})
		layout150Decode(t, empty.b, rgOpt{}, &rgOpt{})
		t.Logf("control=%s", fmt.Sprintf("%x", sha256.Sum256(w.b)))
	})
}
