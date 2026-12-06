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
	"runtime"
	"sync"
	"sync/atomic"
)

// scanParallel159 hashes bytes in storage order and transfers private page
// slices to validation workers. Job slabs are returned once, not reused while
// a validator holds them. Neither proof can override the other's precedence.
func scanParallel159(g *nsGen, r io.ReaderAt, body int64, width int) error {
	h := sha256.New()
	br := bufio.NewReaderSize(io.NewSectionReader(r, 0, body), width)
	cursor := int64(0)
	obj, hist := g.tables()
	w := min(runtime.GOMAXPROCS(0), 8)
	type job struct {
		t *nsTable
		i int
		b []byte
	}
	work := make(chan job, 2*w)
	idle := make(chan []byte, 2*w)
	for range 2 * w {
		idle <- nil
	}
	var wg sync.WaitGroup
	var bad atomic.Bool
	errs := make([]error, w)
	totals := make([][2]int, w)
	buckets := make([]map[string]int, w)
	for i := range w {
		buckets[i] = map[string]int{}
		wg.Go(func() {
			var local []byte
			for j := range work {
				if !bad.Load() {
					var e error
					n := 0
					if len(j.b) < 12 || crc32.Checksum(j.b[:len(j.b)-4], castagnoliTable) != binary.LittleEndian.Uint32(j.b[len(j.b)-4:]) {
						e = errNSCorrupt
					} else {
						var next []byte
						if j.i+1 < j.t.pages() {
							next = j.t.firstKey(j.i + 1)
						}
						if e = nsValidatePage(j.b, j.t.firstKey(j.i), next); e == nil {
							n, e = nsCheckRows(j.b, j.t.hist, g.strs, &local, buckets[i])
						}
					}
					totals[i][btoi(j.t.hist)] += n
					if e != nil {
						errs[i] = e
						bad.Store(true)
					}
				}
				if cap(j.b) > 1<<20 {
					j.b = nil
				}
				idle <- j.b
			}
		})
	}
	unread := errors.New("namespace generation: unable to read complete body")
	var scratch []byte
	digest := func(n int64) error {
		if n == 0 {
			return nil
		}
		if n < 0 {
			return errNSCorrupt
		}
		if scratch == nil {
			scratch = make([]byte, 128<<10)
		}
		k, e := io.CopyBuffer(h, io.LimitReader(br, n), scratch)
		cursor += k
		if e != nil || k != n {
			return unread
		}
		return nil
	}
	scope := func() error {
		for _, t := range []*nsTable{obj, hist} {
			for i := range t.pages() {
				if bad.Load() {
					return digest(body - cursor)
				}
				off, n := int64(t.dir.Off[i]), int(t.dir.Len[i])
				if e := digest(off - cursor); e != nil {
					return e
				}
				b := <-idle
				if cap(b) < n {
					b = make([]byte, n)
				}
				b = b[:n]
				if k, e := io.ReadFull(br, b); k != n || e != nil {
					return unread
				}
				cursor += int64(n)
				h.Write(b)
				work <- job{t, i, b}
			}
		}
		return digest(body - cursor)
	}()
	close(work)
	wg.Wait()
	if scope != nil {
		return scope
	}
	var want, got [sha256.Size]byte
	if _, e := r.ReadAt(want[:], body); e != nil || !bytes.Equal(want[:], h.Sum(got[:0])) {
		return errors.New("namespace generation: checksum mismatch")
	}
	if e := errors.Join(errs...); e != nil {
		return e
	}
	var rows [2]int
	count := buckets[0]
	for i := range w {
		rows[0] += totals[i][0]
		rows[1] += totals[i][1]
		if i == 0 {
			continue
		}
		for k, n := range buckets[i] {
			count[k] += n
		}
	}
	if rows[0] != obj.dir.Rows || rows[1] != hist.dir.Rows {
		return errors.New("namespace generation: row counts disagree with the pages")
	}
	for _, b := range g.meta.Buckets {
		if count[b.Name] != b.Count {
			return fmt.Errorf("namespace generation: bucket %q has %d rows, the trailer says %d", b.Name, count[b.Name], b.Count)
		}
		delete(count, b.Name)
	}
	if len(count) != 0 {
		return errors.New("namespace generation: rows for an unknown bucket")
	}
	return nil
}
