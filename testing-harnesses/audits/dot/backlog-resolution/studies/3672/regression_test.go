package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Construct the same existing ZVN2 relative node grammar using one data
// chunk and repeated full subtrees, memoized by level and coverage.
func stageRepeatDAG3649(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
	geo := w.view.geo
	blocks := geo.blocks(w.size)
	st := VolumeCommitStats{}
	k := w.s.newVolSink(64<<10, &st)
	defer k.abort()
	chunkBytes := max(int64(64<<10), geo.block())
	data := make([]byte, int(chunkBytes))
	for i := range data {
		data[i] = pattern[i%len(pattern)]
	}
	sum := sha256.Sum256(data)
	if e := k.put(sum, data, false); e != nil {
		return st, 0, e
	}
	per := uint64(chunkBytes / geo.block())
	type key struct {
		level  int
		blocks uint64
	}
	memo := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, n uint64) (volChild, error) {
		if n == 0 || n > geo.span(level) {
			return volChild{}, fmt.Errorf("repeat coverage")
		}
		m := key{level, n}
		if x, ok := memo[m]; ok {
			return x, nil
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		if level == 0 {
			for at := uint64(0); at < n; {
				c := min(n-at, per)
				node.rows = append(node.rows, volRow{start: at, n: c, sum: sum, clen: uint32(chunkBytes), kind: volData, log: geo.blockLog})
				at += c
			}
		} else {
			span := geo.span(level - 1)
			for at := uint64(0); at < n; {
				c := min(span, n-at)
				child, e := build(level-1, c)
				if e != nil {
					return volChild{}, e
				}
				node.kids = append(node.kids, volKid{slot: int(at / span), volChild: child})
				at += c
			}
		}
		body := node.encode()
		id := sha256.Sum256(body)
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(id, body, true); e != nil {
			return volChild{}, e
		}
		x := volChild{ref: volRef{sum: id, n: uint32(len(body)), level: uint8(level)}, data: n}
		memo[m] = x
		return x, nil
	}
	level := 0
	for geo.span(level) < blocks {
		level++
	}
	root, e := build(level, blocks)
	if e != nil {
		return st, 0, e
	}
	if e = k.flush(); e != nil {
		return st, 0, e
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return st, len(memo), nil
}
func TestBacklogRepeatArchiveCatalog3672(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		ExternalFull        bool   `json:"external_full"`
		Logical             int64
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, p := range rows {
		if !p.ExternalFull {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.WireSHA {
				t.Fatal("source identity")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern); must(e) }()
			r, e := w.Commit()
			must(e)
			must(w.Close())
			for _, codec := range []uint8{archRaw, archGzip} {
				var out bytes.Buffer
				stats, e := writeArchive(s, nil, []archiveRoot{{Kind: "volume", ID: r.Volume, Generation: r.Gen}}, &out, archiveOptions{codec: codec, workers: 1})
				must(e)
				path := filepath.Join(t.TempDir(), "repeat.zsa")
				must(os.WriteFile(path, out.Bytes(), 0600))
				f, e := os.Open(path)
				must(e)
				a, e := openArchive(f, int64(out.Len()), path)
				must(e)
				var catalogRaw, catalogStored, lines, records, maprows int64
				var recordByOffset = map[int64][2]int64{}
				for _, row := range a.rows {
					if row.typ != archMemberCatalog {
						continue
					}
					catalogRaw += row.raw
					catalogStored += row.stored
					lines += int64(row.count)
					data, e := a.member(&row)
					must(e)
					data, e = decodeArchiveBlock(&row, data)
					must(e)
					for _, ln := range bytes.Split(data, []byte{'\n'}) {
						if len(ln) == 0 {
							continue
						}
						var v struct {
							Type string              `json:"t"`
							Rows [][]json.RawMessage `json:"rows"`
						}
						must(json.Unmarshal(ln, &v))
						if v.Type != "map" {
							continue
						}
						for _, r := range v.Rows {
							maprows++
							if len(r) != 4 {
								t.Fatal("expected allocated repeat row")
							}
							var off, n, rec, skip int64
							for i, d := range []*int64{&off, &n, &rec, &skip} {
								must(json.Unmarshal(r[i], d))
							}
							if skip != 0 || n <= 0 || off < 0 {
								t.Fatal("unexpected repeat mapping")
							}
							recordByOffset[off] = [2]int64{n, rec}
						}
					}
				}
				records = int64(a.hdr.Records)
				var logical, repeatUnit, recID int64
				for off := int64(0); off < p.Logical; {
					z, ok := recordByOffset[off]
					if !ok {
						t.Fatal("catalog coverage")
					}
					if off == 0 {
						repeatUnit, recID = z[0], z[1]
					}
					if z[1] != recID || z[0] > repeatUnit || z[0] <= 0 {
						t.Fatal("not a repeated physical record")
					}
					logical += z[0]
					off += z[0]
				}
				if logical != p.Logical || maprows != int64(len(recordByOffset)) {
					t.Fatal("catalog total")
				}
				must(f.Close())
				vs, e := verifyArchives([]string{path})
				must(e)
				if len(vs) != 1 || vs[0].Status != "verified" {
					t.Fatal("archive proof")
				}
				from, e := openBundles([]string{path}, false)
				must(e)
				rr, e := from.VolumeOpenReader(r.Volume, r.Gen)
				must(e)
				h := sha256.New()
				_, e = io.Copy(h, io.NewSectionReader(rr, 0, p.Logical))
				must(e)
				must(rr.Close())
				closeBundles(from)
				if fmt.Sprintf("%x", h.Sum(nil)) != p.RawSHA {
					t.Fatal("archive exact full source")
				}
				virtualRows := (int64(4) << 40) / repeatUnit
				t.Logf("codec=%d physicalArchive=%d records=%d content=%d metadata=%d catalogRaw=%d catalogStored=%d catalogLines=%d mapRows=%d exactRepeatUnit=%d exact projected giant occurrenceRows=%d minRowsPerLine=%d", codec, out.Len(), records, stats.ContentBytes, stats.MetadataBytes, catalogRaw, catalogStored, lines, maprows, repeatUnit, virtualRows, (virtualRows+archiveMapRows-1)/archiveMapRows)
			}
		})
	}
}
