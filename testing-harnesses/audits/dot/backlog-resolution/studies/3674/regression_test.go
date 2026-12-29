package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type alpSource3674 struct {
	File, SHA string
	Raw       []byte
}
type alpRoot3674 struct {
	recipe  bool
	id, sum [32]byte
	size    int
}

func TestBacklogALPPhysicalPack3674(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3188/out/result.json")
	must(e)
	var manifest struct{ Sources []struct{ File, SHA string } }
	must(json.Unmarshal(b, &manifest))
	sources := []alpSource3674{{File: "/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet", SHA: "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0"}}
	for _, s := range manifest.Sources {
		sources = append(sources, alpSource3674{File: filepath.Join("/workspace/scratch/59970b1bf780/zs-alp-holdout3188", s.File), SHA: s.SHA})
	}
	for i := range sources {
		sources[i].Raw, e = os.ReadFile(sources[i].File)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(sources[i].Raw)) != sources[i].SHA {
			t.Fatal("actual pinned fixture")
		}
	}
	groups := [][]alpSource3674{}
	for _, s := range sources {
		groups = append(groups, []alpSource3674{s})
	}
	groups = append(groups, sources)
	for _, group := range groups {
		name := filepath.Base(group[0].File)
		if len(group) > 1 {
			name = "all-four"
		}
		t.Run(name, func(t *testing.T) {
			for _, lane := range []string{"raw-record", "incumbent", "research"} {
				root := t.TempDir()
				s, e := OpenStore(root)
				must(e)
				defer s.Close()
				builder, e := s.newPackBuilder(tierHot, newCompressor(true), 4096)
				must(e)
				defer builder.Abort()
				seen := map[[32]byte][]byte{}
				add := func(id [32]byte, data []byte) {
					if sha256.Sum256(data) != id || len(data) > repDirectMax {
						t.Fatal("component identity/cap")
					}
					if v, ok := seen[id]; ok {
						if !bytes.Equal(v, data) {
							t.Fatal("duplicate mismatch")
						}
						return
					}
					seen[id] = bytes.Clone(data)
					builder.Add(id, data)
				}
				var roots []alpRoot3674
				var elapsed time.Duration
				for _, x := range group {
					raw := x.Raw
					sr := alpRoot3674{size: len(raw), sum: sha256.Sum256(raw)}
					start := time.Now()
					if lane == "raw-record" {
						sr.id = sr.sum
						add(sr.id, raw)
					} else {
						lim := repPQLimits{alpResearch: lane == "research"}
						pieces := map[repPQID][]byte{}
						recipe, _, stats, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim}, func(_ string, id repPQID, p []byte) error {
							if sha256.Sum256(p) != id {
								return errRepCorrupt
							}
							if v, ok := pieces[id]; ok && !bytes.Equal(v, p) {
								return errRepCorrupt
							}
							pieces[id] = bytes.Clone(p)
							return nil
						})
						if errors.Is(e, repPQErrUnsupported) && lane == "incumbent" {
							sr.id = sr.sum
							add(sr.id, raw)
							t.Logf("%s %s incumbent explicit raw fallback", lane, filepath.Base(x.File))
						} else {
							must(e)
							sr.recipe = true
							sr.id = sha256.Sum256(recipe)
							ids := make([]repPQID, 0, len(pieces))
							for id := range pieces {
								ids = append(ids, id)
							}
							sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
							for _, id := range ids {
								add(id, pieces[id])
							}
							add(sr.id, recipe)
							t.Logf("%s %s recipe=%d logical=%d opaque=%d", lane, filepath.Base(x.File), len(recipe), stats.LogicalChunks, stats.OpaqueChunks)
						}
					}
					elapsed += time.Since(start)
					roots = append(roots, sr)
				}
				path, entries, e := builder.Finish()
				must(e)
				_, e = s.publishPack(tierHot, path, entries)
				must(e)
				must(s.Close())
				s, e = OpenStore(root)
				must(e)
				defer s.Close()
				var logical, allocated, read int64
				must(filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() || !strings.HasSuffix(path, packFileSuffix) {
						return nil
					}
					st, e := d.Info()
					if e != nil {
						return e
					}
					logical += st.Size()
					if a, ok := st.Sys().(*syscall.Stat_t); ok {
						allocated += a.Blocks * 512
					} else {
						allocated += st.Size()
					}
					return nil
				}))
				get := func(id repPQID) ([]byte, error) {
					v, e := s.casRead(id)
					if e != nil {
						return nil, e
					}
					if sha256.Sum256(v) != id {
						return nil, errRepCorrupt
					}
					read += int64(len(v))
					return v, nil
				}
				for i, r := range roots {
					v, e := get(r.id)
					must(e)
					if r.recipe {
						lim := repPQLimits{alpResearch: lane == "research"}
						var out bytes.Buffer
						must(repPQDecode(&out, v, get, lim))
						if !bytes.Equal(out.Bytes(), group[i].Raw) {
							t.Fatal("complete physical ALP pack replay")
						}
						for _, off := range []int64{0, int64(r.size / 2), int64(r.size - 97)} {
							n := min(int64(97), int64(r.size)-off)
							var q bytes.Buffer
							_, e = repPQDecodeRange(&q, v, get, off, n, lim)
							must(e)
							if !bytes.Equal(q.Bytes(), group[i].Raw[off:off+n]) {
								t.Fatal("native selected exact")
							}
						}
					} else if !bytes.Equal(v, group[i].Raw) {
						t.Fatal("raw exact")
					}
				}
				t.Logf("%s actual physical pack file=%d allocated=%d uniqueRecords=%d actual logical verified reads=%d encode/emit=%v files=%d", lane, logical, allocated, len(seen), read, elapsed, len(group))
			}
		})
	}
}
