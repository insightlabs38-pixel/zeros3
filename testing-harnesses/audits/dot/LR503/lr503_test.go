package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
	"time"
)

type lr503Spot struct {
	file                int
	off, stored, header int64
	codec               byte
}

func TestLR503PackMetadataSeparation(t *testing.T) {
	for _, name := range []string{"libpng", "pingora"} {
		data := lr503Load(t, name)
		for _, metadata := range []bool{false, true} {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("heldout"))
			const n = 192
			objects := make(map[[32]byte]manifestV1, n)
			var roots [][32]byte
			for i := 0; i < n; i++ {
				obj := data[i*len(data)/n]
				k := fmt.Sprintf("archive-%03d", i)
				var meta map[string]string
				if metadata {
					meta = map[string]string{"source-family": name, "source-kind": "release", "path-extension": filepath.Ext(obj.path), "path-parent": filepath.Dir(obj.path)}
				}
				_, e = s.PutObject("heldout", k, obj.b, "application/octet-stream", meta)
				mustOK(t, e)
				b := df71ManifestBytes(t, s, "heldout", k)
				m, e := decodeBinaryManifest(b)
				mustOK(t, e)
				h := sha256.Sum256(b)
				roots = append(roots, h)
				objects[h] = m
			}
			s.sealSegments()
			st := s.packSnap()
			rows := map[[32]byte][]byte{}
			var all, ms, body []compactCandidate
			for pi, p := range st.packs {
				if !isPackFileName(filepath.Base(p.path)) {
					continue
				}
				_, es, e := loadPackFile(p.path)
				mustOK(t, e)
				var handles packHandles
				for _, x := range es {
					if isPackDict(x.codec) {
						continue
					}
					if _, ok := rows[x.sha]; ok {
						continue
					}
					loc := packLoc{pack: int32(pi), tier: p.tier, codec: x.codec, logical: x.logical, stored: x.stored, off: x.off}
					b, e := st.readPackedH(x.sha, loc, &handles)
					mustOK(t, e)
					rows[x.sha] = b
					c := compactCandidate{sum: x.sha, size: int64(len(b))}
					all = append(all, c)
					if _, ok := objects[x.sha]; ok {
						ms = append(ms, c)
					} else {
						body = append(body, c)
					}
				}
				handles.close()
			}
			if len(ms) != n || len(body) == 0 || len(all) != len(ms)+len(body) {
				t.Fatal("incomplete captured native rows", len(ms), len(body))
			}
			read := func(k [32]byte) ([]byte, error) {
				v := rows[k]
				if v == nil {
					return nil, errors.New("unknown native capture")
				}
				return v, nil
			}
			prefix := append(append([]compactCandidate{}, ms...), body...)
			paired := make([]compactCandidate, 0, len(all))
			placed := map[[32]byte]bool{}
			appendOne := func(h [32]byte) {
				if placed[h] {
					return
				}
				x, ok := rows[h]
				if !ok {
					t.Fatal("object pairing lacked a verified payload")
				}
				paired = append(paired, compactCandidate{sum: h, size: int64(len(x))})
				placed[h] = true
			}
			for _, h := range roots {
				appendOne(h)
				for _, r := range objects[h].Chunks {
					k, e := decodeHexSHA256(r.SHA256)
					mustOK(t, e)
					appendOne(k)
				}
			}
			for _, c := range all {
				appendOne(c.sum)
			}
			for a, groups := range [][][]compactCandidate{{all}, {ms, body}, {prefix}, {paired}} {
				spots := map[[32]byte]lr503Spot{}
				primaryDict := map[int]lr503Spot{}
				var fileBytes, allocated, ns int64
				for i, group := range groups {
					c := newBlockCompressor(true, 0)
					start := time.Now()
					p, es, e := s.stagePack(tierHot, group, read, func(_ compactCandidate, e error) error { return e }, c)
					ns += time.Since(start).Nanoseconds()
					mustOK(t, e)
					v, ve, e := verifyPackFile(p)
					mustOK(t, e)
					if len(ve) != len(es) {
						t.Fatal("incomplete output proof")
					}
					fi, e := os.Stat(p)
					mustOK(t, e)
					fs, ok := fi.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("could not measure file blocks")
					}
					if fi.Size() != v.size {
						t.Fatal("pack size mismatch")
					}
					fileBytes += v.size
					allocated += fs.Blocks * 512
					for _, r := range ve {
						if isPackDict(r.codec) {
							if _, ok := primaryDict[i]; r.codec == packCodecPresetDict && !ok {
								primaryDict[i] = lr503Spot{i, int64(r.off), int64(r.stored), r.recHdr(), r.codec}
							}
							continue
						}
						if b, ok := rows[r.sha]; !ok || len(b) != int(r.logical) {
							t.Fatal("unknown or wrong verified payload")
						}
						spots[r.sha] = lr503Spot{i, int64(r.off), int64(r.stored), r.recHdr(), r.codec}
					}
					mustOK(t, os.Remove(p))
				}
				if len(spots) != len(rows) {
					t.Fatal("missing staged original records")
				}
				for _, window := range []int64{4 << 10, 16 << 10, 64 << 10} {
					var counts [4]int
					var samples [4][]int
					var touchedFiles [4]int
					var demand [4]int64
					for _, h := range roots {
						m := objects[h]
						for mode := range counts {
							seen := map[[2]int64]bool{}
							filesTouched := map[int]bool{}
							dictSeen := map[int]bool{}
							addInterval := func(v lr503Spot) {
								demand[mode] += v.stored + v.header
								filesTouched[v.file] = true
								for r := (v.off - v.header) / window; r <= (v.off+v.stored-1)/window; r++ {
									seen[[2]int64{int64(v.file), r}] = true
								}
							}
							add := func(k [32]byte) {
								v, ok := spots[k]
								if !ok {
									t.Fatalf("no physical location for %x", k)
								}
								if mode%2 == 0 && v.codec == packCodecPreset && !dictSeen[v.file] {
									d, ok := primaryDict[v.file]
									if !ok {
										t.Fatal("preset record lacked its native dictionary")
									}
									addInterval(d)
									dictSeen[v.file] = true
								}
								addInterval(v)
							}
							if mode%2 == 0 {
								add(h)
							}
							var length int64
							limit := m.TotalLength
							if mode < 2 {
								limit = min(4096, limit)
							}
							for _, x := range m.Chunks {
								if length >= limit {
									break
								}
								k, e := decodeHexSHA256(x.SHA256)
								mustOK(t, e)
								add(k)
								length += x.Length
							}
							counts[mode] += len(seen)
							samples[mode] = append(samples[mode], len(seen))
							touchedFiles[mode] += len(filesTouched)
						}
					}
					var p95 [4]int
					for mode := range p95 {
						sort.Ints(samples[mode])
						p95[mode] = samples[mode][(len(samples[mode])-1)*95/100]
					}
					t.Logf("LR503 layout family=%s metadata=%t arm=%d window=%d files=%d filebytes=%d blocks=%d count=%v p95=%v touched_files=%v recordwire=%v ns=%d",
						name, metadata, a, window, len(groups), fileBytes, allocated, counts, p95, touchedFiles, demand, ns)
				}
			}
			for _, i := range []int{0, n / 2, n - 1} {
				_, body, e := s.GetObject("heldout", fmt.Sprintf("archive-%03d", i))
				mustOK(t, e)
				if !bytes.Equal(body, data[i*len(data)/n].b) {
					t.Fatal("stock native object changes")
				}
			}
			mustOK(t, s.Close())
		}
	}
}
