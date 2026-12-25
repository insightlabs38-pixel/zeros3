package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func js787(t *testing.T, path string) []byte {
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
	r := tar.NewReader(g)
	for {
		h, e := r.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == "package/lib/tsc.js" {
			b, e := io.ReadAll(io.LimitReader(r, 512<<10))
			if e != nil {
				t.Fatal(e)
			}
			return b
		}
	}
}
func refined787(r *rawSampler, u packUsage, limit int64) (float64, bool, error) {
	// Reference on exact native pack index. Small, raw, verified records only.
	_, entries, e := loadPackFile(r.st.packs[u.idx].path)
	if e != nil {
		return 0, false, e
	}
	var groups [2][]packEntry
	var sizes [2]int64
	var largest [2]int64
	for _, ent := range entries {
		if isPackDict(ent.codec) || !r.live.has(ent.sha) {
			continue
		}
		if ent.codec != packCodecRaw || ent.logical == 0 || ent.logical > 4096 {
			return 0, false, nil
		}
		g := int(ent.sha[31] & 1)
		groups[g] = append(groups[g], ent)
		sizes[g] += int64(ent.logical)
		largest[g] = max(largest[g], int64(ent.logical))
	}
	if len(groups[0])+len(groups[1]) < 64 {
		return 0, false, nil
	}
	if limit < rawSamplePackBytes {
		return 0, false, nil
	}
	var weighted float64
	var total int64
	for g, rows := range groups {
		if len(rows) == 0 {
			continue
		}
		n := min(len(rows), int(rawSamplePackBytes/2/largest[g]))
		if n < 4 {
			return 0, false, nil
		}
		var read, saved int64
		for j := 0; j < n; j++ {
			p := rows[j*len(rows)/n]
			loc := packLoc{pack: u.idx, tier: u.tier, codec: p.codec, logical: p.logical, stored: p.stored, off: p.off}
			b, e := r.st.readPackedH(p.sha, loc, &r.handles)
			if e != nil {
				return 0, false, e
			}
			if int64(len(b)) != int64(p.logical) || sha256.Sum256(b) != p.sha {
				return 0, false, fmt.Errorf("native piece identity")
			}
			read += int64(len(b))
			out, codec := r.comp.encode(b)
			if codec != packCodecRaw {
				saved += int64(len(b) - len(out))
			}
		}
		r.read += read
		weighted += float64(saved) / float64(read) * float64(sizes[g])
		total += sizes[g]
	}
	if total == 0 {
		return 0, false, nil
	}
	return weighted / float64(total), true, nil
}
func TestBacklogRawRefine787(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_787_ROOT")
	goSrc, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	ts := js787(t, "/tmp/zs-ts528-corpus/2.0.10.tgz")
	compressed, e := os.ReadFile("/tmp/zs-ts528-corpus/3.9.10.tgz")
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range []struct {
		name string
		data []byte
	}{{"real-go", goSrc}, {"real-cldr", other}, {"real-ts", ts}} {
		for _, variable := range []bool{false, true} {
			for _, mix := range []int{55, 65, 75, 85, 95} {
				for _, dead := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/var-%t/mix-%d/dead-%t", f.name, variable, mix, dead), func(t *testing.T) {
						raw := f.data[:min(len(f.data), 512<<10)]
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
							if (i*37)%100 < mix {
								off := (i*131071 + 177) % (len(compressed) - w)
								data = compressed[off : off+w]
							}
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
							t.Fatal("insufficient fixture", len(kept))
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
						f2, ok, e := refined787(ref, u, rawSamplePackBytes)
						refTime := time.Since(now)
						refBytes := ref.read
						ref.close()
						if e != nil || !ok || refBytes > rawSamplePackBytes {
							t.Fatal("refine", ok, e, refBytes)
						}
						cut := newRawSampler(s.packSnap(), live, 0)
						if _, ok, e = refined787(cut, u, rawSamplePackBytes-1); ok || e != nil || cut.read != 0 {
							t.Fatal("budget fallback", ok, e, cut.read)
						}
						cut.close()
						var cands []compactCandidate
						by := map[[32]byte][]byte{}
						for _, r := range kept {
							cands = append(cands, compactCandidate{sum: r.sum, size: int64(len(r.data))})
							by[r.sum] = r.data
						}
						ctx := chooseSmallRecordContext(cands, func(id [32]byte) ([]byte, error) { return by[id], nil }, newPackCompressor())
						rawPack, _ := build782(t, s, all, nil, false)
						compressedPack, used := build782(t, s, kept, ctx, true)
						exact := float64(rawPack-compressedPack) / float64(rawPack)
						p1 := float64(u.gainOf(f1)) / float64(u.Size)
						p2 := float64(u.gainOf(f2)) / float64(u.Size)
						chosen := p1
						if abs787(p1-.25) <= .05 {
							chosen = p2
						}
						t.Logf("rawrefine787 family=%s variable=%t mix=%d dead=%t all=%d live=%d raw=%d native_size=%d ctx_rows=%d stock=%.6f refined=%.6f chosen=%.6f actual=%.6f stock_bytes=%d refined_bytes=%d stock_time=%s refined_time=%s stock_pass=%t refined_pass=%t chosen_pass=%t actual_pass=%t", f.name, variable, mix, dead, len(all), len(kept), rawPack, u.Size, used, p1, p2, chosen, exact, stockBytes, refBytes, stockTime, refTime, p1 >= .25, p2 >= .25, chosen >= .25, exact >= .25)
					})
				}
			}
		}
	}
}
func abs787(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
