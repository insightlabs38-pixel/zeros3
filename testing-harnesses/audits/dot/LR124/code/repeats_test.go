package main

import (
	"bytes"
	"compress/gzip"
	"container/list"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type lr124Seen struct {
	sum [32]byte
	n   int
}

func lr124DuplicateGeometry(t *testing.T, tag string, r io.Reader) {
	t.Helper()
	chunker := newCDCChunker(r)
	defer chunker.release()
	var refs []lr124Seen
	totals := map[[32]byte]int{}
	for {
		b, e := chunker.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		key := sha256.Sum256(b)
		refs = append(refs, lr124Seen{key, len(b)})
		totals[key]++
	}
	adjacent := 0
	for i := 1; i < len(refs); i++ {
		if refs[i] == refs[i-1] {
			adjacent += refs[i].n
		}
	}
	fmt.Printf("LR124ADJACENT %s %d\n", tag, adjacent)
	for _, budget := range []int{256 << 10, 1 << 20, 4 << 20} {
		for _, hint := range []int{0, 32, 128} {
			var q list.List
			owned := map[[32]byte]*list.Element{}
			total, cached, duplicate, once, held, hi := 0, 0, 0, 0, 0, 0
			seen := map[[32]byte]bool{}
			for i, z := range refs {
				total += z.n
				if seen[z.sum] {
					duplicate += z.n
				}
				seen[z.sum] = true
				if e := owned[z.sum]; e != nil {
					q.MoveToFront(e)
					cached += z.n
					continue
				}
				admit := hint == 0
				if hint > 0 && totals[z.sum] > 1 {
					for _, future := range refs[i+1 : min(i+1+hint, len(refs))] {
						if z.sum == future.sum {
							admit = true
							break
						}
					}
				}
				if !admit || z.n > budget {
					continue
				}
				for held+z.n > budget {
					old := q.Back()
					info := old.Value.(lr124Seen)
					delete(owned, info.sum)
					held -= info.n
					q.Remove(old)
				}
				owned[z.sum] = q.PushFront(z)
				held += z.n
				once += z.n
				hi = max(hi, held)
			}
			fmt.Printf("LR124REPEAT %s %d %d %d %d %d %d %d %d %d\n", tag, len(refs), len(totals), budget, hint, total, duplicate, cached, once, hi)
		}
	}
}
func TestLR124ReleaseChunkRepeatGeometry(t *testing.T) {
	root := os.Getenv("LR119_CORPUS")
	for _, file := range []string{"curl-8.13.0.tar.gz", "libarchive-v3.8.1.tgz", "jq-jq-1.8.1.tgz", "lz4-v1.10.0.tgz"} {
		b, e := os.ReadFile(filepath.Join(root, file))
		if e != nil {
			t.Fatal(e)
		}
		lr124DuplicateGeometry(t, file+"-gzip", bytes.NewReader(b))
		z, e := gzip.NewReader(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
		lr124DuplicateGeometry(t, file+"-tar", z)
		z.Close()
	}
	b := make([]byte, 32<<20)
	lr124DuplicateGeometry(t, "sparse-zero", bytes.NewReader(b))
	exe, e := os.Open(os.Getenv("LR124_BINARY"))
	if e != nil {
		t.Fatal(e)
	}
	defer exe.Close()
	lr124DuplicateGeometry(t, "go-compiler-binary", exe)
	if name := os.Getenv("LR124_SPARSE"); name != "" {
		f, e := os.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		lr124DuplicateGeometry(t, "constructed-sparse-release-blob", f)
	}
}
