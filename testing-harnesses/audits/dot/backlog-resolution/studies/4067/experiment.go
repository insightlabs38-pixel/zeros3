package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type file struct {
	Path, SHA string
	Bytes     int
}
type receipt struct{ RawFiles, NormalizedFiles []file }

func main() {
	if len(os.Args) != 3 {
		panic("root manifest")
	}
	b, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var r receipt
	if e = json.Unmarshal(b, &r); e != nil {
		panic(e)
	}
	for _, arm := range []struct {
		name  string
		files []file
	}{{"raw", r.RawFiles}, {"normalized", r.NormalizedFiles}} {
		for _, size := range []int{4096, 16384, 65536, 0} {
			seen := map[[32]byte]int{}
			sum, refs, logical := 0, 0, 0
			for _, f := range arm.files {
				b, e := os.ReadFile(filepath.Join(os.Args[1], f.Path))
				if e != nil {
					panic(e)
				}
				if len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
					panic("source")
				}
				logical += len(b)
				for off := 0; off < len(b); {
					n := size
					if n == 0 {
						n = findCDCBoundary(b[off:])
					}
					n = min(n, len(b)-off)
					if n <= 0 {
						panic("boundary")
					}
					h := sha256.Sum256(b[off : off+n])
					if old, ok := seen[h]; ok {
						if old != n {
							panic("length")
						}
					} else {
						seen[h] = n
						sum += n
					}
					refs++
					off += n
				}
			}
			fmt.Printf("%s chunk=%d logical=%d uniquePayload=%d chunks=%d refs=%d\n", arm.name, size, logical, sum, len(seen), refs)
		}
	}
}
