package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA2112SealedJ1Cursor(t *testing.T) {
	splitJournalWriter(t)
	defer ma2109Mode.Store(0)
	oldNS, oldCursor := nsHashBlock, journalCursorBlock
	t.Cleanup(func() { nsHashBlock, journalCursorBlock = oldNS, oldCursor })
	for _, block := range []int64{4 << 10, 16 << 20} {
		t.Run(fmt.Sprint(block), func(t *testing.T) {
			nsHashBlock, journalCursorBlock = block, block
			mode := int32(0)
			ma2109Mode.Store(mode)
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
			if block == 4096 && os.Getenv("MA2112_SKIP_MEASURE_4K") == "1" {
				for _, m := range []int32{0, 3} {
					ma2109Mode.Store(m)
					got, e := readJournalCursorJ1(l.s, &prior)
					if e != nil || want != got {
						t.Fatal("recovered small-block cursor", e, got, want)
					}
				}
			} else {
				for rep := 0; rep < 7; rep++ {
					for arm := 0; arm < 2; arm++ {
						m := int32(3 * ((rep + arm) % 2))
						ma2109Mode.Store(m)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for range 30 {
							got, e := readJournalCursorJ1(l.s, &prior)
							if e != nil || want != got {
								t.Fatal("cursor changed", m, e, got, want)
							}
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						t.Logf("MA2112 row block=%d rep=%d mode=%d journal=%d sealed=%d checks=30 alloc=%d wall=%d", block, rep, m, want.Offset, l.s.journal.log.sealedEnd(), b.TotalAlloc-a.TotalAlloc, ns)
					}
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
