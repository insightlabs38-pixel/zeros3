package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA325SlabFile(t *testing.T) {
	const size = 32 << 20
	for f := 0; f < 5; f++ {
		path := filepath.Join(t.TempDir(), "file")
		part := make([]byte, 1<<20)
		r := rand.New(rand.NewSource(int64(324 + f)))
		_, _ = r.Read(part)
		switch f {
		case 1:
			c := []byte("native journal storage source sync testing\n")
			part = bytes.Repeat(c, (1<<20)/len(c)+1)[:1<<20]
		case 2, 3:
			name := filepath.Join(runtime.GOROOT(), "bin", "go")
			if f == 3 {
				name = filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go")
			}
			b, e := os.ReadFile(name)
			if e != nil {
				t.Fatal(e)
			}
			part = b
		case 4:
			b, e := os.ReadFile("zeros3.go")
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < len(part); i += 41933 {
				copy(part[i:], b[:13173])
			}
		}
		h, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		for left := size; left > 0; {
			n, e := h.Write(part[:min(left, len(part))])
			if e != nil {
				t.Fatal(e)
			}
			left -= n
		}
		if e = h.Close(); e != nil {
			t.Fatal(e)
		}
		want, n, e := scanLocalFileForSync(path)
		if e != nil || n != size {
			t.Fatal(f, n, e)
		}
		for round := 0; round < 7; round++ {
			for j := 0; j < 6; j++ {
				arm := (j + round) % 6
				var got []syncLocalChunk
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma324CPU()
				at := time.Now()
				var copied int64
				if arm == 0 || arm == 2 {
					got, n, e = scanLocalFileForSync(path)
				} else if arm == 1 {
					got, n, e = ma324Pipeline(path, 4)
					copied = size
				} else if arm == 3 {
					got, n, copied, e = ma325Slabs(path, 2, 512<<10)
				} else if arm == 4 {
					got, n, copied, e = ma325Slabs(path, 4, 1<<20)
				} else {
					got, n, copied, e = ma325Slabs(path, 4, 2<<20)
				}
				wall := time.Since(at).Nanoseconds()
				cpu = ma324CPU() - cpu
				runtime.ReadMemStats(&b)
				if e != nil || n != size || !reflect.DeepEqual(want, got) {
					t.Fatal(f, round, arm, n, e)
				}
				fmt.Printf("MA325 %d %d %d %d %d %d %d %d\n", f, round, arm, wall, cpu, b.TotalAlloc-a.TotalAlloc, len(got), copied)
			}
		}
	}
}
