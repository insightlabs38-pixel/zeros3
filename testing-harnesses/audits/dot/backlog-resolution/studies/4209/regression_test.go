package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeExactKeyPagePacking4209(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var mf []struct {
		File, ContentSHA string
		Offset, Size     int64
		Keys, Postings   int
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(p, &mf))
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"), "pages.bin"))
	must(e)
	l := ExactKeyPageLimits{Keys: 32768, Postings: 32768, KeyBytes: 1 << 20, PayloadBytes: 4 << 20, WireBytes: 4 << 20, TotalKeyBytes: 16 << 20}
	type page struct {
		wire         []byte
		sem, wireSHA [32]byte
		entries      []ExactKeyPageEntry
	}
	type cohort struct {
		Name      string
		Pages     []page
		Reference map[string][]uint64
	}
	var cohorts []cohort
	var sumKeys, wireBytes int
	for _, f := range mf {
		b := raw[f.Offset : f.Offset+f.Size]
		h := sha256.Sum256(b)
		if fmt.Sprintf("%x", h) != f.ContentSHA {
			t.Fatal("fixture")
		}
		c := exactKeyCursor{p: b}
		var a []ExactKeyPageEntry
		for i := 0; i < f.Keys; i++ {
			n, e := c.count(l.KeyBytes)
			must(e)
			k, e := c.take(n)
			must(e)
			n, e = c.count(l.Postings)
			must(e)
			o := make([]uint64, n)
			for j := range o {
				o[j], e = c.u()
				must(e)
			}
			a = append(a, ExactKeyPageEntry{bytes.Clone(k), o})
		}
		if c.at != len(b) {
			t.Fatal("source extent")
		}
		w, sem, e := EncodeExactKeyPage(ctx, a, l)
		must(e)
		if sem != h {
			t.Fatal("canonical")
		}
		if len(cohorts) == 0 || cohorts[len(cohorts)-1].Name != f.File {
			cohorts = append(cohorts, cohort{f.File, nil, map[string][]uint64{}})
		}
		g := &cohorts[len(cohorts)-1]
		for _, x := range a {
			if _, ok := g.Reference[string(x.Key)]; ok {
				t.Fatal("duplicate page key")
			}
			g.Reference[string(x.Key)] = x.Ordinals
		}
		g.Pages = append(g.Pages, page{w, sem, sha256.Sum256(w), a})
		wireBytes += len(w)
		sumKeys += len(a)
	}
	if len(cohorts) != 11 || sumKeys != 327128 || len(mf) != 916 || wireBytes != 4465225 {
		t.Fatal("actual inventory", len(cohorts), sumKeys, wireBytes)
	}
	type desc struct {
		First, Last    []byte
		Path           string
		Offset, Size   int64
		Semantic, Wire [32]byte
		Keys           int
	}
	type directory struct {
		Name  string
		Pages []desc
	}
	alloc := func(d string) int64 {
		var n int64
		must(filepath.Walk(d, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if v, ok := f.Sys().(*syscall.Stat_t); ok {
				n += v.Blocks * 512
			}
			return nil
		}))
		return n
	}
	for _, width := range []int{0, 16 << 10, 64 << 10, 256 << 10} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			d := t.TempDir()
			s, e := OpenStore(d)
			must(e)
			w, e := s.fileTreeNew()
			must(e)
			put := func(path string, b []byte) { op := FileTreeOp{Op: "put", Path: path, Data: b}; must(w.Apply(&op)) }
			var dirs []directory
			groups := 0
			var groupedBytes int64
			start := time.Now()
			for ci, c := range cohorts {
				dr := directory{Name: c.Name}
				var group []byte
				groupID := 0
				path := func() string { return fmt.Sprintf("/index-%d-group-%d", ci, groupID) }
				flush := func() {
					if len(group) > 0 {
						put(path(), group)
						groupedBytes += int64(len(group))
						groups++
						groupID++
						group = nil
					}
				}
				for _, p := range c.Pages {
					if len(group) > 0 && (width == 0 || len(p.wire) > width-len(group)) {
						flush()
					}
					a := p.entries
					dr.Pages = append(dr.Pages, desc{a[0].Key, a[len(a)-1].Key, path(), int64(len(group)), int64(len(p.wire)), p.sem, p.wireSHA, len(a)})
					group = append(group, p.wire...)
				}
				flush()
				dirs = append(dirs, dr)
			}
			db, e := json.Marshal(dirs)
			must(e)
			dh := sha256.Sum256(db)
			put("/directory", db)
			root, e := w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			must(s.Close())
			writeNS := time.Since(start).Nanoseconds()
			physical := alloc(d)
			s, e = OpenStore(d)
			must(e)
			defer s.Close()
			r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			defer r.Close()
			if r.root.Commitment() != root.Commitment() {
				t.Fatal("root")
			}
			f, e := r.Open("/directory")
			must(e)
			b := make([]byte, f.Info.Size)
			n, e := f.ReadAt(b, 0)
			must(e)
			if n != len(b) || sha256.Sum256(b) != dh {
				t.Fatal("directory proof")
			}
			var actual []directory
			must(json.Unmarshal(b, &actual))
			if !reflect.DeepEqual(dirs, actual) {
				t.Fatal("directory identity")
			}
			read := func(q desc) []ExactKeyPageEntry {
				f, e := r.Open(q.Path)
				must(e)
				if q.Offset < 0 || q.Size <= 0 || q.Offset > f.Info.Size-q.Size {
					t.Fatal("range")
				}
				wire := make([]byte, q.Size)
				n, e := f.ReadAt(wire, q.Offset)
				must(e)
				if int64(n) != q.Size || sha256.Sum256(wire) != q.Wire {
					t.Fatal("wire proof")
				}
				a, e := DecodeExactKeyPage(ctx, wire, q.Semantic, l)
				must(e)
				if len(a) != q.Keys || !bytes.Equal(a[0].Key, q.First) || !bytes.Equal(a[len(a)-1].Key, q.Last) {
					t.Fatal("page geometry")
				}
				return a
			}
			var readNS int64
			var queryWire int64
			queries, negative, whole := 0, 0, 0
			rng := rand.New(rand.NewSource(4209))
			for i, dr := range actual {
				c := cohorts[i]
				for j, q := range dr.Pages {
					a := read(q)
					if !reflect.DeepEqual(c.Pages[j].entries, a) {
						t.Fatal("full native decoded page")
					}
					whole += len(a)
				}
				keys := make([]string, 0, len(c.Reference))
				for k := range c.Reference {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				var selected []string
				for j := 0; j < 128; j++ {
					selected = append(selected, keys[rng.Intn(len(keys))])
				}
				for j := 0; j < 32; j++ {
					selected = append(selected, keys[rng.Intn(len(keys))]+"\x00")
				}
				for _, k := range selected {
					start := time.Now()
					j := sort.Search(len(dr.Pages), func(j int) bool { return bytes.Compare(dr.Pages[j].Last, []byte(k)) >= 0 })
					var got []uint64
					if j < len(dr.Pages) && bytes.Compare(dr.Pages[j].First, []byte(k)) <= 0 {
						q := dr.Pages[j]
						a := read(q)
						queryWire += q.Size
						m := sort.Search(len(a), func(i int) bool { return bytes.Compare(a[i].Key, []byte(k)) >= 0 })
						if m < len(a) && string(a[m].Key) == k {
							got = a[m].Ordinals
						}
					}
					readNS += time.Since(start).Nanoseconds()
					if !reflect.DeepEqual(got, c.Reference[k]) {
						t.Fatal("exact query")
					}
					if got == nil {
						negative++
					}
					queries++
				}
			}
			if whole != sumKeys || groupedBytes != int64(wireBytes) {
				t.Fatal("whole inventory")
			}
			chk, e := s.Verify(true)
			must(e)
			if !chk.ok() {
				t.Fatal("deep")
			}
			t.Logf("actual width=%d groups=%d directoryBytes=%d rawWires=%d nativeAllocated=%d queries=%d negative=%d logicalQueryWire=%d writeNS=%d queryNS=%d", width, groups, len(db), groupedBytes, physical, queries, negative, queryWire, writeNS, readNS)
		})
	}
}
