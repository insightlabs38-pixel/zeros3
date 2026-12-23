package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func cover167Data(t *testing.T, p string, dir bool) []byte {
	t.Helper()
	if !dir {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), 4<<20)]
	}
	var b []byte
	e := filepath.WalkDir(p, func(q string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if len(b) >= 4<<20 {
			return filepath.SkipAll
		}
		raw, e := os.ReadFile(q)
		if e != nil {
			return e
		}
		b = append(b, raw...)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return b[:min(len(b), 4<<20)]
}
func TestBacklogCover167(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, f := range []struct {
		name, path string
		dir        bool
	}{
		{"cldr-dates", "ref64-structured/cldr-dates", true},
		{"cldr-numbers", "ref72-structured/cldr-numbers", true},
		{"gateway-crd", "ref72-structured/gateway-crd", true},
		{"formatjs", "ref64-structured/formatjs-locale", true},
		{"source", "base139/zeros3.go", false},
		{"dex", "dex111-corpus/loop-20300.dex", false},
		{"elf", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", false},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw := cover167Data(t, filepath.Join(root, f.path), f.dir)
			var rows [][]byte
			var batch []compactCandidate
			known := map[[32]byte][]byte{}
			for off := 0; off+64<<10 <= len(raw); off += 64 << 10 {
				q := raw[off : off+64<<10]
				h := sha256.Sum256(q)
				if known[h] == nil {
					known[h] = q
					rows = append(rows, q)
					batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
				}
			}
			if len(rows) < 8 {
				t.Fatalf("actual records too few: %d", len(rows))
			}
			t.Logf("family=%s records=%d bytes=%d sha=%x", f.name, len(rows), len(raw), sha256.Sum256(raw))
			read := func(h [32]byte) ([]byte, error) {
				if q := known[h]; q != nil {
					return q, nil
				}
				return nil, fmt.Errorf("missing")
			}
			for rep := 0; rep < 2; rep++ {
				for k := 0; k < 2; k++ {
					extra := (rep+k)%2 == 1
					start, cpu := time.Now(), heat93CPU()
					var d, alt *packDict
					if extra {
						// Use existing "keep" candidate hook as test-only injection, zero transport bonus.
						// No claim that new context is an existing carried context.
						alt = newNativeDict(cover163Train(nativeDictSample(batch, read, 4<<20), packDictMaxBytes, 2048, 12), batch)
						d = selectNativeDictKeep(batch, read, nativeDictMaxBytes, alt, 0)
					} else {
						d = selectNativeDict(batch, read, nativeDictMaxBytes)
					}
					trainWall, trainCPU := time.Since(start), heat93CPU()-cpu
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					comp := newPackCompressor()
					comp.native = true
					comp.blockLog = nativeBlockLog
					comp.num = packNumeric
					comp.blk = d
					p, e := s.newPackBuilder(tierCold, nil, len(rows)+2)
					if e != nil {
						t.Fatal(e)
					}
					if d != nil {
						p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
					}
					at, c := time.Now(), heat93CPU()
					for i, q := range rows {
						z, codec := comp.encode(q)
						p.addEncoded(batch[i].sum, len(q), z, codec)
					}
					if d != nil {
						p.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
					}
					path, _, e := p.Finish()
					if e != nil {
						t.Fatal(e)
					}
					wall, used := time.Since(at), heat93CPU()-c
					info, entries, e := verifyPackFile(path)
					if e != nil {
						t.Fatal(e)
					}
					n := 0
					for _, x := range entries {
						if !isPackDict(x.codec) {
							if known[x.sha] == nil {
								t.Fatal("native digest")
							}
							n++
						}
					}
					if n != len(rows) {
						t.Fatal("row count")
					}
					var digest [32]byte
					if d != nil {
						digest = d.sha
					}
					t.Logf("rep=%d extra=%t selected_extra=%t context=%x pack=%d trainingCPU=%s trainingWall=%s encodeCPU=%s encodeWall=%s", rep, extra, alt != nil && d == alt, digest, info.size, trainCPU, trainWall, used, wall)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
