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
	"testing"
	"time"
)

type price135Obj struct {
	key  string
	data []byte
}

func price135CLDR(t *testing.T, root string) []price135Obj {
	t.Helper()
	a, b := filepath.Join(root, "ref72-structured", "cldr-numbers", "01"), filepath.Join(root, "ref72-structured", "cldr-numbers", "02")
	var paths []string
	e := filepath.WalkDir(a, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		inf, e := d.Info()
		if e != nil {
			return e
		}
		if inf.Size() < 2<<10 || inf.Size() > 16<<10 {
			return nil
		}
		rel, e := filepath.Rel(a, p)
		if e != nil {
			return e
		}
		if j, e := os.Stat(filepath.Join(b, rel)); e == nil && j.Size() >= 2<<10 && j.Size() <= 16<<10 {
			paths = append(paths, rel)
		}
		return nil
	})
	if e != nil || len(paths) < 100 {
		t.Fatalf("actual CLDR pairs %d %v", len(paths), e)
	}
	sort.Strings(paths)
	var out []price135Obj
	for i := 0; i < min(len(paths), 100); i++ {
		p := paths[i*(len(paths)-1)/99]
		x, e := os.ReadFile(filepath.Join(a, p))
		if e != nil {
			t.Fatal(e)
		}
		y, e := os.ReadFile(filepath.Join(b, p))
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Equal(x, y) {
			continue
		}
		out = append(out, price135Obj{fmt.Sprintf("family/%03d/v0", i), x}, price135Obj{fmt.Sprintf("family/%03d/v1", i), y})
	}
	if len(out) < 40 {
		t.Fatalf("too few changed release pairs %d", len(out))
	}
	return out
}
func price135Source(t *testing.T, root string) []price135Obj {
	t.Helper()
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var out []price135Obj
	for v, n := range names {
		p, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", n+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 64; i++ {
			off := i * 4096 * 3
			out = append(out, price135Obj{fmt.Sprintf("family/%03d/v%d", i, v), bytes.Clone(p[off : off+4096])})
		}
	}
	return out
}
func price135Run(t *testing.T, data []price135Obj) {
	t.Helper()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if !s.packFormatV2() {
		t.Fatal("controlled price ablation requires exact new-format store")
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range data {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.data), true, ingestOptions{size: int64(len(o.data)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	l0, p0, e := heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, MinSaving: .01}, Profile: "archive", Algorithm: "global"}
	at, cpu := time.Now(), heat93CPU()
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil {
		t.Fatal(e)
	}
	planCPU, planWall := heat93CPU()-cpu, time.Since(at)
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
	at, cpu = time.Now(), heat93CPU()
	_, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	settleCPU, settleWall := heat93CPU()-cpu, time.Since(at)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	l1, p1, e := heat93Allocation(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	bodies := sha256.New()
	var forms [256]int
	for _, o := range data {
		obj, e := s.lookupObject("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		r := s.openBodyReaderFor(sm, byteRange{0, int64(len(o.data)) - 1}, false)
		var got []byte
		for {
			p, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			got = append(got, p...)
		}
		r.close()
		if !bytes.Equal(got, o.data) {
			t.Fatal("native exact retained body")
		}
		id := sha256.Sum256(got)
		h.Write(id[:])
		rec, e := s.authLoad(id)
		if e != nil {
			t.Fatal(e)
		}
		if rec != nil {
			forms[rec.Form]++
			v, e := rec.marshal()
			if e != nil {
				t.Fatal(e)
			}
			bodies.Write(id[:])
			bodies.Write(v)
		}
	}
	heat93Verify(t, s)
	t.Logf("objects=%d nodes=%d options=%d applied=%d plan_price=%d plan=%x retainedSHA=%x bodySHA=%x pin=%d delta=%d logical=%d->%d allocated=%d->%d planCPU=%s planWall=%s settleCPU=%s settleWall=%s", len(data), r.Nodes, r.Options, r.Applied, r.Planned.Bytes, sha256.Sum256(stable), h.Sum(nil), bodies.Sum(nil), forms[authFormPin], forms[authFormDelta], l0, l1, p0, p1, planCPU, planWall, settleCPU, settleWall)
}
func TestBacklogPrice135(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	t.Run("actual-cldr-versions", func(t *testing.T) { price135Run(t, price135CLDR(t, root)) })
	t.Run("actual-source-chunks", func(t *testing.T) { price135Run(t, price135Source(t, root)) })
}
