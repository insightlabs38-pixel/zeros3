package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/bits"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeNarrowID2257(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var hashes []uint64
	var positive, held [][]byte
	stop := fmt.Errorf("done")
	e := filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 4096), 1<<20)
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		n := 0
		for sc.Scan() {
			n++
			id := []byte(fmt.Sprintf("%s:%d", rel, n))
			h := streamHash(id)
			if len(hashes) < 1000000 {
				hashes = append(hashes, h)
				if len(hashes)%20 == 0 {
					positive = append(positive, id)
				}
			} else if len(held) < 50000 {
				held = append(held, id)
			} else {
				return stop
			}
		}
		return sc.Err()
	})
	if e != nil && e != stop {
		t.Fatal(e)
	}
	if len(hashes) != 1000000 || len(held) != 50000 {
		t.Fatal("actual corpus", len(hashes), len(held))
	}
	slices.Sort(hashes)
	hashes = slices.Compact(hashes)
	set, ok := newStreamSet(hashes, 1<<40)
	if !ok {
		t.Fatal("native encoding")
	}
	body := append(binary.AppendUvarint(nil, uint64(set.n)), byte(set.p))
	body = append(body, set.bits...)
	row := stateRun{IDs: int64(set.n), SetAt: 6, IndexAt: 6 + int64(len(body)), Set: fmt.Sprintf("%x", sha256.Sum256(body))}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	wide := set.values()
	wideTime := time.Since(start)
	runtime.ReadMemStats(&after)
	wideAlloc := after.TotalAlloc - before.TotalAlloc
	runtime.GC()
	runtime.ReadMemStats(&before)
	start = time.Now()
	ix := &stateRunIndex{run: row}
	must(ix.parseSet(body))
	narrowTime := time.Since(start)
	runtime.ReadMemStats(&after)
	narrowAlloc := after.TotalAlloc - before.TotalAlloc
	if len(ix.idVals32) != set.n || ix.idVals != nil {
		t.Fatal("native narrow dispatch")
	}
	for i, v := range ix.idVals32 {
		if uint64(v) != wide[i] {
			t.Fatal("value", i)
		}
	}
	query := append(append([][]byte(nil), positive...), held...)
	for rep := 0; rep < 3; rep++ {
		start = time.Now()
		expected := make([]bool, len(query))
		for i, id := range query {
			v, _ := bits.Mul64(streamHash(id), uint64(set.n)<<set.p)
			_, expected[i] = slices.BinarySearch(wide, v)
		}
		stock := time.Since(start)
		start = time.Now()
		for i, id := range query {
			if ix.mayHaveID(id) != expected[i] {
				t.Fatal("native membership", i)
			}
		}
		t.Logf("point comparison %d stock=%v narrow=%v", rep, stock, time.Since(start))
	}
	if narrowAlloc >= wideAlloc*3/4 {
		t.Fatal("narrow allocation", wideAlloc, narrowAlloc)
	}
	t.Logf("native actual %d IDs, encoded %d, decoded allocation %d->%d, build %v->%v", set.n, len(body), wideAlloc, narrowAlloc, wideTime, narrowTime)
	bad := body[:len(body)/2]
	badrow := row
	badrow.IndexAt = badrow.SetAt + int64(len(bad))
	badrow.Set = fmt.Sprintf("%x", sha256.Sum256(bad))
	reject := &stateRunIndex{run: badrow}
	if reject.parseSet(bad) == nil {
		t.Fatal("truncated filter")
	}
	// Direct impossible narrow range falls back before allocation; a wide anomalous value also falls back.
	if _, w, _ := (streamSet{n: 1 << 23, p: 10, bits: []byte{0}}).stateValues32(); !w {
		t.Fatal("wide threshold")
	}
	// Actual local signed run, exact key checks after the filter, cache reused.
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("id2257"))
	cred := Credentials{AccessKeyID: "LOCAL2257", SecretAccessKey: "NativeNarrowFilter"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	sc, e := newStreamClient(cfg, "s3://id2257/source")
	must(e)
	c, e := newStreamStateClient(sc, "actual")
	must(e)
	ids := slices.Clone(positive[:20000])
	slices.SortFunc(ids, func(a, b []byte) int { return slices.Compare(a, b) })
	w := newStateRunWriter()
	have := map[string]bool{}
	for i, id := range ids {
		must(w.add(append([]byte{'i'}, id...), binary.AppendUvarint(nil, uint64(i+1))))
		have[string(id)] = true
	}
	b, r := w.finish()
	r.Written = 1
	must(c.putRun(ctx, b, r))
	read, e := newStreamStateClient(sc, "actual")
	must(e)
	check := append(append([][]byte(nil), ids[:2500]...), held[:2500]...)
	got, e := read.seenIDs(ctx, []stateRun{r}, check)
	must(e)
	for _, id := range check {
		if got[string(id)] != have[string(id)] {
			t.Fatal("exact full ID mismatch")
		}
	}
	cached, e := read.index(ctx, r)
	must(e)
	if len(cached.idVals32) != len(ids) || cached.idVals != nil {
		t.Fatal("native cache")
	}
	req := read.stats.Requests
	must(read.ids(ctx, cached))
	if req != read.stats.Requests {
		t.Fatal("reloaded narrow cache")
	}
	// Empty and width boundary helpers do not alter the stock decoder contract.
	if v, w, complete := (streamSet{n: 0, p: 0}).stateValues32(); w || !complete || len(v) != 0 {
		t.Fatal("empty")
	}
	// Width-anomalous but structurally complete historic encoding: exact
	// wide fallback must keep the incumbent decoded value rather than narrow it.
	over := append([]byte{1, 10}, bytes.Repeat([]byte{0xff}, 1<<19)...)
	over = append(over, 0, 0)
	overRow := stateRun{IDs: 1, SetAt: 0, IndexAt: int64(len(over)), Set: fmt.Sprintf("%x", sha256.Sum256(over))}
	ox := &stateRunIndex{run: overRow}
	must(ox.parseSet(over))
	if ox.idVals32 != nil || len(ox.idVals) != 1 || ox.idVals[0] != uint64(math.MaxUint32)+1 {
		t.Fatal("anomalous wide fallback", ox.idVals)
	}

}
