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

type lr504Spot struct {
	file                int
	off, stored, header int64
	codec               byte
}

func TestLR504PresetWarmAxes(t *testing.T) {
	for _, name := range []string{"libpng", "pingora"} {
		data := lr504Load(t, name)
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
			var training [][]byte
			var trainingManifests []manifestV1
			for _, h := range roots[:48] {
				training = append(training, rows[h])
				trainingManifests = append(trainingManifests, objects[h])
			}
			roots = roots[48:]
			testingRows := map[[32]byte]bool{}
			for _, h := range roots {
				testingRows[h] = true
				for _, x := range objects[h].Chunks {
					k, e := decodeHexSHA256(x.SHA256)
					mustOK(t, e)
					testingRows[k] = true
				}
			}
			hold := make([]compactCandidate, 0, len(testingRows))
			for _, x := range all {
				if testingRows[x.sum] {
					hold = append(hold, x)
				}
			}
			if len(hold) != len(testingRows) {
				t.Fatal("missing held-out records")
			}
			var tiny []byte
			for _, k := range lr501Table(trainingManifests) {
				if len(tiny)+len(k) <= 512 {
					tiny = append(bytes.Clone(k), tiny...)
				}
			}
			var nativeSuffix []byte
			if d := chooseSmallRecordContext(hold, read, newPackCompressor()); d != nil {
				nativeSuffix = d.data[len(d.data)-min(4096, len(d.data)):]
			}
			caps := [][]byte{nil, coverPackDict(training, 4096), tiny, nativeSuffix}
			for a, offered := range caps {
				groups := [][]compactCandidate{hold}
				spots := map[[32]byte]lr504Spot{}
				primaryDict := map[int]lr504Spot{}
				var fileBytes, allocated, ns int64
				for i, group := range groups {
					c := newBlockCompressor(true, 0)
					c.prefix = offered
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
								primaryDict[i] = lr504Spot{i, int64(r.off), int64(r.stored), r.recHdr(), r.codec}
							}
							continue
						}
						if b, ok := rows[r.sha]; !ok || len(b) != int(r.logical) {
							t.Fatal("unknown or wrong verified payload")
						}
						spots[r.sha] = lr504Spot{i, int64(r.off), int64(r.stored), r.recHdr(), r.codec}
					}
					mustOK(t, os.Remove(p))
				}
				if len(spots) != len(hold) {
					t.Fatal("missing staged original records")
				}
				traceDir := os.Getenv("LR504_RAW")
				if traceDir == "" && os.Getenv("LR504_WORKSPACE") != "" {
					traceDir = filepath.Join(os.Getenv("LR504_WORKSPACE"), "lr504", "raw")
				}
				if traceDir != "" {
					var out bytes.Buffer
					ord := map[[32]byte]int{}
					for i, x := range hold {
						ord[x.sum] = i
						q := spots[x.sum]
						fmt.Fprintf(&out, "R %d %d %d %d %d %d\n", i, q.file, q.off, q.stored, q.header, q.codec)
					}
					for i := range groups {
						if q, ok := primaryDict[i]; ok {
							fmt.Fprintf(&out, "D %d %d %d %d %d\n", i, q.off, q.stored, q.header, q.codec)
						}
					}
					for _, h := range roots {
						fmt.Fprintf(&out, "Q %d", ord[h])
						for _, x := range objects[h].Chunks {
							k, e := decodeHexSHA256(x.SHA256)
							mustOK(t, e)
							fmt.Fprintf(&out, " %d:%d", ord[k], x.Length)
						}
						fmt.Fprintln(&out)
					}
					mustOK(t, os.WriteFile(filepath.Join(traceDir, fmt.Sprintf("layout-%s-%t-%d.tsv", name, metadata, a)), out.Bytes(), 0600))
				}

				for _, window := range []int64{4 << 10, 16 << 10, 64 << 10} {
					var counts [8]int
					var samples [8][]int
					var touchedFiles [8]int
					var demand [8]int64
					for _, h := range roots {
						m := objects[h]
						for mode := range counts {
							seen := map[[2]int64]bool{}
							filesTouched := map[int]bool{}
							dictSeen := map[int]bool{}
							addInterval := func(v lr504Spot) {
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
								if mode&2 == 0 && v.codec == packCodecPreset && !dictSeen[v.file] {
									d, ok := primaryDict[v.file]
									if !ok {
										t.Fatal("preset record lacked its native dictionary")
									}
									addInterval(d)
									dictSeen[v.file] = true
								}
								addInterval(v)
							}
							if mode&1 == 0 {
								add(h)
							}
							var length int64
							limit := m.TotalLength
							if mode&4 == 0 {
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
					var p95 [8]int
					for mode := range p95 {
						sort.Ints(samples[mode])
						p95[mode] = samples[mode][(len(samples[mode])-1)*95/100]
					}
					t.Logf("LR504 layout family=%s metadata=%t arm=%d window=%d files=%d offered=%d filebytes=%d blocks=%d count=%v p95=%v touched_files=%v recordwire=%v ns=%d",
						name, metadata, a, window, len(groups), len(offered), fileBytes, allocated, counts, p95, touchedFiles, demand, ns)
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
