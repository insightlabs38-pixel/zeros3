//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLR682ReframeOrdinarySealFloor(t *testing.T) {
	splitJournalWriter(t)
	sources, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "nginx-*.tar.gz"))
	if e != nil || len(sources) != 4 {
		t.Fatal("official nginx release corpus")
	}
	files := lr651Tar(t, sources[3])
	var names []string
	for n, b := range files {
		if len(b) >= 64 && len(n) < 190 {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	if len(names) < 12 {
		t.Fatal("varied source fixtures", len(names))
	}
	l := newAuthLab(t)
	var saved []journalCursor
	var selected string
	var seed [16]byte
	for wave := 0; wave < 4; wave++ {
		start, _ := l.s.journalEnd()
		for i := 0; ; i++ {
			n := names[(137*wave+i)%len(names)]
			data := files[n]
			var suffix []byte
			binary.LittleEndian.PutUint64(seed[:8], uint64(wave*10000+i))
			for k := 0; k < 12; k++ {
				binary.LittleEndian.PutUint64(seed[8:], uint64(k))
				h := sha256.Sum256(seed[:])
				suffix = append(suffix, h[:]...)
			}
			key := n + "/" + hex.EncodeToString(suffix)
			l.put(key, data[:min(len(data), 4<<10)])
			selected = key
			tail, _ := l.s.journalEnd()
			if tail-start >= sealMinBytes+(64<<10) {
				break
			}
			if i > 2600 {
				t.Fatal("normal floor not reached")
			}
		}
		if e = l.s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		rep, e := l.s.maintainJournalSeal(sealMinBytes)
		if e != nil || rep.NewSegments != 1 {
			t.Fatal("actual normal-floor segment", rep, e)
		}
		if wave < 3 {
			cursor, e := readJournalCursorJ1(l.s, nil)
			if e != nil {
				t.Fatal(e)
			}
			saved = append(saved, cursor)
		}
	}
	l.close()
	dir := t.TempDir()
	if e = os.CopyFS(dir, os.DirFS(l.dir)); e != nil {
		t.Fatal(e)
	}
	a, b, c := lr678HistorySpace(t, l.dir)
	lr680Reframe(t, dir, 256<<10)
	x, y, z := lr678HistorySpace(t, dir)
	t.Logf("LR682 space before=%d after=%d physical_before=%d physical_after=%d segments_before=%d segments_after=%d", a, x, b, y, c, z)
	var before []byte
	for mode, root := range []string{l.dir, dir} {
		s, e := OpenStoreShared(root)
		if e != nil {
			t.Fatal(e)
		}
		raw := df40Raw(t, s)
		if mode == 0 {
			before = raw
		} else if !bytes.Equal(raw, before) {
			s.Close()
			t.Fatal("exact journal body")
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			s.Close()
			t.Fatal("stock deep verify", e)
		}
		_, b, e := s.GetObject("b", selected)
		if e != nil || !bytes.Equal(b, l.want[selected]) {
			s.Close()
			t.Fatal("same exact current object", e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
	for at, p := range saved {
		want, e := readJournalCursor(l.dir, &p)
		if e != nil {
			t.Fatal(e)
		}
		for rep := 0; rep < 7; rep++ {
			for arm := 0; arm < 2; arm++ {
				mode := (rep + arm) % 2
				root := []string{l.dir, dir}[mode]
				start := time.Now()
				for range 4 {
					c, e := readJournalCursor(root, &p)
					if e != nil || c != want {
						t.Fatal("same cursor digest after fresh open", e, c, want)
					}
				}
				t.Logf("LR682 row anchor=%d rep=%d mode=%d opens=4 wall=%d", at, rep, mode, time.Since(start).Nanoseconds())
			}
		}
	}
}
