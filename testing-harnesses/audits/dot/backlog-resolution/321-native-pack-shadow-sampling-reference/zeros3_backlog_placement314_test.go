package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func p314CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func p314Read(t *testing.T, path string) []byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func p314Dir(t *testing.T, path string) []byte {
	var out []byte
	e := filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ".yaml" {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(out)+len(b) < 4<<20 {
				out = append(out, b...)
			}
		}
		return nil
	})
	if e != nil || len(out) == 0 {
		t.Fatal(path, e)
	}
	return out
}
func p314Panel(t *testing.T, family string, bodies [][]byte, joint bool) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		if _, e = seal199Put(s, "b", fmt.Sprintf("version/%03d", i), b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		t.Logf("family=%s joint=%t version=%d bytes=%d sha=%x", family, joint, i, len(b), sha256.Sum256(b))
	}
	before, alloc, e := elf287Size(dir)
	if e != nil {
		t.Fatal(e)
	}
	cfg := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "archive", Algorithm: "global", PackSmall: true, JointPlacement: joint}
	at, cpu := time.Now(), p314CPU()
	r, e := s.AuthorityOptimize(t.Context(), cfg)
	if e != nil || r.Failed != 0 {
		t.Fatal("native plan/apply", e, r.Failed)
	}
	elapsed, spent := time.Since(at), p314CPU()-cpu
	receipt, e := json.Marshal(struct {
		Planned, Current OptimizeState
		Changes          []OptimizeChange
		Applied, Failed  int
	}{r.Planned, r.Current, r.Changes, r.Applied, r.Failed})
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("native receipt=%s", receipt)
	at, cpu = time.Now(), p314CPU()
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	settleWall, settleCPU := time.Since(at), p314CPU()-cpu
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	after, allocated, e := elf287Size(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	packs, recs, packBytes := s.packTotals()
	for i, b := range bodies {
		ent, m, e := s.headServed("b", fmt.Sprintf("version/%03d", i))
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal("native reopened root", e)
		}
		r := s.openBodyReaderFor(m, byteRange{0, int64(len(b)) - 1}, false)
		h := sha256.New()
		var n int64
		for {
			p, e := r.next()
			if e == io.EOF {
				break
			}
			if e != nil {
				r.close()
				t.Fatal(e)
			}
			h.Write(p)
			n += int64(len(p))
		}
		r.close()
		want := sha256.Sum256(b)
		if n != int64(len(b)) || !bytes.Equal(h.Sum(nil), want[:]) {
			t.Fatal("exact native full")
		}
		off := int64(len(b)) / 2
		end := min(off+4096, int64(len(b)))
		var out []byte
		if e = s.eachServed(m, off, end, func(p []byte) { out = append(out, p...) }); e != nil || !bytes.Equal(out, b[off:end]) {
			t.Fatal("exact native range", e, len(out), end-off)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep verification", e, v.Issues)
	}
	t.Logf("family=%s joint=%t planned=%d component=%d metadata=%d layout=%d layoutwrite=%d actual_pack=%d records=%d packs=%d allocated_before=%d allocated_after=%d logical_before=%d logical_after=%d optimize_wall=%s optimize_cpu=%s settle_wall=%s settle_cpu=%s", family, joint, r.Planned.Bytes, r.Planned.ComponentBytes, r.Planned.MetaBytes, r.Planned.LayoutBytes, r.Planned.LayoutWriteBytes, packBytes, recs, packs, alloc, allocated, before, after, elapsed, spent, settleWall, settleCPU)
}
func TestBacklogPlacement314(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var source, crd, indep [][]byte
	for _, n := range names {
		source = append(source, p314Read(t, filepath.Join(root, "wholetrace47", "corpus", n+".go.txt")))
	}
	for _, n := range []string{"01", "03", "05"} {
		crd = append(crd, p314Dir(t, filepath.Join(root, "ref72-structured", "gateway-crd", n)))
	}
	for _, n := range []string{"hiredis-l1.pack", "hiredis-l9.pack"} {
		indep = append(indep, p314Read(t, filepath.Join("/tmp/zs283-corpus", n)))
	}
	for _, c := range []struct {
		name string
		b    [][]byte
	}{{"source", source}, {"gateway", crd}, {"git-compressed", indep}} {
		t.Run(c.name, func(t *testing.T) {
			for _, joint := range []bool{false, true} {
				t.Run(fmt.Sprint(joint), func(t *testing.T) { p314Panel(t, c.name, c.b, joint) })
			}
		})
	}
}
