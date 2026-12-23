package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
	"time"
)

func TestBacklogIdx115Plan(t *testing.T) {
	root := os.Getenv("ZEROS3_IDX115_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	sort.Strings(files)
	if len(files) < 4 {
		t.Fatal("corpus")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	var all []struct {
		key  string
		data []byte
	}
	families := 96
	if text := os.Getenv("ZEROS3_IDX115_FAMILIES"); text != "" {
		n, e := strconv.Atoi(text)
		if e != nil || n < 1 || n > 300 {
			t.Fatal("families")
		}
		families = n
	}
	for v, f := range files[:3] {
		p, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < families; i++ {
			off := i * 4096 * 3
			data := bytes.Clone(p[off : off+4096])
			key := fmt.Sprintf("family/%03d/v%02d", i, v)
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			all = append(all, struct {
				key  string
				data []byte
			}{key, data})
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, MinSaving: 0.01}, Profile: "archive", Algorithm: "global"}
	at, cpu := time.Now(), heat93CPU()
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil {
		t.Fatal(e)
	}
	elapsed, used := time.Since(at), heat93CPU()-cpu
	sort.Slice(r.Changes, func(i, j int) bool {
		a, _ := json.Marshal(r.Changes[i])
		b, _ := json.Marshal(r.Changes[j])
		return bytes.Compare(a, b) < 0
	})
	stable, e := json.Marshal(struct {
		Nodes, Options, Encodes, Applied, Failed int
		Planned                                  OptimizeState
		Changes                                  []OptimizeChange
	}{r.Nodes, r.Options, r.Encodes, r.Applied, r.Failed, r.Planned, r.Changes})
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	count := 0
	for _, o := range all {
		obj, e := s.lookupObject("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		rr := s.openBodyReaderFor(sm, byteRange{0, int64(len(o.data)) - 1}, false)
		var got []byte
		for {
			p, e := rr.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				rr.close()
				t.Fatal(e)
			}
			got = append(got, p...)
		}
		rr.close()
		if !bytes.Equal(got, o.data) {
			t.Fatal("native planned content", o.key)
		}
		id := sha256.Sum256(got)
		h.Write(id[:])
		rec, e := s.authLoad(id)
		if e != nil {
			t.Fatal(e)
		}
		if rec != nil {
			raw, e := rec.marshal()
			if e != nil {
				t.Fatal(e)
			}
			h.Write(raw)
			count++
		}
	}
	heat93Verify(t, s)
	t.Logf("native small plan nodes=%d options=%d encodes=%d applied=%d records=%d planSHA=%x bodySHA=%x CPU=%s wall=%s physical=%d", r.Nodes, r.Options, r.Encodes, r.Applied, count, sha256.Sum256(stable), h.Sum(nil), used, elapsed, r.Planned.Bytes)
}
