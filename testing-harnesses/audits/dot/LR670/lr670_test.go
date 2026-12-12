package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type lr670Program struct {
	file            string
	lane, frame, id int
	start, end      int64
	data            []byte
	stored          int
}

func TestLR670GroupReadCostPareto(t *testing.T) {
	for _, family := range []string{"curl", "nginx", "zstd"} {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("official corpus required")
		}
		var rr [4]map[string][]byte
		for i, p := range paths {
			rr[i] = lr651Tar(t, p)
		}
		var names []string
		for name, newest := range rr[3] {
			if len(newest) < 16000 || len(newest) > 250000 {
				continue
			}
			valid := true
			for r := 1; r < 4; r++ {
				if len(rr[r-1][name]) < 4096 || len(rr[r][name]) < 4096 || bytes.Equal(rr[r-1][name], rr[r][name]) {
					valid = false
				}
			}
			if valid {
				names = append(names, name)
			}
		}
		if len(names) < 4 {
			t.Fatal("four continuously evolving members required", family, len(names))
		}
		sort.Slice(names, func(i, j int) bool {
			a, b := len(rr[3][names[i]]), len(rr[3][names[j]])
			if a != b {
				return a > b
			}
			return names[i] < names[j]
		})
		ordered := []string{names[0], names[1], names[len(names)/3], names[len(names)/2]}
		var programs []lr670Program
		for r := 1; r < 4; r++ {
			for _, name := range ordered {
				src, target := [][]byte{rr[r-1][name]}, rr[r][name]
				idx, e := dwDcoreBuildIndex(src, dwDcoreDefaultParams())
				if e != nil {
					t.Fatal(e)
				}
				o := xdEncOpts{span: 16 << 10, program: 12 << 10, coding: true, resid: true, demote: true}
				b, refs, e := xdEncodeOpsPol(df16Srcs(src), xdFromDw(idx.MatchLocal(target, 32)), target, sha256.Sum256(target), o)
				if e != nil {
					t.Fatal(e)
				}
				if len(refs) > 1 || len(refs) == 1 && refs[0].SHA != sha256.Sum256(src[0]) {
					t.Fatal("base order")
				}
				restored, e := df16EngineDecode(b, src[:len(refs)])
				if e != nil || !bytes.Equal(restored, target) {
					t.Fatal("native replay", e)
				}
				h, more, e := xdParseHeader(b)
				if e != nil || more || h.total != int64(len(b)) {
					t.Fatal("header", e)
				}
				for j, f := range h.frames {
					p := b[f.poff : f.poff+f.plen]
					stock := len(p)
					if f.mode&xdModeDeflate != 0 {
						p, e = xdInflateDict(p, nil, min(8*f.span+(64<<10), xdMaxProgram))
						if e != nil {
							t.Fatal(e)
						}
					}
					programs = append(programs, lr670Program{name, r, j, len(programs), f.tpos, f.tpos + f.span, p, stock})
				}
			}
		}

		var reqs []struct {
			file string
			lane int
			off  int64
		}
		for r := 1; r < 4; r++ {
			for _, name := range ordered {
				n := int64(len(rr[r][name]))
				for j := int64(0); j < 16; j++ {
					reqs = append(reqs, struct {
						file string
						lane int
						off  int64
					}{name, r, j * (n - 4096) / 15})
				}
			}
		}
		for _, near := range []bool{false, true} {
			seq := append([]lr670Program(nil), programs...)
			if near {
				sort.SliceStable(seq, func(i, j int) bool {
					if seq[i].file != seq[j].file {
						return seq[i].file < seq[j].file
					}
					if seq[i].frame != seq[j].frame {
						return seq[i].frame < seq[j].frame
					}
					return seq[i].lane < seq[j].lane
				})
			}
			type mask [3]uint64
			hit := make([]mask, len(seq))
			for i, p := range seq {
				for j, r := range reqs {
					if p.lane == r.lane && p.file == r.file && p.end > r.off && p.start < r.off+4096 {
						hit[i][j>>6] |= uint64(1) << (j & 63)
					}
				}
			}
			num := func(m mask) int { return bits.OnesCount64(m[0]) + bits.OnesCount64(m[1]) + bits.OnesCount64(m[2]) }
			type edge struct{ end, disk, read, survivor int }
			all := make([][]edge, len(seq))
			stockDisk, stockRead, stockSurvivor := 0, 0, 0
			for i, p := range seq {
				read := p.stored * num(hit[i])
				stockDisk += p.stored
				stockRead += read
				keep := 0
				if p.lane == 3 {
					keep = p.stored
					stockSurvivor += keep
				}
				all[i] = append(all[i], edge{i + 1, p.stored, read, keep})
				var raw []byte
				sum := 0
				var mask mask
				latest := false
				for j := i; j < min(len(seq), i+8); j++ {
					b := seq[j]
					if len(raw)+len(b.data) > 32<<10 {
						break
					}
					raw = append(raw, b.data...)
					sum += b.stored
					latest = latest || b.lane == 3
					for k := range mask {
						mask[k] |= hit[j][k]
					}
					if j == i {
						continue
					}
					packed := xdDeflate(raw, 6)
					disk := len(packed) + 8 + 12*(j-i+1)
					if disk >= sum {
						continue
					}
					restored, e := xdInflateDict(packed, nil, int64(len(raw))+1)
					if e != nil || !bytes.Equal(restored, raw) {
						t.Fatal("exact candidate group", e)
					}
					survivor := 0
					if latest {
						survivor = disk
					}
					all[i] = append(all[i], edge{j + 1, disk, len(packed) * num(mask), survivor})
				}
			}
			for _, w := range []float64{0, 0.002, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1} {
				type point struct {
					score                   float64
					disk, read, n, survivor int
				}
				d := make([]point, len(seq)+1)
				for i := 1; i < len(d); i++ {
					d[i].score = math.Inf(1)
				}
				for i, r := range all {
					for _, e := range r {
						disk, read := d[i].disk+e.disk, d[i].read+e.read
						score := float64(disk) + w*float64(read)
						if score < d[e.end].score || score == d[e.end].score && read < d[e.end].read {
							k := d[i].n
							if e.end > i+1 {
								k++
							}
							d[e.end] = point{score, disk, read, k, d[i].survivor + e.survivor}
						}
					}
				}
				last := d[len(seq)]
				t.Logf("LR670 row family=%s near=%t weight=%.3f frames=%d groups=%d stock_disk=%d group_disk=%d stock_range=%d group_range=%d stock_latest=%d group_latest_no_rewrite=%d", family, near, w, len(seq), last.n, stockDisk, last.disk, stockRead, last.read, stockSurvivor, last.survivor)
			}
		}
	}
}
