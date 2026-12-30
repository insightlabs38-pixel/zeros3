package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"
)

var backlog4206Hook func(*authIdxCache, [32]byte, *authIdxEnt)

type backlog4206Trace struct {
	Miss, InFlight, Hit, Newest, Peak, Scanned, Moved, GuardScanned int
	Depth                                                           [8]int
}

func (q *backlog4206Trace) record(c *authIdxCache, sha [32]byte, e *authIdxEnt) {
	n := len(c.order)
	q.Peak = max(q.Peak, n)
	if e == nil {
		q.Miss++
		return
	}
	i := slices.Index(c.order, sha)
	if i < 0 {
		q.InFlight++
		q.Scanned += n
		q.GuardScanned += n
		return
	}
	depth := n - i
	q.Hit++
	q.Scanned += i + 1
	q.Moved += depth - 1
	if depth == 1 {
		q.Newest++
		q.GuardScanned++
	} else {
		q.GuardScanned += i + 2
	}
	j := 0
	for depth > 1 && j < len(q.Depth)-1 {
		depth = (depth + 1) / 2
		j++
	}
	q.Depth[j]++
}
func TestBacklogNativeNonGlobalCache4206(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	engine, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(engine)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	var acquired struct {
		Files []struct {
			File, SHA string
			Size      int
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &acquired))
	var sqlite [][]byte
	for _, x := range acquired.Files {
		raw, e = os.ReadFile(os.Getenv("ZS4206_SQL") + "/" + x.File)
		must(e)
		if len(raw) != x.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA {
			t.Fatal("SQLite producer")
		}
		sqlite = append(sqlite, raw)
	}
	type item struct {
		key string
		b   []byte
	}
	var small, medium, history []item
	for i := 0; i < 192; i++ {
		base := i / 16 * 32768
		off := base + (i%16)*128
		small = append(small, item{fmt.Sprintf("family%02d", i/16), engine[off : off+4096]})
	}
	for i := 0; i < 48; i++ {
		base := i / 8 * 983040
		off := base + (i%8)*4096
		medium = append(medium, item{fmt.Sprintf("family%02d", i/8), engine[off : off+128<<10]})
	}
	for i := 0; i < 12; i++ {
		for _, b := range sqlite {
			off := i * 131072
			history = append(history, item{fmt.Sprintf("page%02d", i), b[off : off+65536]})
		}
	}
	for _, p := range []struct {
		name  string
		items []item
	}{{"source-small", small}, {"source-medium", medium}, {"sqlite-history", history}} {
		t.Run(p.name, func(t *testing.T) {
			d := t.TempDir()
			s, e := OpenStore(d)
			must(e)
			defer s.Close()
			must(s.CreateBucket("audit"))
			must(s.KeepVersions("audit"))
			bySHA := map[[32]byte][]byte{}
			for _, x := range p.items {
				sum := sha256.Sum256(x.b)
				bySHA[sum] = x.b
				_, e = s.PutObject("audit", x.key, x.b, "application/octet-stream", nil)
				must(e)
			}
			verify := func() {
				ms, e := s.liveManifests()
				must(e)
				if len(ms) != len(p.items) {
					t.Fatalf("retained roots %d expected %d", len(ms), len(p.items))
				}
				for _, m := range ms {
					sum, e := decodeHexSHA256(m.man.ObjectSHA256)
					must(e)
					want, ok := bySHA[sum]
					if !ok {
						t.Fatal("unexpected manifest")
					}
					got, e := s.readManifestRange(m.man, byteRange{start: 0, end: m.man.TotalLength - 1})
					must(e)
					if !bytes.Equal(want, got) {
						t.Fatal("source changed")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.ok() {
					t.Fatalf("deep verify %+v", v)
				}
			}
			verify()
			pol := AuthPolicy{Strategy: "forced", Order: "oldest", AllowDelta: true, Candidates: 4, MaxBases: 2, MaxDepth: 4, MinObject: 1024, MinSaving: 0.05, Workers: 1, NoZN7: true}
			start := time.Now()
			base, e := s.AuthorityMigrate(pol)
			must(e)
			stockNS := time.Since(start).Nanoseconds()
			if base.Objects != len(bySHA) {
				t.Fatalf("objects %d want %d", base.Objects, len(bySHA))
			}
			for _, workers := range []int{1, 4} {
				pol.Workers = workers
				q := backlog4206Trace{}
				backlog4206Hook = q.record
				start = time.Now()
				r, e := s.AuthorityMigrate(pol)
				observedNS := time.Since(start).Nanoseconds()
				backlog4206Hook = nil
				must(e)
				// Archive tier has no timing acceptance decision. Compare exact priced plans, not reported timing fields.
				if !reflect.DeepEqual(base.Plans, r.Plans) || base.Admitted != r.Admitted || base.CDCBytes != r.CDCBytes || base.AddedBytes != r.AddedBytes {
					t.Fatal("plan mismatch")
				}
				if q.Miss+q.Hit+q.InFlight == 0 {
					t.Fatal("no actual get calls")
				}
				t.Logf("actual %s workers=%d roots=%d distinct=%d admitted=%d stockNS=%d observedNS=%d cache=%+v", p.name, workers, len(p.items), len(bySHA), r.Admitted, stockNS, observedNS, q)
			}
			verify()
		})
	}
}
