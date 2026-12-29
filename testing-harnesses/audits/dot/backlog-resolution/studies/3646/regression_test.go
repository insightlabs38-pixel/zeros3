package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeLR51Physical3646(t *testing.T) {
	dir := "/workspace/scratch/59970b1bf780/zs-lr51-3635"
	f, e := os.Open(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, e := r.ReadAll()
	if e != nil || len(rows) != 24 {
		t.Fatal(e)
	}
	type profile struct {
		name string
		data []byte
	}
	var inputs []profile
	seen := map[string]int{}
	by := map[string]profile{}
	var all []profile
	for _, x := range rows[1:] {
		data, e := os.ReadFile(filepath.Join(dir, x[0]+".bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != x[10] {
			t.Fatal("pinned source", x[0], e)
		}
		v := profile{x[0], data}
		by[x[0]] = v
		all = append(all, v)
		if seen[x[1]] < 2 {
			label := x[1]
			if seen[x[1]] != 0 {
				label += "-holdout-" + x[0]
			}
			inputs = append(inputs, profile{label, data})
			seen[x[1]]++
		}
	}
	for _, x := range all {
		var other string
		if strings.HasPrefix(x.name, "oa-") {
			other = "oc-" + strings.TrimPrefix(x.name, "oa-")
		} else if strings.HasPrefix(x.name, "ra-") {
			other = "rb-" + strings.TrimPrefix(x.name, "ra-")
		}
		y, ok := by[other]
		if !ok || len(y.data) != len(x.data) {
			continue
		}
		xor := make([]byte, len(x.data))
		for j := range xor {
			xor[j] = x.data[j] ^ y.data[j]
		}
		inputs = append(inputs, profile{x.name + "-xor-" + other, xor})
	}
	if len(inputs) != 17 {
		t.Fatal("expected 10 absolute and seven actual XOR", len(inputs))
	}
	for _, x := range inputs {
		for _, window := range []int{64 << 10, 256 << 10} {
			t.Run(fmt.Sprintf("%s-%d", x.name, window), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				type frame struct {
					id, sum [32]byte
					kind    string
					length  int
					encoded int
				}
				type lane struct {
					name               string
					s                  *Store
					records            []frame
					logical, allocated int64
				}
				var lanes []*lane
				for _, name := range []string{"planes", "FPE", "window"} {
					root := t.TempDir()
					s, e := OpenStore(root)
					must(e)
					q := &lane{name: name, s: s}
					lanes = append(lanes, q)
					b, e := s.newPackBuilder(tierHot, newCompressor(true), (len(x.data)+window-1)/window)
					must(e)
					defer b.Abort()
					seen := map[[32]byte]bool{}
					for off := 0; off < len(x.data); off += window {
						raw := x.data[off:min(len(x.data), off+window)]
						var p []byte
						kind := name
						switch name {
						case "planes":
							p = repMDPlaneChunks(raw, 2, len(raw)/2)
						case "FPE":
							z, ok := ncNumcoreFPEEncode(ncNumcoreDBF16, raw)
							if ok && len(z) < len(raw) {
								p = z
							} else {
								kind = "raw"
								p = raw
							}
						case "window":
							p = lr51ExpWindow(raw)
							if len(p) > repDirectMax {
								kind = "planes"
								p = repMDPlaneChunks(raw, 2, len(raw)/2)
							}
						}
						if len(p) > repDirectMax {
							t.Fatal("physical record cap")
						}
						id := sha256.Sum256(p)
						if !seen[id] {
							b.Add(id, p)
							seen[id] = true
						}
						q.records = append(q.records, frame{id: id, sum: sha256.Sum256(raw), kind: kind, length: len(raw), encoded: len(p)})
					}
					path, entries, e := b.Finish()
					must(e)
					_, e = s.publishPack(tierHot, path, entries)
					must(e)
					must(s.Close())
					q.s, e = OpenStore(root)
					must(e)
					defer q.s.Close()
					must(filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						if d.IsDir() || !strings.HasSuffix(path, packFileSuffix) {
							return nil
						}
						i, e := d.Info()
						if e != nil {
							return e
						}
						q.logical += i.Size()
						if st, ok := i.Sys().(*syscall.Stat_t); ok {
							q.allocated += st.Blocks * 512
						} else {
							q.allocated += i.Size()
						}
						return nil
					}))
					if q.logical == 0 {
						t.Fatal("actual physical pack")
					}
				}
				decode := func(q *lane, j int) ([]byte, int) {
					f := q.records[j]
					enc, e := q.s.casRead(f.id)
					must(e)
					if sha256.Sum256(enc) != f.id {
						t.Fatal("native physical record SHA")
					}
					var out []byte
					switch f.kind {
					case "raw":
						out = enc
					case "planes":
						out = make([]byte, f.length)
						repMDunplane(out, enc, 2)
					case "FPE":
						out, e = ncNumcoreFPEDecode(ncNumcoreDBF16, enc, f.length/2)
						must(e)
					case "window":
						out = make([]byte, f.length)
						must(lr51UndoWindow(out, enc[1:]))
					}
					if len(out) != f.length || sha256.Sum256(out) != f.sum {
						t.Fatal("exact whole-window proof")
					}
					return out, len(enc)
				}
				for _, q := range lanes {
					for j := range q.records {
						got, _ := decode(q, j)
						off := j * window
						if !bytes.Equal(got, x.data[off:off+len(got)]) {
							t.Fatal("actual whole control")
						}
					}
				}
				for _, size := range []int{4096, 65536} {
					type measure struct {
						wall         time.Duration
						calls, bytes int
					}
					m := map[string][]measure{}
					for round := 0; round < 3; round++ {
						for shift := range lanes {
							q := lanes[(round+shift)%len(lanes)]
							st := time.Now()
							calls, requested := 0, 0
							for k := 0; k < 32; k++ {
								n := min(size, len(x.data))
								off := 0
								if len(x.data) > n {
									off = (k * 7919) % (len(x.data) - n + 1)
								}
								var out []byte
								for cursor := off; cursor < off+n; {
									j := cursor / window
									decoded, encoded := decode(q, j)
									calls++
									requested += encoded
									lo := cursor - j*window
									take := min(len(decoded)-lo, off+n-cursor)
									out = append(out, decoded[lo:lo+take]...)
									cursor += take
								}
								if !bytes.Equal(out, x.data[off:off+n]) {
									t.Fatal("actual selected range")
								}
							}
							m[q.name] = append(m[q.name], measure{time.Since(st), calls, requested})
						}
					}
					for _, q := range lanes {
						v := m[q.name]
						sort.Slice(v, func(i, j int) bool { return v[i].wall < v[j].wall })
						p := v[len(v)/2]
						t.Logf("actual %s window=%d query=%d lane=%s physical logical=%d allocated=%d median=%s calls=%d encoded payload bytes=%d", x.name, window, size, q.name, q.logical, q.allocated, p.wall, p.calls, p.bytes)
					}
				}
			})
		}
	}
}
