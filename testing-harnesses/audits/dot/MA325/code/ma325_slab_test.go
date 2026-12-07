package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

type ma325Slab struct {
	bytes []byte
	cuts  []int
	sums  [][32]byte
	first int
}

// Each sealed slab is immutable until the last reader returns it. The next
// slab receives only the unresolved final bytes of the previous slab.
func ma325Slabs(path string, workers, slabSize int) ([]syncLocalChunk, int64, int64, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, 0, 0, e
	}
	defer f.Close()
	capacity := workers + 2
	jobs := make(chan *ma325Slab, capacity)
	ready := make(chan *ma325Slab, capacity)
	free := make([]*ma325Slab, 0, capacity)
	for i := 0; i < capacity; i++ {
		free = append(free, &ma325Slab{bytes: make([]byte, slabSize), cuts: make([]int, 0, 1+slabSize/cdcMinChunkSize), sums: make([][32]byte, 0, 1+slabSize/cdcMinChunkSize)})
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for slab := range jobs {
				prev := 0
				for _, end := range slab.cuts {
					slab.sums = append(slab.sums, sha256.Sum256(slab.bytes[prev:end]))
					prev = end
				}
				ready <- slab
			}
		}()
	}
	var out []syncLocalChunk
	var offset, copied int64
	pending := 0
	reap := func() {
		x := <-ready
		for i := range x.sums {
			out[x.first+i].SHA256 = hex.EncodeToString(x.sums[i][:])
		}
		free = append(free, x)
		pending--
	}
	acquire := func() *ma325Slab {
		if len(free) == 0 {
			reap()
		}
		s := free[len(free)-1]
		free = free[:len(free)-1]
		s.cuts, s.sums = s.cuts[:0], s.sums[:0]
		return s
	}
	s := acquire()
	carry := 0
	var err error
	for {
		n, e := io.ReadFull(f, s.bytes[carry:])
		eof := e == io.EOF || e == io.ErrUnexpectedEOF
		if e != nil && !eof {
			err = e
			break
		}
		end := carry + n
		pos := 0
		s.first = len(out)
		for end-pos >= cdcMaxChunkSize || eof && pos < end {
			b := s.bytes[pos:min(pos+cdcMaxChunkSize, end)]
			used := findCDCBoundary(b, eof)
			pos += used
			s.cuts = append(s.cuts, pos)
			out = append(out, syncLocalChunk{Length: int64(used), Offset: offset})
			offset += int64(used)
		}
		var next *ma325Slab
		if !eof {
			next = acquire()
			carry = copy(next.bytes, s.bytes[pos:end])
			copied += int64(carry)
		}
		if len(s.cuts) > 0 {
			jobs <- s
			pending++
		} else {
			free = append(free, s)
		}
		if eof {
			break
		}
		s = next
	}
	close(jobs)
	for pending > 0 {
		reap()
	}
	wg.Wait()
	if err != nil {
		return nil, 0, copied, err
	}
	return out, offset, copied, nil
}

func TestMA325SmallAndError(t *testing.T) {
	dir := t.TempDir()
	for j, n := range []int{0, 19, cdcMinChunkSize - 1, cdcMinChunkSize, cdcMaxChunkSize, cdcMaxChunkSize + 1, (1 << 20) - 1, 1 << 20, (1 << 20) + 1, 3141117} {
		path := filepath.Join(dir, fmt.Sprint(j))
		b := make([]byte, n)
		for k := range b {
			b[k] = byte(k*87 + k/892)
		}
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
		want, pos, e := scanLocalFileForSync(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{512 << 10, 1 << 20, 2 << 20} {
			got, total, _, e := ma325Slabs(path, 4, size)
			if e != nil || total != pos || !reflect.DeepEqual(got, want) {
				t.Fatal(j, n, size, pos, total, e)
			}
		}
	}
	for _, p := range []string{dir, filepath.Join(dir, "absent")} {
		_, _, e := scanLocalFileForSync(p)
		_, _, _, x := ma325Slabs(p, 2, 1<<20)
		if e == nil || x == nil || e.Error() != x.Error() {
			t.Fatal(p, e, x)
		}
	}
}
