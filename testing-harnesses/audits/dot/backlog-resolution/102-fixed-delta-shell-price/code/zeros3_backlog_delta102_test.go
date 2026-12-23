package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func delta102CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func delta102Meta(g *rgGraph, nd *rgNode, o *rgOpt, ps []authPiece) (int64, error) {
	r := authRecord{SHA: nd.sha, Size: nd.size, Gen: 1, Form: authFormDelta, Depth: 1, Sketch: make([]uint64, 16), Pieces: ps}
	for _, i := range o.bases {
		r.Bases = append(r.Bases, xdBaseRef{g.nodes[i].sha, g.nodes[i].size})
	}
	b, e := r.marshal()
	if e != nil {
		return 0, e
	}
	return g.roundMeta(int64(len(b))), nil
}
func TestBacklogDelta102Shell(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root := os.Getenv("ZEROS3_DELTA102_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	var pieces []authPiece
	for off := 0; off+4096 <= len(b) && len(pieces) < 1024; off += 4096 {
		raw := b[off : off+4096]
		id, e := s.casWrite(raw)
		if e != nil {
			t.Fatal(e)
		}
		pieces = append(pieces, authPiece{SHA: id, Len: int64(len(raw))})
	}
	if len(pieces) < 1024 {
		t.Fatal("need actual source chunks")
	}
	nd := &rgNode{sha: sha256.Sum256(b), size: int64(len(b))}
	nodes := []*rgNode{nd, &rgNode{size: 127}, &rgNode{size: 128}, &rgNode{size: 16383}, &rgNode{size: 16384}}
	g := &rgGraph{s: s, nodes: nodes, cid: map[[32]byte]int32{}, block: 4096}
	for _, p := range pieces {
		g.comp(p.SHA, p.Len, p.Len+packRecordBytes)
	}
	for _, n := range []int{1, 32, 128, 512, 1024, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			ps := make([]authPiece, n)
			for i := range ps {
				ps[i] = pieces[i%len(pieces)]
			}
			bases := []int32{1, 2, 3, 4}
			for _, mode := range []string{"loose", "grouped", "raw-record-price"} {
				g.grouped = mode == "grouped"
				g.pol.recordGroup = 0
				if mode == "raw-record-price" {
					g.pol.recordGroup = 1
				}
				o := &rgOpt{bases: bases, pieces: make([]int32, 0, n), comps: make([]int32, 0, n)}
				want, e := delta102Meta(g, nd, o, ps)
				if e != nil {
					t.Fatal(e)
				}
				unique := map[int32]bool{}
				for _, p := range ps {
					unique[g.cid[p.SHA]] = true
				}
				price := func(int) int64 { t.Fatal("known components should not be repriced"); return 0 }
				run := func() {
					o.pieces = o.pieces[:0]
					o.comps = o.comps[:0]
					o.write = 0
					o.meta = 0
					if e := g.deltaShell(nd, o, ps, price); e != nil {
						t.Fatal(e)
					}
					if o.meta != want || o.write != want || len(o.comps) != len(unique) || len(o.pieces) != n {
						t.Fatalf("exact shell row or price, got meta %d write %d components %d expected %d/%d", o.meta, o.write, len(o.comps), want, len(unique))
					}
					for i, p := range ps {
						if o.pieces[i] != g.cid[p.SHA] {
							t.Fatal("piece order")
						}
					}
				}
				run()
				times := max(3, 4096/n)
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				at, cpu := time.Now(), delta102CPU()
				for range times {
					run()
				}
				runtime.ReadMemStats(&after)
				t.Logf("pieces=%d mode=%s trials=%d exact_meta=%d alloc_bytes_per=%.1f allocs_per=%.1f elapsed=%s cpu=%s", n, mode, times, want, float64(after.TotalAlloc-before.TotalAlloc)/float64(times), float64(after.Mallocs-before.Mallocs)/float64(times), time.Since(at), delta102CPU()-cpu)
			}
		})
	}
	// Bounds at legitimate empty/short shell state, exactly matching the
	// incumbent marshal gate; this is planner metadata, not an externally
	// supplied record parser or a server input.
	o := &rgOpt{}
	if e := g.deltaShell(&rgNode{size: 0}, o, nil, func(int) int64 { return 0 }); e == nil {
		t.Fatal("size bound")
	}
	o = &rgOpt{bases: []int32{0, 0, 0, 0, 0}}
	if e := g.deltaShell(nd, o, nil, func(int) int64 { return 0 }); e == nil {
		t.Fatal("base bound")
	}
}
func TestBacklogDelta102Plan(t *testing.T) {
	root := os.Getenv("ZEROS3_DELTA102_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) < 4 {
		t.Fatal("historical sources absent")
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
	data := map[string][]byte{}
	for i, f := range files[:4] {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		key := fmt.Sprintf("series/%02d", i)
		data[key] = b
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 2, Candidates: 4, Workers: 2, MinSaving: 0.01}, Profile: "archive", Algorithm: "global"}
	at, cpu := time.Now(), delta102CPU()
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil {
		t.Fatal(e)
	}
	stable, e := json.Marshal(struct {
		Nodes, Options, Components, Encodes, Applied, Failed int
		Planned                                              OptimizeState
		Changes                                              []OptimizeChange
	}{r.Nodes, r.Options, r.Components, r.Encodes, r.Applied, r.Failed, r.Planned, r.Changes})
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("plan identity=%x wall=%s cpu=%s stable=%s", sha256.Sum256(stable), time.Since(at), delta102CPU()-cpu, stable)
	if r.Failed != 0 {
		t.Fatal("plan failure")
	}
	var keys []string
	for k := range data {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		b := data[k]
		sum := sha256.Sum256(b)
		rec, e := s.authLoad(sum)
		if e != nil {
			t.Fatal(e)
		}
		if rec != nil {
			v, e := rec.marshal()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("record %s form=%d digest=%x", k, rec.Form, sha256.Sum256(v))
		}
		obj, e := s.lookupObject("b", k)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		rd := s.openBodyReaderFor(m, byteRange{0, int64(len(b)) - 1}, false)
		var out []byte
		for {
			p, e := rd.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				rd.close()
				t.Fatal(e)
			}
			out = append(out, p...)
		}
		rd.close()
		if !bytes.Equal(out, b) {
			t.Fatal("exact native read", k)
		}
	}
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal("deep verify", e, check.Issues)
	}
}
