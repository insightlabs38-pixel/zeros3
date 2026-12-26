package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeManifestPageAlias1853(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216"
	files := []string{filepath.Join(root, "lr904/tmp/ext4.raw"), filepath.Join(root, "lr912/inputs/sqlite-sparse.raw"), filepath.Join(root, "lr912/inputs/sqlite-dense.raw"), "/tmp/zs-base211/zeros3.go", filepath.Join(root, "ma3434/fixture/curl-8.24.0.tar.gz")}
	const page = int64(65536)
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			body, e := os.ReadFile(path)
			ok(e)
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("fixture"))
			o, e := s.PutObject("fixture", "data", body, "application/octet-stream", nil)
			ok(e)
			man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			n := int((man.TotalLength + page - 1) / page)
			canon := make([]int64, n)
			seen := map[string]int64{}
			var chunk int
			var origin int64
			var alias, nonzero, single int
			for i := range n {
				start, end := int64(i)*page, min(int64(i+1)*page, man.TotalLength)
				at := start
				var k strings.Builder
				parts := 0
				for at < end {
					for chunk < len(man.Chunks) && origin+man.Chunks[chunk].Length <= at {
						origin += man.Chunks[chunk].Length
						chunk++
					}
					if chunk >= len(man.Chunks) {
						t.Fatal("manifest geometry")
					}
					c := man.Chunks[chunk]
					size := min(end-at, origin+c.Length-at)
					fmt.Fprintf(&k, "%s/%d/%d;", c.SHA256, at-origin, size)
					at += size
					parts++
				}
				key := k.String()
				if first, found := seen[key]; found {
					canon[i] = first
					alias++
					if parts == 1 {
						single++
					}
					p := body[start:end]
					q := body[first*page : first*page+end-start]
					if !bytes.Equal(p, q) {
						t.Fatal("manifest proof tuple unequal")
					}
					if len(bytes.Trim(p, "\x00")) != 0 {
						nonzero++
					}
				} else {
					seen[key] = int64(i)
					canon[i] = int64(i)
				}
			}
			t.Logf("native pages=%d manifest_chunks=%d exact_alias=%d single_chunk_alias=%d nonzero_alias=%d", n, len(man.Chunks), alias, single, nonzero)
			traces := [][]int64{make([]int64, n), make([]int64, n), make([]int64, 4*n)}
			for i := range n {
				traces[0][i] = int64(i)
				traces[1][i] = int64(i)
			}
			rnd := rand.New(rand.NewSource(771))
			rnd.Shuffle(n, func(i, j int) { traces[1][i], traces[1][j] = traces[1][j], traces[1][i] })
			for i := range traces[2] {
				traces[2][i] = int64(rnd.Intn(n))
			}
			for shape, trace := range traces {
				for trial := range 3 {
					for arm := range 2 {
						stock := (trial+arm)%2 == 0
						r := s.newAuthObjAt(man)
						v := dwDcore_newPageView(r, man.TotalLength, int(page), 32)
						st := time.Now()
						for _, id := range trace {
							k := id
							if !stock {
								k = canon[id]
							}
							b := v.page(k)
							if v.err != nil {
								t.Fatal(v.err)
							}
							lo, hi := id*page, min((id+1)*page, man.TotalLength)
							if !bytes.Equal(b, body[lo:hi]) {
								t.Fatal("exact page mismatch", id, k)
							}
						}
						elapsed := time.Since(st)
						r.close()
						t.Logf("shape=%d stock=%t trial=%d requests=%d native_logical_reads=%d wall_ns=%d", shape, stock, trial, len(trace), v.Reads, elapsed.Nanoseconds())
					}
				}
			}
			verify, e := s.Verify(true)
			ok(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
		})
	}
}
