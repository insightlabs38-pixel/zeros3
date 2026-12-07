package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func hashSparse169(f *os.File, size int64, scratch []byte, mode int) (sum [32]byte, consumed, calls int64, err error) {
	h := sha256.New()
	if mode < 2 {
		r := io.LimitReader(f, size+1)
		if mode == 0 {
			consumed, err = io.Copy(h, r)
		} else {
			consumed, err = io.CopyBuffer(h, r, scratch)
		}
		if err != nil {
			return sum, consumed, 0, err
		}
		if consumed != size {
			return sum, consumed, 0, fmt.Errorf("length: %d not %d", consumed, size)
		}
		h.Sum(sum[:0])
		return sum, consumed, 0, nil
	}
	off := int64(0)
	for off < size {
		if mode == 4 && calls >= 64 && off-consumed < calls*(32<<10) {
			// Keep all hash input in order; only switch how remaining bytes are read.
			for j := off; j < size; {
				n := int(min(size-j, int64(len(scratch))))
				got, e := f.ReadAt(scratch[:n], j)
				if got != n || (e != nil && e != io.EOF) {
					return sum, consumed, calls, fmt.Errorf("short dense fallback at %d: %d/%d (%v)", j, got, n, e)
				}
				h.Write(scratch[:n])
				j += int64(n)
				consumed += int64(n)
			}
			break
		}

		d, e := f.Seek(off, seekData)
		calls++
		end := size
		if errors.Is(e, syscall.ENXIO) {
			d = size
		} else if e != nil {
			d = off
		} else {
			end, e = f.Seek(d, seekHole)
			calls++
			if e != nil || end > size {
				end = size
			}
		}
		if d < off {
			return sum, consumed, calls, fmt.Errorf("nonmonotonic data extent")
		}
		d = min(d, size)
		if d > off {
			for rem := d - off; rem > 0; {
				n := int(min(rem, int64(len(zeroPage))))
				h.Write(zeroPage[:n])
				rem -= int64(n)
			}
		}
		for j := d; j < end; {
			n := int(min(end-j, int64(len(scratch))))
			got, e := f.ReadAt(scratch[:n], j)
			if got != n || (e != nil && e != io.EOF) {
				return sum, consumed, calls, fmt.Errorf("short read at %d: %d/%d (%v)", j, got, n, e)
			}
			h.Write(scratch[:n])
			j += int64(n)
			consumed += int64(n)
		}
		if end <= off {
			return sum, consumed, calls, fmt.Errorf("nonmonotonic hole boundary")
		}
		off = end
	}
	var one [1]byte
	if n, e := f.ReadAt(one[:], size); n != 0 || e != io.EOF {
		return sum, consumed, calls, fmt.Errorf("eof mismatch %d %v", n, e)
	}
	fi, err := f.Stat()
	if err != nil {
		return sum, consumed, calls, err
	}
	if fi.Size() != size {
		return sum, consumed, calls, fmt.Errorf("size changed during stream")
	}
	h.Sum(sum[:0])
	return sum, consumed, calls, nil
}

func TestLR169ExtentBudget(t *testing.T) {
	rnd := rand.New(rand.NewPCG(287, 34))
	var block [4096]byte
	for i := range block {
		block[i] = byte(rnd.Uint32())
	}
	for _, size := range []int64{8 << 20, 64 << 20} {
		for shape := 0; shape < 7; shape++ {
			p := filepath.Join(t.TempDir(), "regular")
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Truncate(size); e != nil {
				t.Fatal(e)
			}
			for i := int64(0); i < size; i += int64(len(block)) {
				selected := shape == 0 || shape == 1 && (i/4096)%2 == 1 || shape == 2 && (i/4096)%79 == 33 || shape == 3 && (i == 0 || i+4096 == size)
				if shape == 5 {
					selected = (i < size/2 && (i/4096)%2 == 1) || i == size-4096
				}
				if shape == 6 {
					selected = (i >= size/2 && (i/4096)%2 == 1) || i == 0
				}
				if selected {
					if _, e = f.WriteAt(block[:], i); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = f.Sync(); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			scratch := make([]byte, 1<<20)
			run := func(m int) ([32]byte, int64, int64) {
				r, e := os.Open(p)
				if e != nil {
					t.Fatal(e)
				}
				h, b, c, e := hashSparse169(r, size, scratch, m)
				closeErr := r.Close()
				if e != nil || closeErr != nil {
					t.Fatal(m, e, closeErr)
				}
				return h, b, c
			}
			want, _, _ := run(0)
			for r := range 7 {
				for q := range 5 {
					a := (q + r) % 5
					m := a
					if m == 3 {
						m = 0
					}
					start := time.Now()
					var in, queries int64
					reps := max(2, min(200, int((80<<20)/size)))
					for range reps {
						got, b, c := run(m)
						if got != want {
							t.Fatal(size, shape, r, a)
						}
						in += b
						queries += c
					}
					fmt.Printf("LR169 %d %d %d %d %d %d %d %d %d\n", size, shape, r, a, reps, allocatedBytes(p), in, queries, time.Since(start).Nanoseconds())
				}
			}
		}
	}
}
