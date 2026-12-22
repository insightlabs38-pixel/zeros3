package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

func TestBacklogProgramCodecFrontier(t *testing.T) {
	src := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	a, e := os.ReadFile(src + "/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(src + "/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt")
	if e != nil {
		t.Fatal(e)
	}
	ja, e := os.ReadFile("/usr/share/javascript/jquery-ui/jquery-ui.js")
	if e != nil {
		t.Fatal(e)
	}
	// Controlled edits to actual shipped JS, not a claim of two actual release revisions.
	jb := bytes.Clone(ja)
	for i := 0; i < 64; i++ {
		off := (i * 7919) % (len(jb) - 64)
		copy(jb[off:], fmt.Sprintf("/* controlled version change %05d */", i))
	}
	// Real Go history and controlled more residual-heavy shape, same target source.
	residual := bytes.Clone(b)
	r := rand.New(rand.NewPCG(813, 44))
	for off := 0; off < len(residual); off += 256 << 10 {
		for j := off; j < min(off+16<<10, len(residual)); j++ {
			residual[j] = byte(r.Uint32())
		}
	}
	for _, f := range []struct {
		name string
		a, b []byte
	}{{"real-go", a, b}, {"edited-js", ja, jb}, {"go-residual", a, residual}} {
		t.Run(f.name, func(t *testing.T) {
			wp := dwDcoreDefaultWParams()
			wp.Workers = 2
			wp.Window = 1 << 20
			wp.Segment = 128 << 10
			wp.Coded = true
			ar, br := dwDcore_mem(f.a), dwDcore_mem(f.b)
			idx, e := dwDcoreBuildWIndex(ar, int64(len(f.a)), wp.Anchor, wp.Workers, nil)
			if e != nil {
				t.Fatal(e)
			}
			var def bytes.Buffer
			if _, e = dwDcoreWEncode(&def, br, int64(len(f.b)), ar, int64(len(f.a)), idx, wp); e != nil {
				t.Fatal(e)
			}
			// All policies use the same matched program and segment geometry.
			type codecArm struct {
				name string
				blob []byte
			}
			arms := []codecArm{{"fast", bytes.Clone(def.Bytes())}}
			for _, p := range []struct {
				name          string
				whole, sparse float64
			}{{"archive", 0, 0}, {"mixed", 1, 20}, {"high-price", 10, 400}} {
				var v bytes.Buffer
				ok, e := dwDcoreWLZRCRecode(&v, def.Bytes(), p.whole, p.sparse)
				if e != nil {
					t.Fatal(e)
				}
				z := bytes.Clone(def.Bytes())
				if ok {
					z = bytes.Clone(v.Bytes())
				}
				arms = append(arms, codecArm{p.name, z})
			}
			// Same offsets, all verified readbacks. A/B order rotates by repetition.
			offsets := make([]int64, 96)
			rng := rand.New(rand.NewPCG(44, 97))
			for i := range offsets {
				offsets[i] = rng.Int64N(int64(len(f.b) - 4096))
			}
			for rep := 0; rep < 3; rep++ {
				for turn := range arms {
					arm := arms[(turn+rep)%len(arms)]
					rec, e := dwDcoreOpenWRecord(bytes.NewReader(arm.blob), int64(len(arm.blob)))
					if e != nil {
						t.Fatal(e)
					}
					lzrc, all := 0, 0
					for i := range rec.frames {
						segs, e := rec.segments(i)
						if e != nil {
							t.Fatal(e)
						}
						for _, sg := range segs {
							all++
							if sg.mode&xdModeLZRC != 0 {
								lzrc++
							}
						}
					}
					now := time.Now()
					var got bytes.Buffer
					if _, e = rec.Decode(&got, ar, wp); e != nil || !bytes.Equal(got.Bytes(), f.b) {
						t.Fatalf("whole %v", e)
					}
					whole := time.Since(now)
					now = time.Now()
					for _, off := range offsets {
						p, _, e := rec.DecodeRange(ar, wp, off, 4096)
						if e != nil || !bytes.Equal(p, f.b[off:off+4096]) {
							t.Fatalf("range %v offset%d", e, off)
						}
					}
					ranges := time.Since(now)
					t.Logf("family=%s rep=%d arm=%s bytes=%d lzrc=%d/%d whole=%v ranges=%v sha=%x", f.name, rep, arm.name, len(arm.blob), lzrc, all, whole, ranges, sha256.Sum256(got.Bytes()))
				}
			}
		})
	}
}
