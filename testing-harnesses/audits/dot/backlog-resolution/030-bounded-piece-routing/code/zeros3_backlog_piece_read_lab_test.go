//go:build backloglab

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogNativeWidePieceRead(t *testing.T) {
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
	var real []authPiece
	known := map[[32]byte][]byte{}
	at := 0
	for _, c := range m.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		real = append(real, authPiece{sum, c.Length})
		known[sum] = body[at : at+int(c.Length)]
		at += int(c.Length)
	}
	fixed := os.Getenv("ZEROS3_BACKLOG_FIXED_PIECES") == "1"
	var tail authPiece
	if fixed {
		real = nil
		known = map[[32]byte][]byte{}
		for i := range 60 {
			v := body[i*xdPieceSize : (i+1)*xdPieceSize]
			sum, e := s.casWrite(v)
			if e != nil {
				t.Fatal(e)
			}
			real = append(real, authPiece{sum, int64(len(v))})
			known[sum] = v
		}
		v := body[len(body)-777:]
		sum, e := s.casWrite(v)
		if e != nil {
			t.Fatal(e)
		}
		known[sum] = v
		tail = authPiece{sum, int64(len(v))}
	}

	for _, n := range []int{4096, 32768, 131072, 1 << 20} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			r := rand.New(rand.NewPCG(102, 208))
			ps := make([]authPiece, n)
			offs := make([]int64, n)
			var size int64
			for i := range ps {
				ps[i] = real[r.IntN(len(real))]
				if fixed && i == n-1 {
					ps[i] = tail
				}
				offs[i] = size
				size += ps[i].Len
			}
			const queries = 2000
			offsQ := make([]int64, queries)
			want := make([][]byte, queries)
			for _, shape := range []string{"random", "clustered"} {
				for i := range offsQ {
					if shape == "random" {
						offsQ[i] = r.Int64N(size - 4096)
					} else {
						offsQ[i] = size/2 + int64(i)*4096
					}
					if i%5 == 0 {
						v := r.IntN(n - 1)
						offsQ[i] = min(offs[v]+ps[v].Len-2048, size-4096)
					}
					o := offsQ[i]
					j := sort.Search(n, func(i int) bool { return offs[i] > o }) - 1
					want[i] = make([]byte, 4096)
					k := 0
					for k < 4096 {
						z := known[ps[j].SHA]
						lo := o - offs[j]
						c := copy(want[i][k:], z[lo:])
						k += c
						o += int64(c)
						j++
					}
				}
				c := s.newAuthCtx()
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				q := newPieceSeq(c, ps)
				build := time.Since(start)
				runtime.ReadMemStats(&post)
				if q.size != size {
					t.Fatal("size")
				}
				buildB := post.TotalAlloc - pre.TotalAlloc
				out := make([]byte, 4096)
				h := sha256.New()
				start = time.Now()
				for i, off := range offsQ {
					if i%100 == 0 {
						c.prefetch = true
						c.prefetchPieces(q, off, 4096)
					}
					cnt, e := q.ReadAt(out, off)
					if e != nil || cnt != len(out) || !bytes.Equal(out, want[i]) {
						t.Fatalf("read %d: %d %v", i, cnt, e)
					}
					h.Write(out)
				}
				c.close()
				t.Logf("pieces=%d shape=%s size=%d build=%v build-alloc=%d lookup-slots=%d read=%v digest=%x", n, shape, size, build, buildB, len(q.offs), time.Since(start), h.Sum(nil))
			}
		})
	}
}
