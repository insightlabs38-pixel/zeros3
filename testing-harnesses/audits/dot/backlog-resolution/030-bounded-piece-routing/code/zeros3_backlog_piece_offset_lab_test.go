//go:build backloglab

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type backlogPieceIndex struct {
	p      []authPiece
	o64    []int64
	o32    []uint32
	stride int
	size   int64
}

func backlogBuildPieceIndex(p []authPiece, kind string) *backlogPieceIndex {
	q := &backlogPieceIndex{p: p}
	switch kind {
	case "compact32":
		for _, v := range p {
			q.size += v.Len
		}
		if q.size >= 0 && q.size <= int64(^uint32(0)) {
			q.o32 = make([]uint32, len(p))
			var at int64
			for i, v := range p {
				q.o32[i] = uint32(at)
				at += v.Len
			}
			return q
		}
		q.size = 0
	case "coarse16":
		q.stride = 16
	case "coarse64":
		q.stride = 64
	}
	step := max(1, q.stride)
	q.o64 = make([]int64, (len(p)+step-1)/step)
	for i, v := range p {
		if i%step == 0 {
			q.o64[i/step] = q.size
		}
		q.size += v.Len
	}
	return q
}
func (q *backlogPieceIndex) find(off int64) (i int, at int64) {
	if q.o32 != nil {
		i = sort.Search(len(q.o32), func(i int) bool { return int64(q.o32[i]) > off }) - 1
		if i >= 0 {
			at = int64(q.o32[i])
		}
		return
	}
	j := sort.Search(len(q.o64), func(i int) bool { return q.o64[i] > off }) - 1
	if j < 0 {
		return -1, 0
	}
	at = q.o64[j]
	if q.stride == 0 {
		return j, at
	}
	i = j * q.stride
	for i+1 < len(q.p) && at+q.p[i].Len <= off {
		at += q.p[i].Len
		i++
	}
	return
}
func TestBacklogPieceOffsetIndex(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	if root == "" {
		t.Fatal("corpus required")
	}
	body, e := os.ReadFile(filepath.Join(root, "acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	entry, e := backlogLabPut(s, "b", "source", body, "text/plain")
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	var source []authPiece
	for _, c := range m.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		source = append(source, authPiece{sum, c.Length})
	}
	if len(source) == 0 {
		t.Fatal("no pieces")
	}
	t.Logf("authentic CDC source bytes=%d pieces=%d", len(body), len(source))
	rng := rand.New(rand.NewPCG(1002, 2001))
	for _, n := range []int{len(source), 4096, 32768, 65536, 131072, 1 << 20} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			pieces := make([]authPiece, n)
			for i := range pieces {
				if n == len(source) {
					pieces[i] = source[i]
				} else {
					pieces[i] = source[rng.IntN(len(source))]
				}
			}
			ref := newPieceSeq(nil, pieces)
			const queries = 200000
			random := make([]int64, queries)
			seq := make([]int64, queries)
			for i := range random {
				random[i] = rng.Int64N(ref.size)
				seq[i] = int64(i) * ref.size / queries
			}
			t.Logf("pieces=%d size=%d", n, ref.size)
			for _, kind := range []string{"stock", "compact32", "coarse16", "coarse64"} {
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				var q *backlogPieceIndex
				if kind == "stock" {
					stock := newPieceSeq(nil, pieces)
					q = &backlogPieceIndex{p: pieces, o64: stock.offs, size: stock.size}
				} else {
					q = backlogBuildPieceIndex(pieces, kind)
				}
				build := time.Since(start)
				runtime.ReadMemStats(&post)
				if q.size != ref.size {
					t.Fatal("size")
				}
				for i, at := range ref.offs {
					for _, off := range []int64{at, at + pieces[i].Len - 1} {
						got, lo := q.find(off)
						if got != i || lo != at {
							t.Fatalf("%s index %d offset %d: %d %d", kind, i, off, got, lo)
						}
					}
				}
				for _, trace := range []struct {
					name string
					off  []int64
				}{{"random", random}, {"sequential", seq}} {
					start = time.Now()
					var h uint64
					for _, off := range trace.off {
						i, at := q.find(off)
						h += uint64(i) ^ uint64(at)
					}
					t.Logf("kind=%s trace=%s build=%v allocation=%d lookup=%v check=%d", kind, trace.name, build, post.TotalAlloc-pre.TotalAlloc, time.Since(start), h)
				}
			}
		})
	}
	// Explicit transition at 4 GiB, including exact boundary and a non-aligned tail.
	for _, total := range []int64{1<<32 - 1, 1 << 32, 1<<32 + 1} {
		p := make([]authPiece, 0, 1<<17+1)
		for total > 0 {
			n := min(total, int64(xdPieceSize))
			p = append(p, authPiece{Len: n})
			total -= n
		}
		ref := newPieceSeq(nil, p)
		for _, kind := range []string{"compact32", "coarse16", "coarse64"} {
			q := backlogBuildPieceIndex(p, kind)
			for i, off := range ref.offs {
				got, at := q.find(off)
				if got != i || at != off {
					t.Fatal("transition lookup")
				}
			}
			t.Logf("transition=%d kind=%s narrow=%v", ref.size, kind, q.o32 != nil)
		}
	}
}
