package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type dp431Input struct {
	batch []compactCandidate
	rows  map[[32]byte][]byte
	all   [][]byte
}

func dp431Make(t *testing.T, b []byte) dp431Input {
	t.Helper()
	x := dp431Input{rows: map[[32]byte][]byte{}}
	for at := 0; at+64<<10 <= len(b) && len(x.batch) < 32; at += 64 << 10 {
		p := b[at : at+64<<10]
		h := sha256.Sum256(p)
		if x.rows[h] != nil {
			continue
		}
		x.rows[h] = p
		x.all = append(x.all, p)
		x.batch = append(x.batch, compactCandidate{sum: h, size: int64(len(p))})
	}
	if len(x.batch) < 8 {
		t.Fatal("actual record coverage", len(x.batch))
	}
	return x
}
func dp431Tree(t *testing.T, dir string) []byte {
	t.Helper()
	var files []string
	if e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ".yaml" {
			files = append(files, p)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	slices.Sort(files)
	var out []byte
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, b...)
		if len(out) >= 3<<20 {
			break
		}
	}
	return out
}
func TestBacklogDictionaryPool431(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	prior := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = prior }()
	var families []struct {
		name     string
		versions [][]byte
	}
	var goHist [][]byte
	for _, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		goHist = append(goHist, b)
	}
	families = append(families, struct {
		name     string
		versions [][]byte
	}{"Go", goHist})
	var gw [][]byte
	for i := 1; i <= 5; i++ {
		gw = append(gw, dp431Tree(t, filepath.Join(root, "ref72-structured", "gateway-crd", fmt.Sprintf("%02d", i))))
	}
	families = append(families, struct {
		name     string
		versions [][]byte
	}{"Gateway", gw})
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			inputs := []dp431Input{}
			for _, v := range f.versions {
				inputs = append(inputs, dp431Make(t, v))
			}
			first := inputs[0]
			d := newNativeDict(coverPackDict(first.all, packDictMaxBytes), first.batch)
			if d == nil {
				t.Fatal("actual shared candidate dictionary")
			}
			var baseline, forced, baselineDup, forcedDup int64
			seenBase, seenForced := map[[32]byte]bool{}, map[[32]byte]bool{}
			for i, x := range inputs {
				for _, shared := range []bool{false, true} {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					read := func(h [32]byte) ([]byte, error) {
						p := x.rows[h]
						if p == nil {
							return nil, fmt.Errorf("missing actual record")
						}
						return p, nil
					}
					var p string
					at := time.Now()
					if !shared {
						p, _, e = s.stagePack(tierCold, x.batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					} else {
						if x.rows[d.sha] != nil || x.rows[d.copySHA] != nil {
							t.Fatal("dictionary name collision")
						}
						c := newPackCompressor()
						c.native = true
						c.blockLog = nativeBlockLog
						c.num = packNumeric
						c.blk = d
						b, e := s.newPackBuilder(tierCold, nil, len(x.batch)+2)
						if e != nil {
							t.Fatal(e)
						}
						b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
						for _, r := range x.batch {
							raw := x.rows[r.sum]
							z, k := c.encode(raw)
							b.addEncoded(r.sum, len(raw), z, k)
						}
						b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
						p, _, e = b.Finish()
					}
					if e != nil {
						t.Fatal(e)
					}
					wall := time.Since(at)
					info, es, e := verifyPackFile(p)
					if e != nil {
						t.Fatal(e)
					}
					var dictBytes, dup int64
					for _, r := range es {
						if isPackDict(r.codec) {
							cost := int64(r.stored) + packRecHdr(r.v2) + packIndexEntrySize
							dictBytes += cost
							seen := seenBase
							if shared {
								seen = seenForced
							}
							if seen[r.sha] {
								dup += cost
							} else {
								seen[r.sha] = true
							}
						}
					}
					info, e = s.publishPack(tierCold, p, es)
					if e != nil {
						t.Fatal(e)
					}
					for _, r := range x.batch {
						b, e := s.casRead(r.sum)
						if e != nil || !bytes.Equal(b, x.rows[r.sum]) {
							t.Fatal("actual native record verify", e)
						}
					}
					t.Logf("family=%s release=%d shared=%t actual_records=%d pack_bytes=%d dict_bytes=%d repeated_dict_bytes=%d wall=%s", f.name, i, shared, len(x.batch), info.size, dictBytes, dup, wall)
					if shared {
						forced += info.size
						forcedDup += dup
					} else {
						baseline += info.size
						baselineDup += dup
					}
					s.Close()
				}
			}
			t.Logf("family=%s baseline=%d baseline_pool_lower=%d forced=%d forced_pool_lower=%d prospective_repeated_context_saving=%d", f.name, baseline, baseline-baselineDup, forced, forced-forcedDup, forcedDup)
		})
	}
}
