//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func lr679Coarsen(t *testing.T, dir, id string, group int) {
	t.Helper()
	j := filepath.Join(dir, "journal")
	old, e := loadSealState(j, id)
	if e != nil || old == nil || len(old.segs) != 32 || group < 2 || 32%group != 0 {
		t.Fatal("pinned scratch grouping", e)
	}
	d := *old.desc
	d.Generation++
	d.Segs = nil
	for first := 0; first < len(old.segs); first += group {
		part := old.segs[first : first+group]
		a, b := part[0].meta, part[len(part)-1].meta
		m := sealSegMeta{Start: a.Start, End: b.End, FirstSeq: a.FirstSeq, LastSeq: b.LastSeq}
		buf := make([]byte, sealSegHeaderSize)
		var index []sealIndexEntry
		for _, seg := range part {
			f, e := os.Open(seg.path)
			if e != nil {
				t.Fatal(e)
			}
			for _, bin := range seg.idx {
				at := len(buf)
				buf = append(buf, make([]byte, bin.compLen)...)
				if _, e = f.ReadAt(buf[at:], bin.compOff); e != nil {
					f.Close()
					t.Fatal(e)
				}
				bin.compOff = int64(at)
				index = append(index, bin)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
		}
		copy(buf, sealSegHeader(d.Store, m, len(index)))
		for _, v := range index {
			buf = append(buf, v.encode()...)
		}
		guard := sha256.Sum256(buf)
		buf = append(buf, guard[:]...)
		m.Size, m.SHA = int64(len(buf)), sha256.Sum256(buf)
		p := filepath.Join(j, journalHistoryDir, m.name())
		f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(buf); e != nil {
			f.Close()
			t.Fatal(e)
		}
		if e = f.Sync(); e != nil {
			f.Close()
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
		d.Segs = append(d.Segs, m)
	}
	if e = writeFileDurable(filepath.Join(dir, "tmp"), filepath.Join(j, journalSealDesc), d.encode()); e != nil {
		t.Fatal(e)
	}
	checked, e := loadSealState(j, id)
	if e != nil || checked == nil || len(checked.segs) != 32/group {
		t.Fatal("stock verifier accepts coarsened image", e)
	}
	for _, s := range old.segs {
		if e = os.Remove(s.path); e != nil {
			t.Fatal(e)
		}
	}
	if e = syncDir(filepath.Join(j, journalHistoryDir)); e != nil {
		t.Fatal(e)
	}
}

func TestLR679BoundedSealCoalescing(t *testing.T) {
	splitJournalWriter(t)
	l := newAuthLab(t)
	payload := bytes.Repeat([]byte("fixed exact payload across history\n"), 150)
	var prior []journalCursor
	for i := 0; i < 32; i++ {
		for j := 0; j < 32; j++ {
			l.put(fmt.Sprintf("records/%02d/%02d", i, j), payload)
		}
		if e := l.s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		if rep := df40Seal(t, l.s); rep.NewSegments != 1 {
			t.Fatal("one native small segment", rep)
		}
		if i == 7 || i == 11 || i == 17 || i == 24 || i == 30 {
			cur, e := readJournalCursorJ1(l.s, nil)
			if e != nil {
				t.Fatal(e)
			}
			prior = append(prior, cur)
		}
	}
	id := l.s.formatSnapshot().StoreID
	l.close()
	baseline, e := OpenStoreShared(l.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer baseline.Close()
	logical := df40Raw(t, baseline)
	raw, phys, n := lr678HistorySpace(t, l.dir)
	t.Logf("LR679 space group=1 bytes=%d physical=%d segments=%d", raw, phys, n)
	for _, group := range []int{2, 4, 8, 32} {
		t.Run(fmt.Sprint(group), func(t *testing.T) {
			dir := t.TempDir()
			if e := os.CopyFS(dir, os.DirFS(l.dir)); e != nil {
				t.Fatal(e)
			}
			lr679Coarsen(t, dir, id, group)
			s, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if got := df40Raw(t, s); !bytes.Equal(got, logical) {
				t.Fatal("byte exact logical journal")
			}
			verified, e := s.Verify(true)
			if e != nil || !verified.OK() {
				t.Fatal("stock deep verification", verified, e)
			}
			for _, k := range []string{"records/00/00", "records/15/01", "records/31/31"} {
				_, b, e := s.GetObject("b", k)
				if e != nil || !bytes.Equal(b, payload) {
					t.Fatal("sampled surviving bytes", e)
				}
			}
			raw, phys, n := lr678HistorySpace(t, dir)
			t.Logf("LR679 space group=%d bytes=%d physical=%d segments=%d", group, raw, phys, n)
			for idx, older := range prior {
				want, e := readJournalCursorJ1(baseline, &older)
				if e != nil {
					t.Fatal(e)
				}
				for rep := 0; rep < 7; rep++ {
					for arm := 0; arm < 2; arm++ {
						mode := (rep + arm) % 2
						selected := []*Store{baseline, s}[mode]
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						for range 7 {
							cur, e := readJournalCursorJ1(selected, &older)
							if e != nil || cur != want {
								t.Fatal("exact older cursor remained replayable", idx, e)
							}
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						t.Logf("LR679 cursor group=%d anchor=%d mode=%d rep=%d checks=7 alloc=%d wall=%d", group, idx, mode, rep, b.TotalAlloc-a.TotalAlloc, ns)
					}
				}
			}
		})
	}
}
