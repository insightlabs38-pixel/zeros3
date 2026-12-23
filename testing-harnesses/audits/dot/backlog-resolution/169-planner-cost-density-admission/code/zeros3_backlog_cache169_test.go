package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type cache166Object struct {
	key  string
	data []byte
}

func TestBacklogCache169(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var objs []cache166Object
	ids := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for i, id := range ids {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		objs = append(objs, cache166Object{fmt.Sprintf("source/v%d", i), b})
		b, e = os.ReadFile(filepath.Join(root, "exe71", id, "zeros3"))
		if e != nil {
			t.Fatal(e)
		}
		objs = append(objs, cache166Object{fmt.Sprintf("elf/v%d", i), b[:8<<20]})
	}
	b, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for i, off := range []int{0, 2 << 20, 4 << 20} {
		objs = append(objs, cache166Object{fmt.Sprintf("json/v%d", i), b[off : off+8<<20]})
	}
	expected := map[string]OptimizeState{}
	scopes := []string{"source/", "elf/", "json/", "source/", "json/", "elf/", "source/", "elf/", "json/"}
	for _, budget := range []string{"off", "stock", "density"} {
		t.Run(budget, func(t *testing.T) {
			cap := budget
			if budget != "off" {
				cap = "1"
			}
			t.Setenv("ZEROS3_PLAN_CACHE", cap)
			cache169Enabled = budget == "density"
			cache169Costs = map[string]int64{}
			cache169SameEvicted = 0
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if e = s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			s.writeBinaryManifests = true
			for _, o := range objs {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(o.data), true, ingestOptions{size: int64(len(o.data)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("fixture %s bytes=%d sha=%x", o.key, len(o.data), sha256.Sum256(o.data))
			}
			var sumCPU time.Duration
			for i, scope := range scopes {
				if budget == "off" && i >= 3 {
					break
				}
				// Restart clears in-process price/index/format memo. Retain only normal durable disposable cache.
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, Order: "newest", AllowDelta: true, MaxBases: 2, Candidates: 4, Workers: 2, MaxDepth: 3, Bucket: "b", Prefix: scope}, Profile: "archive", Algorithm: "global", FastReencode: true}
				at, cpu := time.Now(), heat93CPU()
				rep, e := s.AuthorityOptimize(t.Context(), pol)
				used := heat93CPU() - cpu
				sumCPU += used
				if e != nil || rep.Failed != 0 {
					t.Fatal(e, rep.Failed)
				}
				if budget == "off" {
					expected[scope] = rep.Planned
				} else if !reflect.DeepEqual(expected[scope], rep.Planned) {
					t.Fatalf("exact plan differs scope=%s expected=%+v got=%+v", scope, expected[scope], rep.Planned)
				}
				var logical, physical int64
				var files, segments int
				cacheDir := filepath.Join(dir, rgPlanCacheDir)
				if _, e := os.Stat(cacheDir); e == nil {
					logical, physical, e = heat93Allocation(cacheDir)
					if e != nil {
						t.Fatal(e)
					}
					es, e := os.ReadDir(cacheDir)
					if e != nil {
						t.Fatal(e)
					}
					files = len(es)
					for _, f := range es {
						if len(f.Name()) == 65 && f.Name()[0] == 'B' {
							segments++
						}
					}
				}
				q, e := json.Marshal(rep.Reuse)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("budget=%s epoch=%d scope=%s CPU=%s wall=%s cache_logical=%d cache_allocated=%d files=%d segments=%d reuse=%s", budget, i, scope, used, time.Since(at), logical, physical, files, segments, q)
			}
			heat93Verify(t, s)
			for _, o := range objs {
				obj, err := s.lookupObject("b", o.key)
				if err != nil {
					t.Fatal(err)
				}
				m, err := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
				if err != nil {
					t.Fatal(err)
				}
				r := s.openBodyReaderFor(m, byteRange{0, int64(len(o.data)) - 1}, false)
				h := sha256.New()
				n := 0
				for {
					q, err := r.next()
					if err == io.EOF {
						break
					}
					if err != nil {
						r.close()
						t.Fatal(err)
					}
					n += len(q)
					h.Write(q)
				}
				r.close()
				sum := sha256.Sum256(o.data)
				if n != len(o.data) || !bytes.Equal(h.Sum(nil), sum[:]) {
					t.Fatal("full bytes differ", o.key)
				}
			}

			t.Logf("TOTAL mode=%s optimizer_CPU=%s same_rank_P_evictions=%d measured_costs=%d", budget, sumCPU, cache169SameEvicted, len(cache169Costs))
		})
	}
}
