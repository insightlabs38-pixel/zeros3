package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeBoundedHC2490(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2490/data"
	raw, e := os.ReadFile(d + "/manifest.json")
	must(e)
	var files []struct {
		Name            string
		N, Block, Level int
		Mode            string
		SourceSHA       string `json:"source_sha256"`
		FrameSHA        string `json:"frame_sha256"`
	}
	must(json.Unmarshal(raw, &files))
	lim := hcLz4z3Limits{}.norm()
	paths := map[string]string{}
	byName := map[string]struct {
		Level               int
		SourceSHA, FrameSHA string
	}{}
	for _, f := range files {
		paths[f.Name] = filepath.Join(d, f.Name+".lz4")
		byName[f.Name] = struct {
			Level               int
			SourceSHA, FrameSHA string
		}{f.Level, f.SourceSHA, f.FrameSHA}
	}
	paths["old-HC"] = "/tmp/zs-resume/studies/2166/data/go-b5-l9.lz4"
	paths["fast-control"] = "/tmp/zs-resume/studies/2166/data/go-b4-l0.lz4"
	paths["independent-control"] = "/tmp/zs-resume/studies/1881/data/source-indep.lz4"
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
			if q, ok := byName[name]; ok {
				h := sha256.Sum256(plain)
				f := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != q.SourceSHA || hex.EncodeToString(f[:]) != q.FrameSHA {
					t.Fatal("actual producer pin")
				}
			}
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
				actual              []hcLz4z3Seq
				end                 int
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
					z.actual = s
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
				z.end = pos
				blocks = append(blocks, z)
			}
			suffix := recipe[rr.i:]
			type variant struct {
				label string
				rec   []byte
			}
			var variants []variant
			build := func(label string, choose func(int, block) []byte) {
				alt := bytes.Clone(recipe[:start])
				for i, z := range blocks {
					alt = append(alt, z.tag)
					alt = binary.AppendUvarint(alt, z.n)
					if z.tag&1 == 0 {
						alt = append(alt, choose(i, z)...)
					}
					alt = append(alt, z.extra...)
				}
				variants = append(variants, variant{label, append(alt, suffix...)})
			}
			for _, c := range []int{0, len(blocks) / 2, len(blocks)} {
				build(fmt.Sprintf("prefix-explicit-%d", c), func(i int, z block) []byte {
					if i < c {
						return z.explicit
					}
					return z.rc
				})
			}
			if q, ok := byName[name]; ok && !desc.indep {
				for _, ext := range []bool{false, true} {
					l := &hcLz4z3HCLinked{Level: q.Level, Ext: ext}
					matched, lag := 0, 0
					preds := make([][]byte, len(blocks))
					for i, z := range blocks {
						sq, ok := l.Next(plain[:z.end], z.end)
						if !ext {
							lag = max(lag, z.end-(1<<16)-int(l.h.next-hcLz4z3_hcStart))
						}
						if z.tag&1 == 0 && ok && slices.Equal(sq, z.actual) {
							pred := hcLz4z3PredLinkHC
							if ext {
								pred = hcLz4z3PredLinkHCExt
							}
							preds[i] = (hcLz4z3Recipe{Kind: hcLz4z3KindPredicted, Pred: pred, Accel: q.Level}).Marshal()
							matched++
						}
					}
					t.Logf("actual-profile frame=%s ext=%v level=%d exactMatchingBlocks=%d maxInsertionLag=%d", name, ext, q.Level, matched, lag)
					if matched > 0 {
						build(fmt.Sprintf("exact-HC-profile-ext-%v", ext), func(i int, z block) []byte {
							if preds[i] != nil {
								return preds[i]
							}
							return z.explicit
						})
					}
				}
			}
			for _, z := range variants {
				scan := hcLz4z3_rd{b: z.rec, i: start}
				pred, level, last, bounded := hcLz4z3_hcFrameProfile(scan, desc, nb, lim)
				if desc.indep {
					bounded = false
				}
				t.Logf("route frame=%s variant=%s bounded=%v pred=%d level=%d last=%d", name, z.label, bounded, pred, level, last)
				want := sha256.Sum256(b)
				arms := []func(io.Writer, []byte, io.Reader, hcLz4z3Limits) error{stockReplayFrames2490, hcLz4z3ReplayFrames}
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 2; j++ {
						arm := (j + rep) % 2
						runtime.GC()
						var a, bm runtime.MemStats
						runtime.ReadMemStats(&a)
						st := time.Now()
						h := sha256.New()
						must(arms[arm](h, z.rec, bytes.NewReader(plain), lim))
						wall := time.Since(st)
						runtime.ReadMemStats(&bm)
						if !bytes.Equal(h.Sum(nil), want[:]) {
							t.Fatal("full exact producer wire mismatch", name, z.label, arm)
						}
						t.Logf("frame=%s variant=%s bounded=%v arm=%d rep=%d wire=%d plain=%d allocation=%d wall=%v sha=%x", name, z.label, bounded, arm, rep, len(b), len(plain), bm.TotalAlloc-a.TotalAlloc, wall, want)
					}
				}
				if bounded {
					// Preserve ordinary output and error ordering for a cut
					// plaintext and malformed metadata; no success inference.
					for _, bad := range []struct{ r, p []byte }{{z.rec, plain[:len(plain)-17]}, {z.rec[:len(z.rec)-2], plain}} {
						var x, y bytes.Buffer
						a := arms[0](&x, bad.r, bytes.NewReader(bad.p), lim)
						bErr := arms[1](&y, bad.r, bytes.NewReader(bad.p), lim)
						if a == nil || bErr == nil || a.Error() != bErr.Error() || !bytes.Equal(x.Bytes(), y.Bytes()) {
							t.Fatal("exact failure/output ordering", a, bErr, len(x.Bytes()), len(y.Bytes()))
						}
					}
				}
			}

		})
	}
}
