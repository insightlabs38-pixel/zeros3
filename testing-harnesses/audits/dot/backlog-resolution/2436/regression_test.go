package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type vectorPlan2436 struct{ Truth, Full, Lazy []int }
type vectorLayout2436 struct {
	Name, DataSHA, FineSHA, CoarseSHA string
	FineRow, CoarseRow                int
	FineRows, Pages                   []string
	Queries                           []vectorPlan2436
}
type vectorManifest2436 struct {
	SourceSHA, QuerySHA string
	QueryIdx            []int
	Layouts             []vectorLayout2436
}
type exactScore2436 struct {
	id    int
	score int64
}

func TestBacklogNativeLazyVectorDirectory2436(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	owner, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if sha(owner) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := "/tmp/zs-resume/studies/2436/fixtures"
	origdir := "/workspace/scratch/59970b1bf780/zs-fashion2350/tree-fixtures"
	read := func(dir, name string) []byte { b, e := os.ReadFile(filepath.Join(dir, name)); must(e); return b }
	mraw := read(dir, "manifest.json")
	if sha(mraw) != "f5a3090ea890374c19146c74f653322626a5400f396821c9a1acb2d29e48f905" {
		t.Fatal("exact source receipt")
	}
	var m vectorManifest2436
	must(json.Unmarshal(mraw, &m))
	src := read(origdir, "source.bin")
	queries := read(dir, "queries.bin")
	if sha(src) != m.SourceSHA || sha(queries) != m.QuerySHA || len(src) != 10000*784 || len(queries) != len(m.QueryIdx)*784 {
		t.Fatal("source identities")
	}
	for _, l := range m.Layouts {
		body, fine, coarse := read(origdir, l.Name+".bin"), read(dir, l.Name+".fine"), read(dir, l.Name+".coarse")
		if sha(body) != l.DataSHA || sha(fine) != l.FineSHA || sha(coarse) != l.CoarseSHA || len(body) != len(l.Pages)*16384 || len(fine) != len(l.Pages)*l.FineRow || len(coarse) != len(l.Pages)*l.CoarseRow {
			t.Fatal("layout identity")
		}
		for _, lazy := range []bool{false, true} {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			rt, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(rt.Tree, rt.Gen)
			must(e)
			files := map[string][]byte{"/data": body, "/fine": fine, "/source": src, "/receipts": mraw}
			if lazy {
				files["/coarse"] = coarse
			}
			for _, name := range []string{"/data", "/fine", "/source", "/receipts", "/coarse"} {
				b, ok := files[name]
				if !ok {
					continue
				}
				f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0644)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("native write")
				}
				must(f.Close())
			}
			rt, e = w.Commit()
			must(e)
			must(w.Close())
			must(s.Close())
			rep, e := repackStore(root, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Layout: layoutLocality})
			must(e)
			if !rep.LiveSetOK {
				t.Fatal(rep.Issues)
			}
			s, e = OpenStore(root)
			must(e)
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			allocated := s.allocatedBytes()
			must(s.Close())
			for rep := range 2 {
				s, e = OpenStore(root)
				must(e)
				hold := s.maintRun.hold()
				reader, e := s.FileTreeOpenReader(rt.Tree, rt.Gen)
				must(e)
				if reader.Root().commit != rt.commit {
					t.Fatal("exact rooted generation")
				}
				readNative := func(f *FileTreeFileReader, off int64, n int) []byte {
					b := make([]byte, n)
					k, e := f.ReadAt(b, off)
					if e != nil && e != io.EOF {
						must(e)
					}
					if k != n {
						t.Fatal("native short read")
					}
					return b
				}
				data, e := reader.Open("/data")
				must(e)
				fineReader, e := reader.Open("/fine")
				must(e)
				var coarseReader *FileTreeFileReader
				if lazy {
					coarseReader, e = reader.Open("/coarse")
					must(e)
				}
				trace := &packTrace{}
				s.packTrace = trace
				heat := func() int64 {
					var n int64
					for _, p := range s.packSnap().packs {
						if p.heat != nil {
							n += p.heat.Load()
						}
					}
					return n
				}
				start := time.Now()
				h0 := heat()
				var requested, dataPages, fineRows int64
				for i, q := range l.Queries {
					if lazy {
						b := readNative(coarseReader, 0, len(coarse))
						requested += int64(len(b))
						if sha(b) != l.CoarseSHA {
							t.Fatal("native coarse directory")
						}
					} else {
						b := readNative(fineReader, 0, len(fine))
						requested += int64(len(b))
						if sha(b) != l.FineSHA {
							t.Fatal("native full directory")
						}
					}
					var events []int
					if lazy {
						events = q.Lazy
					} else {
						events = q.Full
					}
					var scores []exactScore2436
					query := queries[i*784 : (i+1)*784]
					for _, event := range events {
						if event < 0 {
							j := -event - 1
							b := readNative(fineReader, int64(j*l.FineRow), l.FineRow)
							fineRows++
							requested += int64(len(b))
							if sha(b) != l.FineRows[j] {
								t.Fatal("exact fine row")
							}
							continue
						}
						page := event - 1
						b := readNative(data, int64(page*16384), 16384)
						dataPages++
						requested += int64(len(b))
						if sha(b) != l.Pages[page] {
							t.Fatal("exact data page")
						}
						for k := range 20 {
							r := b[k*788 : (k+1)*788]
							id := int(binary.LittleEndian.Uint32(r))
							if id < 0 || id >= 10000 || !bytes.Equal(r[4:], src[id*784:(id+1)*784]) {
								t.Fatal("native exact vector")
							}
							var sum int64
							for j, x := range r[4:] {
								z := int64(x) - int64(query[j])
								sum += z * z
							}
							scores = append(scores, exactScore2436{id, sum})
						}
					}
					slices.SortFunc(scores, func(a, b exactScore2436) int {
						if a.score < b.score {
							return -1
						}
						if a.score > b.score {
							return 1
						}
						return a.id - b.id
					})
					if len(scores) < 10 {
						t.Fatal("native results")
					}
					for j := range 10 {
						if scores[j].id != q.Truth[j] {
							t.Fatal("native exact top ten", i, j)
						}
					}
				}
				t.Logf("layout=%s lazy=%v rep=%d allocated=%d queries=%d data_pages=%d fine_rows=%d logical_read=%d heat=%d run_readats=%d stored_read=%d wall=%s", l.Name, lazy, rep, allocated, len(l.Queries), dataPages, fineRows, requested, heat()-h0, trace.ReadAts.Load(), trace.StoredBytes.Load(), time.Since(start))
				if sha(readNative(data, 0, len(body))) != l.DataSHA {
					t.Fatal("whole native data")
				}
				must(reader.Check())
				must(reader.Close())
				hold()
				must(s.Close())
			}
		}
	}
}
