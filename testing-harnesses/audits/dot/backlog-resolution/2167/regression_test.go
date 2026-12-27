package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type profile2167 struct{ pred, accel, index int }

func scan2167(r hcLz4z3_rd, d hcLz4z3_descriptor, nb uint64, lim hcLz4z3Limits, meta bool) (profile2167, error) {
	for i := uint64(0); i < nb; i++ {
		tag, e := r.take(1)
		if e != nil {
			return profile2167{}, e
		}
		if tag[0] > 3 || (tag[0]&2 != 0 && !d.bcks) {
			return profile2167{}, hcLz4z3_recipeErr("block tag %d", tag[0])
		}
		if _, e = r.uv(uint64(d.bmax)); e != nil {
			return profile2167{}, e
		}
		if tag[0]&1 == 0 {
			fn := hcLz4z3Unmarshal
			if meta {
				fn = recipeMeta2167
			}
			rc, k, e := fn(r.b[r.i:], lim)
			if e != nil {
				return profile2167{}, e
			}
			r.i += k
			if hcLz4z3_isLinkPred(rc) {
				return profile2167{rc.Pred, rc.Accel, int(i)}, nil
			}
		}
		if tag[0]&2 != 0 {
			if _, e = r.take(4); e != nil {
				return profile2167{}, e
			}
		}
	}
	return profile2167{index: -1}, nil
}
func TestBacklogLZ4RecipeProfileDiscovery2167(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2166"
	raw, e := os.ReadFile(d + "/manifest.json")
	must(e)
	var files []struct{ Name string }
	must(json.Unmarshal(raw, &files))
	lim := hcLz4z3Limits{}.norm()
	for _, q := range files {
		t.Run(q.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(d, "data", q.Name+".lz4"))
			must(e)
			plain, recipe, _, e := hcLz4z3AnalyzeFrames(b, lim)
			must(e)
			rr := hcLz4z3_rd{b: recipe, i: 1}
			hl, e := rr.uv(64)
			must(e)
			hdr, e := rr.take(hl)
			must(e)
			desc, e := hcLz4z3_parseDescriptor(hdr)
			must(e)
			nb, e := rr.uv(uint64(lim.MaxBlocks))
			must(e)
			start := rr.i
			pos, wire := 0, desc.hl
			type block struct {
				tag                 byte
				n                   uint64
				rc, explicit, extra []byte
			}
			blocks := make([]block, 0, nb)
			for i := uint64(0); i < nb; i++ {
				tag, e := rr.take(1)
				must(e)
				n, e := rr.uv(uint64(desc.bmax))
				must(e)
				z := block{tag: tag[0], n: n}
				sz := int(binary.LittleEndian.Uint32(b[wire:]) & 0x7fffffff)
				wire += 4
				if tag[0]&1 == 0 {
					before := rr.i
					rc, k, e := hcLz4z3Unmarshal(rr.b[rr.i:], lim)
					must(e)
					rr.i += k
					z.rc = rr.b[before:rr.i]
					m, k2, e := recipeMeta2167(z.rc, lim)
					must(e)
					if m.Kind != rc.Kind || m.Pred != rc.Pred || m.Accel != rc.Accel || m.Prefix != rc.Prefix || k != k2 {
						t.Fatal("metadata mismatch")
					}
					p, s, e := hcLz4z3DecodeH(b[wire:wire+sz], plain[max(0, pos-hcLz4z3_maxOff):pos], -1, lim)
					must(e)
					if !bytes.Equal(p, plain[pos:pos+int(n)]) {
						t.Fatal("decoded block")
					}
					z.explicit = (hcLz4z3Recipe{Kind: hcLz4z3KindExplicit, Seqs: s}).Marshal()
				}
				if tag[0]&2 != 0 {
					z.extra, e = rr.take(4)
					must(e)
				}
				wire += sz
				if desc.bcks {
					wire += 4
				}
				pos += int(n)
				blocks = append(blocks, z)
			}
			suffix := recipe[rr.i:]
			for _, c := range []int{0, len(blocks) / 2, len(blocks)} {
				alt := bytes.Clone(recipe[:start])
				for i, z := range blocks {
					alt = append(alt, z.tag)
					alt = binary.AppendUvarint(alt, z.n)
					if z.tag&1 == 0 {
						p := z.rc
						if i < c {
							p = z.explicit
						}
						alt = append(alt, p...)
					}
					alt = append(alt, z.extra...)
				}
				alt = append(alt, suffix...)
				var out bytes.Buffer
				must(hcLz4z3ReplayFrames(&out, alt, bytes.NewReader(plain), lim))
				if !bytes.Equal(out.Bytes(), b) {
					t.Fatal("actual alternative wire mismatch")
				}
				r := hcLz4z3_rd{b: alt, i: start}
				want, e := scan2167(r, desc, nb, lim, false)
				must(e)
				got, e := scan2167(r, desc, nb, lim, true)
				must(e)
				if got != want {
					t.Fatalf("profile scan %v vs %v", got, want)
				}
				// Every prefix of up to 128 metadata bytes near exact start compares stock parser behavior.
				for i := start; i < min(len(alt), start+128); i++ {
					small := hcLz4z3_rd{b: alt[:i], i: start}
					a, e := scan2167(small, desc, nb, lim, false)
					x, f := scan2167(small, desc, nb, lim, true)
					if a != x || fmt.Sprint(e) != fmt.Sprint(f) {
						t.Fatal("truncated metadata mismatch")
					}
				}
				for _, meta := range []bool{false, true} {
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for j := 0; j < 8; j++ {
						v, e := scan2167(r, desc, nb, lim, meta)
						must(e)
						if v != want {
							t.Fatal("repeat proof")
						}
					}
					runtime.ReadMemStats(&z)
					t.Logf("actual prefix-explicit=%d profile=%+v metadata=%t recipe=%d alloc=%d wall=%v", c, want, meta, len(alt), z.TotalAlloc-a.TotalAlloc, time.Since(t0))
				}
			}
		})
	}
}
