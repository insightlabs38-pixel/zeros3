package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogBoundedLinkedReplay2190(t *testing.T) {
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
	paths := map[string]string{}
	for _, f := range files {
		paths[f.Name] = filepath.Join(d, "data", f.Name+".lz4")
	}
	for _, q := range []string{"source-indep", "tar-indep", "zstd-indep"} {
		paths[q] = "/tmp/zs-resume/studies/1881/data/" + q + ".lz4"
	}
	paths["full-source"] = "/tmp/zs-resume/studies/2190/full-source.lz4"
	names := make([]string, 0, len(paths))
	for name := range paths {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile(paths[name])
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
					_, k, e := hcLz4z3Unmarshal(rr.b[rr.i:], lim)
					must(e)
					rr.i += k
					z.rc = rr.b[before:rr.i]
					var hist []byte
					if !desc.indep {
						hist = plain[max(0, pos-hcLz4z3_maxOff):pos]
					}
					p, s, e := hcLz4z3DecodeH(b[wire:wire+sz], hist, -1, lim)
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
				want := sha256.Sum256(b)
				arms := []func(io.Writer, []byte, io.Reader, hcLz4z3Limits) error{stockReplayFrames2190, hcLz4z3ReplayFrames}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (j + rep) % 2
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						t0 := time.Now()
						h := sha256.New()
						must(arms[arm](h, alt, bytes.NewReader(plain), lim))
						elapsed := time.Since(t0)
						runtime.ReadMemStats(&z)
						if !bytes.Equal(h.Sum(nil), want[:]) {
							t.Fatal("exact wire mismatch")
						}
						t.Logf("actual prefix-explicit=%d arm=%d rep=%d wire=%d plain=%d allocation=%d wall=%v sha=%x", c, arm, rep, len(b), len(plain), z.TotalAlloc-a.TotalAlloc, elapsed, want)
					}
				}
			}
		})
	}
}
