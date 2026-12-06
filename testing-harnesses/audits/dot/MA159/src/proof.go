package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

type reads159 struct {
	r        io.ReaderAt
	n, calls int64
}

func (r *reads159) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.calls++
	r.n += int64(n)
	return n, e
}

// No retained view into the scanner buffer escapes this routine.
func scanGeneration159(g *nsGen, r io.ReaderAt, body int64, buffer int) error {
	h := sha256.New()
	cursor := int64(0)
	obj, hist := g.tables()
	var rows [2]int
	buckets := map[string]int{}
	var rowWork, pageWork []byte
	var structure error
	var stream io.Reader
	section := io.NewSectionReader(r, 0, body)
	var br *bufio.Reader
	if buffer > 0 {
		br = bufio.NewReaderSize(section, buffer)
		stream = br
	} else {
		stream = section
	}
	unread := func() error { return errors.New("namespace generation: unable to read complete body") }
	var scratch []byte
	skip := func(n int64) error {
		if n < 0 {
			return errNSCorrupt
		}
		if n == 0 {
			return nil
		}
		if scratch == nil {
			scratch = make([]byte, 128<<10)
		}
		got, e := io.CopyBuffer(h, io.LimitReader(stream, n), scratch)
		cursor += got
		if e != nil || got != n {
			return unread()
		}
		return nil
	}
	for _, t := range []*nsTable{obj, hist} {
		for i := range t.pages() {
			if structure != nil {
				break
			}
			off, size := int64(t.dir.Off[i]), int(t.dir.Len[i])
			if err := skip(off - cursor); err != nil {
				return err
			}
			var b []byte
			if br != nil && size <= br.Size() {
				var e error
				b, e = br.Peek(size)
				if e != nil {
					return unread()
				}
			} else {
				if cap(pageWork) < size {
					pageWork = make([]byte, size)
				}
				b = pageWork[:size]
				if n, e := io.ReadFull(stream, b); e != nil || n != size {
					return unread()
				}
			}
			h.Write(b)
			if len(b) < 12 || crc32.Checksum(b[:len(b)-4], castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
				structure = errNSCorrupt
			} else {
				var next []byte
				if i+1 < t.pages() {
					next = t.firstKey(i + 1)
				}
				if e := nsValidatePage(b, t.firstKey(i), next); e != nil {
					structure = e
				} else {
					var n int
					n, structure = nsCheckRows(b, t.hist, g.strs, &rowWork, buckets)
					rows[btoi(t.hist)] += n
				}
			}
			if br != nil && size <= br.Size() {
				if n, e := br.Discard(size); n != size || e != nil {
					return unread()
				}
			}
			cursor += int64(size)
		}
	}
	if e := skip(body - cursor); e != nil {
		return e
	}
	var want, got [sha256.Size]byte
	if _, err := r.ReadAt(want[:], body); err != nil || !bytes.Equal(want[:], h.Sum(got[:0])) {
		return errors.New("namespace generation: checksum mismatch")
	}
	if structure != nil {
		return structure
	}
	if rows[0] != obj.dir.Rows || rows[1] != hist.dir.Rows {
		return errors.New("namespace generation: row counts disagree with the pages")
	}
	for _, b := range g.meta.Buckets {
		if buckets[b.Name] != b.Count {
			return fmt.Errorf("namespace generation: bucket %q has %d rows, the trailer says %d", b.Name, buckets[b.Name], b.Count)
		}
		delete(buckets, b.Name)
	}
	if len(buckets) != 0 {
		return errors.New("namespace generation: rows for an unknown bucket")
	}
	return nil
}
