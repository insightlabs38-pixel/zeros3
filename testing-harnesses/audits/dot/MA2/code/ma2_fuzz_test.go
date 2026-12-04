package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"testing"
)

func FuzzMA2ScanDifferential(f *testing.F) {
	const num = 143
	image := ma2Image(num, 1, false)
	for _, seed := range [][]byte{
		{}, {8, 0, 0}, {1, 1, 1, 3, 1, 0}, {0, 0, 255, 0, 0, 1}, {0, 52, 53, 75, 8, 2},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, edits []byte) {
		if len(edits) > 80 {
			return
		}
		b := bytes.Clone(image)
		for i := 0; i+2 < len(edits); i += 3 {
			p := (int(edits[i])<<8 | int(edits[i+1])) % len(b)
			b[p] ^= edits[i+2]
		}
		buffer := 52
		cut := int64(len(b))
		var visitorErr uint64 = ^uint64(0)
		if len(edits) > 4 {
			buffer = 16 + int(edits[0])*7
			cut = int64((int(edits[1])<<8 | int(edits[2])) % len(b))
			visitorErr = uint64(edits[3]) % uint64(num+2)
		}
		off := int64(packHeaderSize + num*(packRecordHeaderSize+1))
		end := int64(len(b) - packFooterSize)
		var r io.ReaderAt = bytes.NewReader(b)
		if cut >= off && cut < end {
			r = ma2Cut{b, off, cut, end, io.EOF}
		}
		type out struct {
			sum, digest   [32]byte
			starts, calls uint64
			err           string
		}
		run := func(fn func(io.ReaderAt, int64, *bufio.Reader, func(uint64), func(uint64, *packEntry) error) ([32]byte, error)) out {
			var o out
			h := sha256.New()
			var rec [packIndexEntrySize]byte
			sum, err := fn(r, int64(len(b)), bufio.NewReaderSize(nil, buffer), func(n uint64) { o.starts = n + 1 }, func(i uint64, e *packEntry) error {
				o.calls++
				putPackIndexEntry(rec[:], *e)
				h.Write(rec[:])
				if visitorErr == i {
					return errors.New("fuzz visit error")
				}
				return nil
			})
			o.sum = sum
			h.Sum(o.digest[:0])
			if err != nil {
				o.err = fmt.Sprint(err)
			}
			return o
		}
		want, got := run(ma2OriginalScan), run(scanPackLayout)
		if got != want {
			t.Fatalf("got=%+v want=%+v", got, want)
		}
	})
}
