package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type multi161Vector [18]float64

func multi161Features(b []byte) (v multi161Vector) {
	for _, x := range b {
		v[x>>4]++
		if x == 0 {
			v[16]++
		}
		if x >= 32 && x < 127 {
			v[17]++
		}
	}
	for i := range v {
		v[i] /= float64(len(b))
	}
	return
}
func multi161Dist(a, b multi161Vector) (r float64) {
	for i := range a {
		z := a[i] - b[i]
		r += z * z
	}
	return
}
func multi161Cluster(rows [][]byte, k int) [][]int {
	f := make([]multi161Vector, len(rows))
	for i, b := range rows {
		f[i] = multi161Features(b)
	}
	centers := []multi161Vector{f[0]}
	for len(centers) < k {
		best, idx := -1.0, 0
		for i, v := range f {
			d := math.MaxFloat64
			for _, c := range centers {
				d = min(d, multi161Dist(v, c))
			}
			if d > best {
				best, idx = d, i
			}
		}
		centers = append(centers, f[idx])
	}
	var groups [][]int
	for range 6 {
		groups = make([][]int, k)
		for i, v := range f {
			best, which := math.MaxFloat64, 0
			for j, c := range centers {
				if d := multi161Dist(v, c); d < best {
					best, which = d, j
				}
			}
			groups[which] = append(groups[which], i)
		}
		for j, g := range groups {
			if len(g) == 0 {
				continue
			}
			var c multi161Vector
			for _, i := range g {
				for q, v := range f[i] {
					c[q] += v
				}
			}
			for q := range c {
				c[q] /= float64(len(g))
			}
			centers[j] = c
		}
	}
	return groups
}

type multi161Cost struct {
	b     []byte
	codec byte
}

func multi161Size(d *packDict) int64 {
	if d == nil {
		return 0
	}
	return int64(2*len(d.stream) + len(nativeDictCopyMagic) + 2*packRecordBytes)
}
func multi161Pick(cost [][]multi161Cost, dicts []*packDict, rows []int, scale int) (int, int64) {
	best, bmask := int64(math.MaxInt64), 1
	for mask := 1; mask < 1<<len(dicts); mask += 2 { // no-dictionary candidate always available
		var n int64
		for i, d := range dicts {
			if mask&(1<<i) != 0 {
				n += multi161Size(d)
			}
		}
		for _, r := range rows {
			v := math.MaxInt
			for j, c := range cost[r] {
				if mask&(1<<j) != 0 {
					v = min(v, len(c.b))
				}
			}
			n += int64(v * scale)
		}
		if n < best {
			best, bmask = n, mask
		}
	}
	return bmask, best
}
func multi161Winner(cs []multi161Cost, mask int) int {
	best, which := math.MaxInt, 0
	for j, c := range cs {
		if mask&(1<<j) != 0 && len(c.b) < best {
			best, which = len(c.b), j
		}
	}
	return which
}

func TestBacklogMulti161(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, panel := range []struct {
		name     string
		src, elf string
		jsonOff  int
	}{
		{"dev", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 0},
		{"holdout", "base139/zeros3.go", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3", 4 << 20},
	} {
		t.Run(panel.name, func(t *testing.T) {
			var rows [][]byte
			all := map[[32]byte][]byte{}
			var batch []compactCandidate
			for f, p := range []string{panel.src, "ingest84/corpus/real-cldr-crd-concat", panel.elf} {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				off := 0
				if f == 1 {
					off = panel.jsonOff
				}
				count := 0
				for ; off+64<<10 <= len(b) && count < 32; off += 64 << 10 {
					v := b[off : off+64<<10]
					h := sha256.Sum256(v)
					if all[h] == nil {
						all[h] = v
						rows = append(rows, v)
						batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
						count++
					}
				}
				if count < 32 {
					t.Fatal("actual record count")
				}
			}
			start, cpu := time.Now(), heat93CPU()
			current := selectNativeDict(batch, func(h [32]byte) ([]byte, error) { return all[h], nil }, nativeDictMaxBytes)
			t.Logf("native_single_select wall=%s CPU=%s", time.Since(start), heat93CPU()-cpu)
			dicts := []*packDict{nil}
			baseline := 1
			if current != nil {
				dicts = append(dicts, current)
				baseline = 2
			}
			start, cpu = time.Now(), heat93CPU()
			groups := multi161Cluster(rows, 4)
			for _, g := range groups {
				if len(g) < 4 {
					continue
				}
				recs := make([][]byte, 0, len(g))
				for _, i := range g {
					recs = append(recs, rows[i])
				}
				d := newNativeDict(coverPackDict(recs, packDictMaxBytes), batch)
				if d == nil {
					continue
				}
				unique := true
				for _, x := range dicts {
					if x != nil && (x.sha == d.sha || x.copySHA == d.copySHA || x.sha == d.copySHA || x.copySHA == d.sha) {
						unique = false
					}
				}
				if unique {
					dicts = append(dicts, d)
				}
			}
			t.Logf("histogram training=%s CPU=%s group_lengths=%v contexts=%d", time.Since(start), heat93CPU()-cpu, []int{len(groups[0]), len(groups[1]), len(groups[2]), len(groups[3])}, len(dicts)-1)
			if len(dicts) < 3 {
				t.Fatal("insufficient real candidate diversity")
			}
			var full, probe = make([][]multi161Cost, len(rows)), make([][]multi161Cost, len(rows))
			for i := range rows {
				full[i] = make([]multi161Cost, len(dicts))
				probe[i] = make([]multi161Cost, len(dicts))
			}
			for _, which := range []string{"full", "probe"} {
				at, c := time.Now(), heat93CPU()
				for j, d := range dicts {
					comp := newPackCompressor()
					comp.native = true
					comp.blockLog = nativeBlockLog
					comp.num = packNumeric
					comp.blk = d
					for i, b := range rows {
						if which == "probe" {
							b = b[:16<<10]
						}
						z, codec := comp.encode(b)
						r := multi161Cost{bytes.Clone(z), codec}
						if which == "full" {
							full[i][j] = r
						} else {
							probe[i][j] = r
						}
					}
				}
				t.Logf("matrix=%s wall=%s CPU=%s encodes=%d", which, time.Since(at), heat93CPU()-c, len(rows)*len(dicts))
			}
			allRows := make([]int, len(rows))
			var sample []int
			for i := range rows {
				allRows[i] = i
				if i%8 == 3 {
					sample = append(sample, i)
				}
			}
			oracle, _ := multi161Pick(full, dicts, allRows, 1)
			sampleOpen, _ := multi161Pick(full, dicts, sample, 8)
			probeOpen, _ := multi161Pick(probe, dicts, sample, 32)
			for _, arm := range []struct {
				name  string
				mask  int
				probe bool
			}{{"native-single", baseline, false}, {"reset", 1, false}, {"oracle-open-full", oracle, false}, {"sample-open-full", sampleOpen, false}, {"sample-probe-open-full", probeOpen, false}, {"sample-probe-open-probe", probeOpen, true}} {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				p, e := s.newPackBuilder(tierCold, nil, len(rows)+2*len(dicts))
				if e != nil {
					t.Fatal(e)
				}
				var used = make([]int, len(dicts))
				chosen := make([]int, len(rows))
				matches := 0
				for i := range rows {
					win := multi161Winner(full[i], arm.mask)
					which := win
					if arm.probe {
						which = multi161Winner(probe[i], arm.mask)
					}
					if win == which {
						matches++
					}
					chosen[i] = which
					// Actual codec-native dependency exists only for a record using the selected LZRC dictionary.
					if full[i][which].codec == packCodecNative {
						used[which]++
					}
				}
				for j, d := range dicts {
					if j > 0 && used[j] > 0 {
						p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
					}
				}
				for i, which := range chosen {
					z := full[i][which]
					p.addEncoded(batch[i].sum, len(rows[i]), z.b, z.codec)
				}
				for j, d := range dicts {
					if j > 0 && used[j] > 0 {
						p.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
					}
				}
				path, _, e := p.Finish()
				if e != nil {
					t.Fatal(e)
				}
				info, entries, e := verifyPackFile(path)
				if e != nil {
					t.Fatal(e)
				}
				n := 0
				for _, r := range entries {
					if isPackDict(r.codec) {
						continue
					}
					if b := all[r.sha]; b == nil || len(b) != int(r.logical) {
						t.Fatal("pack row identity")
					}
					n++
				}
				if n != len(rows) {
					t.Fatal("missing rows")
				}
				t.Logf("mode=%s mask=%b pack=%d native_dictionary_uses=%v assignment_agreement=%d/%d", arm.name, arm.mask, info.size, used, matches, len(rows))
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
