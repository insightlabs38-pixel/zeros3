package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogRawNatural799(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_799_ROOT")
	paths := []struct{ name, path string }{
		{"go-source-other", filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"native-elf", filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")},
		{"sqlite-p4096", "/tmp/zs-sqlite445-corpus/p4096-3.sqlite"},
		{"sqlite-p16384", "/tmp/zs-sqlite445-corpus/p16384-2.sqlite"},
		{"compressed-ts", "/tmp/zs-ts528-corpus/4.0.8.tgz"},
		{"brotli-compressed", "/tmp/zs-sharedbr468-corpus/ordinary-far.br"},
	}
	families := []struct {
		name string
		data []byte
	}{}
	for _, x := range paths {
		b, e := os.ReadFile(x.path)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) < 512<<10 {
			t.Fatal("short corpus", x.path)
		}
		families = append(families, struct {
			name string
			data []byte
		}{x.name, b})
	}
	for _, f := range families {
		for _, variable := range []bool{false, true} {
			for _, window := range []int{0, 1, 2, 3, 4} {
				for _, dead := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/var-%t/window-%d/dead-%t", f.name, variable, window, dead), func(t *testing.T) {
						off := window * (len(f.data) - (512 << 10)) / 4
						raw := f.data[off : off+(512<<10)]
						var all, kept []rec782
						seen := map[[32]byte]bool{}
						for at, i := 0, 0; at < len(raw); i++ {
							w := 1024
							if variable {
								w = []int{512, 1024, 2048, 4096}[i%4]
							}
							if at+w > len(raw) {
								break
							}
							data := raw[at : at+w]
							at += w
							sum := sha256.Sum256(data)
							if seen[sum] {
								continue
							}
							seen[sum] = true
							r := rec782{sum, data}
							all = append(all, r)
							if !dead || i%9 != 0 {
								kept = append(kept, r)
							}
						}
						if len(kept) < 64 {
							t.Skipf("natural unique records below 64: %d", len(kept))
						}
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						live := &liveSet{chunks: newDigestTable(len(kept)), manifests: newDigestTable(0)}
						sink := s.newPackSink(32 << 20)
						for _, p := range all {
							if e = sink.putEncoded(p.sum, p.data, p.data, packCodecRaw); e != nil {
								t.Fatal(e)
							}
						}
						if e = sink.Flush(); e != nil {
							t.Fatal(e)
						}
						for _, r := range kept {
							live.chunks.put(r.sum, int64(len(r.data)))
						}
						us := s.packUsagesLive(live)
						var u packUsage
						count := 0
						for _, p := range us {
							if p.rawCandidate() {
								u = p
								count++
							}
						}
						if count != 1 {
							t.Fatal("expected raw native pack", count)
						}
						stock := newRawSampler(s.packSnap(), live, 0)
						now := time.Now()
						f1, e := stock.saving(u, rawSamplePackBytes)
						if e != nil {
							t.Fatal(e)
						}
						stockTime := time.Since(now)
						stockBytes := stock.read
						stock.close()
						ref := newRawSampler(s.packSnap(), live, 0)
						now = time.Now()
						f0, f2, spread, firstBytes, e := progressive793(ref, u, rawSamplePackBytes)
						refTime := time.Since(now)
						refBytes := ref.read
						ref.close()
						if e != nil || math.Float64bits(f0) != math.Float64bits(f1) || stockBytes != firstBytes || refBytes > rawSamplePackBytes {
							t.Fatal("progressive stock equality", e, f0, f1, firstBytes, stockBytes, refBytes)
						}
						var cands []compactCandidate
						by := map[[32]byte][]byte{}
						for _, r := range kept {
							cands = append(cands, compactCandidate{sum: r.sum, size: int64(len(r.data))})
							by[r.sum] = r.data
						}
						ctx := chooseSmallRecordContext(cands, func(id [32]byte) ([]byte, error) { return by[id], nil }, newPackCompressor())
						rawPack, _ := build782(t, s, all, nil, false)
						compressedPack, _ := build782(t, s, kept, ctx, true)
						exact := float64(rawPack-compressedPack) / float64(rawPack)
						p1 := float64(u.gainOf(f1)) / float64(u.Size)
						p2 := float64(u.gainOf(f2)) / float64(u.Size)
						chosen := p1
						one, two := p1, p1
						if abs787(p1-.25) <= .05 {
							chosen = p2
						}
						width := spread * float64(u.LiveLogicalBytes) / float64(u.Size)
						if abs787(p1-.25) <= width {
							one = p2
						}
						if abs787(p1-.25) <= 2*width {
							two = p2
						}
						t.Logf("rawnatural799 family=%s variable=%t window=%d dead=%t stock=%.6f refined=%.6f fixed=%.6f one=%.6f two=%.6f actual=%.6f spread=%.6f stock_bytes=%d refined_bytes=%d stock_time=%s refined_time=%s stock_pass=%t refined_pass=%t fixed_pass=%t one_pass=%t two_pass=%t actual_pass=%t", f.name, variable, window, dead, p1, p2, chosen, one, two, exact, width, stockBytes, refBytes, stockTime, refTime, p1 >= .25, p2 >= .25, chosen >= .25, one >= .25, two >= .25, exact >= .25)

					})
				}
			}
		}
	}
}
