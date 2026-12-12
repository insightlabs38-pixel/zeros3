package main

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"sync/atomic"
	"testing"
)

func TestMA2113SealedJ1Exact(t *testing.T) {
	splitJournalWriter(t)
	oldNS, oldCursor := nsHashBlock, journalCursorBlock
	t.Cleanup(func() { nsHashBlock, journalCursorBlock = oldNS, oldCursor })
	for _, block := range []int64{4 << 10, 16 << 20} {
		t.Run(fmt.Sprint(block), func(t *testing.T) {
			nsHashBlock, journalCursorBlock = block, block
			l := newAuthLab(t)
			put := func(start, stop int) {
				for i := start; i < stop; i++ {
					l.put(fmt.Sprintf("k%03d", i%40), []byte(fmt.Sprintf("journal-payload-%d", i)))
				}
			}
			put(0, 120)
			prior, e := readJournalCursorJ1(l.s, nil)
			if e != nil || prior.Format != "j1" {
				t.Fatal("exact predecessor cursor", e)
			}
			put(120, 204)
			if e = l.s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			df40Seal(t, l.s)
			if l.s.journal.log.sealedEnd() == 0 {
				t.Fatal("test did not use sealed journal history")
			}
			put(204, 221)
			l.close()
			l.open()
			want, e := readJournalCursorJ1(l.s, &prior)
			if e != nil || want.Offset <= prior.Offset || want.Sequence <= prior.Sequence || want.Epoch != prior.Epoch {
				t.Fatal("exact recovered lineage", e)
			}
			for i := 0; i < 6; i++ {
				got, e := readJournalCursorJ1(l.s, &prior)
				if e != nil || want != got {
					t.Fatal("cursor changed", e, got, want)
				}
			}
			log := l.s.journal.log
			aligned := (want.Offset / block) * block
			stock, e := journalBlockHashesN(log, want.Offset, block, nil, 0)
			if e != nil {
				t.Fatal(e)
			}
			if aligned > 0 {
				n := int(aligned / block)
				full := stock[:n]
				count := &ma2113Counter{source: log}
				hashed, e := journalBlockHashesN(count, aligned, block, full, aligned)
				if e != nil || count.bytes.Load() != 0 || !slices.Equal(full, hashed) {
					t.Fatal("verified prefix read bytes", count.bytes.Load(), e)
				}
				candidate, e := journalBlockHashesN(count, want.Offset, block, full, aligned)
				if e != nil || !slices.Equal(stock, candidate) || count.bytes.Load() != want.Offset-aligned {
					t.Fatal("exact remaining hash bytes", count.bytes.Load(), e)
				}
			}
			l.verifyOK("sealed cursor lineage replay")
			for key, payload := range l.want {
				if got := l.read(key, byteRange{0, int64(len(payload)) - 1}); !bytes.Equal(got, payload) {
					t.Fatal("unexpected reopened object", key)
				}
			}
		})
	}
}

type ma2113Counter struct {
	source io.ReaderAt
	bytes  atomic.Int64
}

func (c *ma2113Counter) ReadAt(b []byte, p int64) (int, error) {
	n, e := c.source.ReadAt(b, p)
	c.bytes.Add(int64(n))
	return n, e
}
