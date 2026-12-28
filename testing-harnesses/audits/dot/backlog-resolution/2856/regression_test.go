package main

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func scanJournalObserve2856(f io.ReaderAt, start, end int64, seq uint64, keep bool, apply func(journalRecord) error, observe func(journalGroupPos)) (journalScan, journalGroupPos, error, error) {
	pos, err := journalGroupStart(f, start, seq)
	sc := journalScan{Size: end, LastStart: -1}
	if err != nil || pos.end > end {
		return sc, pos, nil, cmp.Or(err, errors.New("journal: grouped range ends before its start"))
	}
	if observe != nil {
		observe(pos)
	}
	var applyErr error
	var group []byte
	r := newSectionReader(f, pos.end, end-pos.end, journalReadBuffer)
	for pos.end < end {
		h, err := r.Peek(journalGroupBegin)
		if err != nil && err != io.EOF {
			return sc, pos, applyErr, err
		}
		if len(h) < journalGroupBegin {
			break
		}
		size, count, ok := journalGroupGeometry(h, pos)
		if !ok || int64(size) > end-pos.end {
			break
		}
		if cap(group) < size {
			group = make([]byte, 0, size)
		}
		group = group[:size]
		if _, err := io.ReadFull(r, group); err != nil {
			return sc, pos, applyErr, err
		}
		next, ok := journalCheckGroup(group, pos, count)
		if !ok {
			if typ, unknown := journalGroupUnknownType(group, pos, count); unknown {
				sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
				sc.Damage = &journalDamage{Offset: pos.end, Size: end, Seq: pos.sequence + 1, Cause: journalCauseBadType,
					Detail:     fmt.Sprintf("journal: sealed group beginning at %d holds unknown record type %d", pos.end, typ),
					CorrectLen: -1, LaterValid: -1, Probe: "complete"}
				return sc, pos, applyErr, nil
			}
			if _, sealed := journalGroupSealed(group, pos, count); sealed {
				// DF73: any other frame a sealed group cannot hold (a frame
				// version or flags this build does not know) was also written
				// whole: refuse it, never cut it as an interrupted group.
				sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
				sc.Damage = &journalDamage{Offset: pos.end, Size: end, Seq: pos.sequence + 1, Cause: "invalid-sealed-group",
					Detail:     fmt.Sprintf("journal: sealed group beginning at %d holds a frame this build cannot read", pos.end),
					CorrectLen: -1, LaterValid: -1, Probe: "complete"}
				return sc, pos, applyErr, nil
			}
			break
		}
		if apply != nil && applyErr == nil {
			journalGroupFrames(group[journalGroupBegin:size-journalGroupFooter], pos.sequence+1, count, func(rec journalRecord) {
				if applyErr == nil {
					if keep {
						rec.payload = bytes.Clone(rec.payload)
					}
					applyErr = apply(rec)
				}
			})
		}
		sc.Frames += count
		sc.LastStart = pos.end
		pos = next
		if observe != nil {
			observe(pos)
		}
	}
	sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
	if pos.end < end {
		sc.Damage, err = journalGroupDamage(f, pos, end)
	}
	return sc, pos, applyErr, err
}

type groupCountRead2856 struct {
	r     io.ReaderAt
	n     int64
	calls int
}

func (c *groupCountRead2856) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(b, off)
	c.n += int64(n)
	c.calls++
	return n, e
}
func TestBacklogNativeGroupedCursorReuse2856(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	t.Setenv("ZEROS3_PUBLICATION", "split")
	home := t.TempDir()
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var old []journalCursor
	for batch := 0; batch < 4; batch++ {
		s, e := OpenStore(home)
		must(e)
		if batch == 0 {
			must(s.CreateBucket("fixture"))
		}
		for i := 0; i < 1024; i++ {
			j := batch*1024 + i
			at := j * 319 % (len(raw) - 1024)
			_, e = s.PutObject("fixture", fmt.Sprintf("%05d", j), raw[at:at+1024], "", nil)
			must(e)
		}
		must(s.Close())
		c, e := readJournalCursor(home, nil)
		must(e)
		old = append(old, c)
	}
	// Public ordinary native exact older cursor validation remains the control.
	for i := 0; i < 3; i++ {
		c, e := readJournalCursor(home, &old[i])
		must(e)
		if c != old[3] {
			t.Fatal("native current cursor differs")
		}
	}
	s, e := OpenStoreShared(home)
	must(e)
	defer s.Close()
	if s.journal.group == nil {
		t.Fatal("actual grouped journal not exercised")
	}
	end := s.journal.group.end
	at := time.Now()
	for i := 0; i < 3; i++ {
		p := old[i]
		for repeat := 0; repeat < 3; repeat++ {
			c := &groupCountRead2856{r: s.journal.f}
			begin := time.Now()
			sc, pos, ae, e := scanJournalGroups(c, 0, end, 0, false, nil)
			must(e)
			must(ae)
			if sc.Damage != nil || pos != *s.journal.group {
				t.Fatal("actual full chain")
			}
			sub, prior, ae, e := scanJournalGroups(c, 0, p.Offset, 0, false, nil)
			must(e)
			must(ae)
			if sub.Damage != nil || prior.end != p.Offset || prior.number != p.Group || prior.sequence != p.Sequence || hex.EncodeToString(prior.digest[:]) != p.Digest {
				t.Fatal("actual historical proof")
			}
			stockNS := time.Since(begin)
			stockBytes, stockCalls := c.n, c.calls
			c = &groupCountRead2856{r: s.journal.f}
			begin = time.Now()
			var found *journalGroupPos
			sc, pos, ae, e = scanJournalObserve2856(c, 0, end, 0, false, nil, func(q journalGroupPos) {
				if q.end == p.Offset {
					v := q
					found = &v
				}
			})
			must(e)
			must(ae)
			if sc.Damage != nil || pos != *s.journal.group || found == nil || *found != prior {
				t.Fatal("exact shared full-scan boundary proof")
			}
			t.Logf("actual J2 prior group=%d seq=%d rep=%d full+prefix bytes=%d calls=%d wall=%s observed full bytes=%d calls=%d wall=%s", p.Group, p.Sequence, repeat, stockBytes, stockCalls, stockNS, c.n, c.calls, time.Since(begin))
		}
	}
	var wrong bool
	_, _, ae, e := scanJournalObserve2856(s.journal.f, 0, end, 0, false, nil, func(q journalGroupPos) { wrong = wrong || q.end == old[1].Offset+1 })
	must(e)
	must(ae)
	if wrong {
		t.Fatal("non-boundary observation")
	}
	// A scan that starts after the cursor cannot grant a reused proof.
	var absent bool
	_, _, ae, e = scanJournalObserve2856(s.journal.f, old[2].Offset, end, old[2].Sequence, false, nil, func(q journalGroupPos) { absent = absent || q.end == old[0].Offset })
	must(e)
	must(ae)
	if absent {
		t.Fatal("unexpected proof before scan start")
	}
	t.Logf("actual native grouped total groups=%d seq=%d elapsed=%s", old[3].Group, old[3].Sequence, time.Since(at))
}
