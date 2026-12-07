package main

import (
	"bytes"
	"cmp"
	"io"
	"runtime"
	"slices"
	"sync"
)

func ma413Original(c *repCall, off, n int64, w io.Writer) error {
	segs, err := zipParse(c)
	if err != nil {
		return err
	}
	nt := len(c.Rep.Members) - 1
	body, err := c.bodyAt(&c.Rep.Members[nt])
	if err != nil {
		return err
	}
	end := off + n
	i, _ := slices.BinarySearchFunc(segs, off, func(s zipSeg, x int64) int { return cmp.Compare(s.out+s.outLen, x+1) })
	j, _ := slices.BinarySearchFunc(segs, end, func(s zipSeg, x int64) int { return cmp.Compare(s.out, x) })
	if err := c.decodeWork().step(int64(j - i)); err != nil {
		return err
	}
	// entries read their small slices in stream order: one read-ahead window instead of a body read each
	var plain io.ReaderAt = body
	if j > i {
		last := &segs[j-1]
		plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays
	}
	clip := func(k int, w io.Writer) error {
		s := &segs[k]
		return zipWrite(s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)
	if j-i < 8 || workers < 2 {
		for k := i; k < j; k++ {
			if err := clip(k, w); err != nil {
				return err
			}
		}
		return nil
	}
	// several entries: replayed concurrently in bounded batches, written in order
	for lo := i; lo < j; {
		hi, batch := lo, int64(0)
		for hi < j && (hi == lo || batch+segs[hi].plainLen < zipAheadBytes && hi-lo < 256) {
			batch += segs[hi].plainLen
			hi++
		}
		if za, ok := plain.(*zipAhead); ok && batch > 0 && segs[lo].plain < za.size {
			var one [1]byte
			za.ReadAt(one[:], segs[lo].plain) // load the batch's span before its workers start
		}
		outs, errs := make([][]byte, hi-lo), make([]error, hi-lo)
		var wg sync.WaitGroup
		sem := make(chan struct{}, workers)
		for k := lo; k < hi; k++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(k int) {
				defer func() { <-sem; wg.Done() }()
				var b bytes.Buffer
				errs[k-lo] = clip(k, &b)
				outs[k-lo] = b.Bytes()
			}(k)
		}
		wg.Wait()
		for k := range outs {
			if errs[k] != nil {
				return errs[k]
			}
			if _, err := w.Write(outs[k]); err != nil {
				return err
			}
		}
		lo = hi
	}
	return nil
}
