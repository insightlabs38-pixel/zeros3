package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func price106Verify(t *testing.T, blob, a, b []byte) {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal("published header", e)
	}
	for i, f := range h.frames {
		p, e := xdLowerFrame(&h, i, blob[f.poff:f.poff+f.plen], nil)
		if e != nil {
			t.Fatal(e)
		}
		var out []byte
		for _, o := range p.ops(nil, p.tpos, p.tpos+p.span, len(p.rel)) {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("native base geometry")
			}
			q := a[o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range q {
					out = append(out, v+o.res[j])
				}
			} else {
				out = append(out, q...)
			}
		}
		if !bytes.Equal(out, b[f.tpos:f.tpos+f.span]) {
			t.Fatal("native whole frame")
		}
	}
}
func price106Sample(t *testing.T, blob []byte, n int) float64 {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more {
		t.Fatal(e)
	}
	stride := max(1, (len(h.frames)+n-1)/n)
	var total, gain int
	for i := 0; i < len(h.frames); i += stride {
		f := h.frames[i]
		p := blob[f.poff : f.poff+f.plen]
		total += len(p)
		if f.mode&xdModeDict != 0 || len(p) <= xdLZRCMinPayload {
			continue
		}
		q, e := xdLowerFrame(&h, i, p, nil)
		if e != nil {
			t.Fatal(e)
		}
		if z := xdStaticPayload(&h, i, q, len(p)); z != nil {
			gain += len(p) - len(z)
		}
	}
	return float64(gain) / float64(max(total, 1))
}
func price106Panel(t *testing.T, name string, a, b []byte) {
	t.Helper()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(x.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: 32 << 10, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more {
		t.Fatal(e)
	}
	price106Verify(t, blob, a, b)
	published, e := xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	price106Verify(t, published, a, b)
	actual := float64(len(blob)-len(published)) / float64(len(blob))
	var stock, sample2, sample8 float64
	var times [3]time.Duration
	// Compare actual sample prices with the existing eight-frame heuristic;
	// alternating order, complete verified static trial, no change to planner.
	for r := 0; r < 6; r++ {
		for j := 0; j < 3; j++ {
			k := (r + j) % 3
			at := time.Now()
			switch k {
			case 0:
				stock = xdStaticSaving(blob)
			case 1:
				sample2 = price106Sample(t, blob, 2)
			case 2:
				sample8 = price106Sample(t, blob, 8)
			}
			times[k] += time.Since(at)
		}
	}
	t.Logf("family=%s frames=%d plan=%d published=%d actual_saving=%.8f stock=%.8f sample2=%.8f sample8=%.8f heuristic=%s trial2=%s trial8=%s planned=%x published_sha=%x", name, len(h.frames), len(blob), len(published), actual, stock, sample2, sample8, times[0], times[1], times[2], sha256.Sum256(blob), sha256.Sum256(published))
}
func TestBacklogPrice106(t *testing.T) {
	root := os.Getenv("ZEROS3_PRED91_ROOT")
	revs := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i := 1; i < len(revs); i++ {
		a, b := revs[i-1], revs[i]
		t.Run(fmt.Sprintf("source-%d", i), func(t *testing.T) {
			price106Panel(t, "source", pred91Read(t, filepath.Join(root, "wholetrace47/corpus", a+".go.txt")), pred91Read(t, filepath.Join(root, "wholetrace47/corpus", b+".go.txt")))
		})
		t.Run(fmt.Sprintf("type-%d", i), func(t *testing.T) {
			price106Panel(t, "elf-type", pred91ELF(t, filepath.Join(root, "exe71", a, "zeros3"), ".go.type"), pred91ELF(t, filepath.Join(root, "exe71", b, "zeros3"), ".go.type"))
		})
	}
	for _, f := range []struct{ name, a, b, ext string }{{"gateway", "ref72-structured/gateway-crd/01", "ref72-structured/gateway-crd/05", ".yaml"}, {"cldr", "ref64-structured/cldr-dates/01", "ref64-structured/cldr-dates/02", ".json"}} {
		t.Run(f.name, func(t *testing.T) {
			a, b := pred91Directory(t, filepath.Join(root, f.a), filepath.Join(root, f.b), f.ext, 4<<20)
			price106Panel(t, f.name, a, b)
		})
	}
}
