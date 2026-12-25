package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func repmax1127Map(body []byte, ch []repmax1123Chunk) map[[32]byte][]byte {
	out := map[[32]byte][]byte{}
	at := 0
	for _, p := range ch {
		out[p.sum] = body[at : at+p.n]
		at += p.n
	}
	return out
}
func repmax1127Pack(t *testing.T, s *Store, all map[[32]byte][]byte) (map[[32]byte][]byte, int64, time.Duration, time.Duration) {
	t.Helper()
	re := map[[32]byte][]byte{}
	if len(all) == 0 {
		return re, 0, 0, 0
	}
	comp := newPackCompressor()
	comp.static = true
	comp.num = true
	comp.tab = true
	b, e := s.newPackBuilder(tierHot, comp, len(all))
	if e != nil {
		t.Fatal(e)
	}
	at := time.Now()
	for _, id := range sortedSHAKeys(all) {
		b.Add(id, all[id])
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	enc := time.Since(at)
	at = time.Now()
	info, entries, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	st := &packState{packs: []packInfo{info}}
	var h packHandles
	defer h.close()
	for _, p := range entries {
		got, e := st.readPackedH(p.sha, packLoc{pack: 0, tier: tierHot, codec: p.codec, logical: p.logical, stored: p.stored, off: p.off}, &h)
		if e != nil || !bytes.Equal(got, all[p.sha]) {
			t.Fatal("native full record", e)
		}
		re[p.sha] = bytes.Clone(got)
	}
	if len(re) != len(all) {
		t.Fatal("native count")
	}
	return re, info.size, enc, time.Since(at)
}
func repmax1127Dir(ch []repmax1123Chunk, sum [32]byte) []byte {
	out := append([]byte("R1127"), sum[:]...)
	out = binary.AppendUvarint(out, uint64(len(ch)))
	for _, p := range ch {
		out = append(out, p.sum[:]...)
		out = binary.AppendUvarint(out, uint64(p.n))
	}
	return out
}
func TestBacklogRepMaxPrice1127(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1123_ROOT")
	p := func(n string) string { return filepath.Join(root, n) }
	cases := []struct {
		name, a, b, member, as, bs string
		gzip                       bool
	}{
		{"Go", p("wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"), p("wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"), "", "ac075a856bbfe0e90761579a3a24b75cf796012e32b411b8603e64f869d4a741", "fbbb96f71046b11e01d81134257bb0abead33dd1b59a99dd5d1a737e61d2316c", false},
		{"ELF", p("elf116-corpus/rg-14.1.1.elf"), p("elf116-corpus/rg-15.0.0.elf"), "", "f401154e2393f9002ac77e419f9ee5521c18f4f8cd3e32293972f493ba06fce7", "0ba0eb29936b942e281d2745cd0cfff2c7e1eca84c165f01ee2666f238e56399", false},
		{"DEX", p("dex111-corpus/loop-20300.dex"), p("dex111-corpus/loop-20301.dex"), "", "c8117f99012494ffab8151df3ef866e86e9fd14c774cb87d41c82968125e9e6e", "122a304a0d40380729c621b8093d5f1e49826f6a3ad865420efce3338f11373b", false},
		{"zstd-tar", p("elf116-corpus/zstd-1.5.5.tar.gz"), p("elf116-corpus/zstd-1.5.6.tar.gz"), "", "c0ebb9f43b745c2e004178e301498e41ca9f3bf6391ff7677cb2c82b9b8c1820", "89f406d3b7a499e935882397536642d394f52b085281072e44aaada0550c19c2", true},
		{"TS-tsc", "/tmp/zs-ts528-corpus/2.0.9.tgz", "/tmp/zs-ts528-corpus/2.0.10.tgz", "package/lib/tsc.js", "7b8354f3c2c4ca99ff2adeef326b9b4c6efc628fc327eca9d233e2b9b23b386a", "21dd1cb1b3df8ee04de7ce01690790a792d26a593766249bb0688d6158f268d7", true},
	}
	ownerGear := &GearTable{values: gearTable}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			read := func(path string) []byte {
				if c.gzip {
					return seg541Gzip(t, path, c.member)
				}
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			a, b := read(c.a), read(c.b)
			sa, sb := sha256.Sum256(a), sha256.Sum256(b)
			if fmt.Sprintf("%x", sa) != c.as || fmt.Sprintf("%x", sb) != c.bs {
				t.Fatal("corpus pin")
			}
			stockBase, e := repmax1123Cut(a, nil)
			if e != nil {
				t.Fatal(e)
			}
			// Preselect geometry only from previous body stock mean, before any target
			// measurement. Round to nearest KiB. Fixed 48 KiB arm kept as discovery policy.
			avg := len(a) / len(stockBase)
			m := max(64, int((float64(avg)*.7475979203+512)/1024)*1024)
			if 2*m > cdcMaxChunkSize {
				m = cdcMaxChunkSize / 2
			}
			arms := []struct {
				name string
				c    ContentDefinedChunker
				min  int
			}{{"stock", nil, 0}, {"samegear-matched", NewRepMaxContentDefinedChunker(ownerGear, m, 8*m), m}, {"official-matched", NewRepMaxContentDefinedChunker(&FastContentDefinedChunkerGearTable, m, 8*m), m}, {"official-48k", NewRepMaxContentDefinedChunker(&FastContentDefinedChunkerGearTable, 48<<10, 8*48<<10), 48 << 10}}
			for trial := 0; trial < 2; trial++ {
				for j := range arms {
					x := arms[(j+trial)%len(arms)]
					at := time.Now()
					bc, e := repmax1123Cut(a, x.c)
					if e != nil {
						t.Fatal(e)
					}
					tc, e := repmax1123Cut(b, x.c)
					if e != nil {
						t.Fatal(e)
					}
					cut := time.Since(at)
					base, target := repmax1127Map(a, bc), repmax1127Map(b, tc)
					missing := map[[32]byte][]byte{}
					missBytes := 0
					for id, v := range target {
						if _, ok := base[id]; !ok {
							missing[id] = v
							missBytes += len(v)
						}
					}
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					br, basePack, be, bd := repmax1127Pack(t, s, base)
					mr, missingPack, me, md := repmax1127Pack(t, s, missing)
					for id, v := range mr {
						br[id] = v
					}
					var replay bytes.Buffer
					for _, ch := range tc {
						v, ok := br[ch.sum]
						if !ok || len(v) != ch.n || sha256.Sum256(v) != ch.sum {
							t.Fatal("whole identity chunk")
						}
						replay.Write(v)
					}
					if !bytes.Equal(replay.Bytes(), b) || sha256.Sum256(replay.Bytes()) != sb {
						t.Fatal("target exact")
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					dir1, dir2 := len(repmax1127Dir(bc, sa)), len(repmax1127Dir(tc, sb))
					width := min(4096, len(b))
					positions := len(b) - width + 1
					var touch int64
					off := 0
					for _, z := range tc {
						starts := max(0, min(off+z.n-1, positions-1)-max(0, off-width+1)+1)
						touch += int64(starts) * int64(z.n)
						off += z.n
					}
					t.Logf("repmaxprice1127 family=%s arm=%s trial=%d min=%d stock_base_mean=%d base_n=%d target_n=%d base_mean=%d target_mean=%d base_pack=%d missing_pack=%d missing_logical=%d base_dir=%d target_dir=%d all_bytes=%d incremental_bytes=%d cut_proof_ns=%d encode_ns=%d verify_read_ns=%d uniform4k_touch=%.3f", c.name, x.name, trial, x.min, avg, len(bc), len(tc), len(a)/len(bc), len(b)/len(tc), basePack, missingPack, missBytes, dir1, dir2, basePack+missingPack+int64(dir1+dir2), missingPack+int64(dir2), cut.Nanoseconds(), (be + me).Nanoseconds(), (bd + md).Nanoseconds(), float64(touch)/float64(positions))
				}
			}
		})
	}
}
