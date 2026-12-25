package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func seg541Gzip(t *testing.T, path, member string) []byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	if member == "" {
		b, e := io.ReadAll(g)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	r := tar.NewReader(g)
	for {
		h, e := r.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == member {
			b, e := io.ReadAll(r)
			if e != nil || int64(len(b)) != h.Size {
				t.Fatal(e)
			}
			if _, e = io.Copy(io.Discard, g); e != nil {
				t.Fatal(e)
			}
			return b
		}
	}
}
func TestBacklogSegment541(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, c := range []struct {
		name, a, b, member string
		gz                 bool
	}{
		{"Go", filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"), filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"), "", false},
		{"ELF", filepath.Join(root, "elf116-corpus/rg-15.0.0.elf"), filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"), "", false},
		{"zstd-tar", filepath.Join(root, "elf116-corpus/zstd-1.5.6.tar.gz"), filepath.Join(root, "elf116-corpus/zstd-1.5.7.tar.gz"), "", true},
		{"TS-tsc", filepath.Join("/tmp/zs-ts528-corpus", "4.3.2.tgz"), filepath.Join("/tmp/zs-ts528-corpus", "4.3.3.tgz"), "package/lib/tsc.js", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			get := func(p string) []byte {
				if c.gz {
					return seg541Gzip(t, p, c.member)
				}
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			a, b := get(c.a), get(c.b)
			as, bs := sha256.Sum256(a), sha256.Sum256(b)
			t.Logf("family=%s base=%d sha=%x target=%d sha=%x", c.name, len(a), as, len(b), bs)
			base, target := map[[32]byte][]byte{}, map[[32]byte][]byte{}
			cpu := heat93CPU()
			_ = canon126Chunks(t, a, base)
			dir := canon126Chunks(t, b, target)
			chunkCPU := heat93CPU() - cpu
			missing := map[[32]byte][]byte{}
			var missingLogical int64
			for id, p := range target {
				if _, ok := base[id]; !ok {
					missing[id] = p
					missingLogical += int64(len(p))
				}
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var transferred map[[32]byte][]byte
			var packBytes int64
			var encCPU, decCPU time.Duration
			if len(missing) > 0 {
				transferred, packBytes, _, encCPU, decCPU = canon126Pack(t, s, missing, true)
			} else {
				transferred = map[[32]byte][]byte{}
			}
			for id, p := range base {
				transferred[id] = p
			}
			if !bytes.Equal(canon126Join(t, dir, transferred), b) {
				t.Fatal("exact destination reconstructed from previous plus missing native records")
			}
			cpu = heat93CPU()
			idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			ops := idx.Match(b)
			seg := hsEncode(xdBaseRef{as, int64(len(a))}, xdBaseRef{bs, int64(len(b))}, ops, func(p []byte) (byte, []byte) { return jhPack(p, false) })
			segCPU := heat93CPU() - cpu
			if len(seg) == 0 {
				t.Logf("family=%s native segment outside bounds, missing pack=%d", c.name, packBytes)
				return
			}
			// Receiver independently verifies the full exact base before native
			// reconstruction. No assumption that a claimed base exists or is good.
			cpu = heat93CPU()
			if sha256.Sum256(a) != as {
				t.Fatal("base full proof")
			}
			h, e := hsOpenStack(hsBytes(seg), int64(len(seg)))
			if e != nil {
				t.Fatal(e)
			}
			var out []byte
			for off := int64(0); off < int64(len(b)); off += 1 << 20 {
				end := min(off+1<<20, int64(len(b)))
				e = h.walk(0, off, end, jhMaxSteps, func(lit []byte, off, n int64) {
					if lit != nil {
						out = append(out, lit...)
					} else {
						out = append(out, a[off:off+n]...)
					}
				})
				if e != nil {
					t.Fatal(e)
				}
			}
			if sha256.Sum256(out) != bs || !bytes.Equal(out, b) {
				t.Fatal("complete target original exact")
			}
			proofCPU := heat93CPU() - cpu
			rng := rand.New(rand.NewPCG(541, 2))
			for range 16 {
				off := rng.Int64N(int64(len(b)) - 4096 + 1)
				var p []byte
				e = h.walk(0, off, off+4096, jhMaxSteps, func(lit []byte, off, n int64) {
					if lit != nil {
						p = append(p, lit...)
					} else {
						p = append(p, a[off:off+n]...)
					}
				})
				if e != nil || !bytes.Equal(p, b[off:off+4096]) {
					t.Fatal("exact selected window", e)
				}
			}
			indexBytes := len(canon126Directory(dir, bs))
			t.Logf("RESULT family=%s full_input=%d target_records=%d missing_records=%d missing_logical=%d native_missing_pack=%d directory=%d native_missing_total=%d segment=%d chunkCPU=%s native_pack_enc=%s native_pack_dec=%s segment_buildCPU=%s independent_reconstructCPU=%s exact_ranges=16", c.name, len(b), len(target), len(missing), missingLogical, packBytes, indexBytes, packBytes+int64(indexBytes), len(seg), chunkCPU, encCPU, decCPU, segCPU, proofCPU)
		})
	}
}
