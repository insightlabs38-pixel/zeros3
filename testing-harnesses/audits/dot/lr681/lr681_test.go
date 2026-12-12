//go:build linux

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLR681ReframeReleaseHistory(t *testing.T) {
	splitJournalWriter(t)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "zstd-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("official zstd holdout")
	}
	content := make(map[string][]byte)
	for _, p := range paths {
		for name, body := range lr651Tar(t, p) {
			content[filepath.Base(p)+"/"+name] = body
		}
	}
	var names []string
	for name, data := range content {
		if len(data) >= 64 {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	if len(names) < 128 {
		t.Fatal("enough distinct source entries", len(names))
	}
	l := newAuthLab(t)
	var anchors []journalCursor
	var sampleKey string
	for wave := 0; wave < 32; wave++ {
		for i := 0; i < 32; i++ {
			name := names[(wave*32+i)%len(names)]
			data := content[name]
			key := fmt.Sprintf("history/%02d/%02d/%s", wave, i, name)
			l.put(key, data[:min(len(data), 8<<10)])
			if i == 12 && wave == 16 {
				sampleKey = key
			}
		}
		if e = l.s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		if rep := df40Seal(t, l.s); rep.NewSegments != 1 {
			t.Fatal("one exact native slice per explicit seal", rep)
		}
		if wave == 7 || wave == 18 || wave == 29 {
			c, e := readJournalCursorJ1(l.s, nil)
			if e != nil {
				t.Fatal(e)
			}
			anchors = append(anchors, c)
		}
	}
	id := l.s.formatSnapshot().StoreID
	l.close()
	stock, e := OpenStoreShared(l.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer stock.Close()
	snap := df40Raw(t, stock)
	raw, phys, n := lr678HistorySpace(t, l.dir)
	t.Logf("LR681 space class=stock bytes=%d physical=%d segments=%d", raw, phys, n)
	for _, opt := range []struct {
		class string
		size  int64
	}{{"pair-copy", 0}, {"reframe-16k", 16 << 10}, {"reframe-256k", 256 << 10}} {
		t.Run(opt.class, func(t *testing.T) {
			dir := t.TempDir()
			if e := os.CopyFS(dir, os.DirFS(l.dir)); e != nil {
				t.Fatal(e)
			}
			if opt.size != 0 {
				lr680Reframe(t, dir, opt.size)
			} else {
				lr679Coarsen(t, dir, id, 2)
			}
			s, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			if b := df40Raw(t, s); !bytes.Equal(b, snap) {
				s.Close()
				t.Fatal("same complete logical journal")
			}
			res, e := s.Verify(true)
			if e != nil || !res.OK() {
				s.Close()
				t.Fatal("deep stock verification", e, res)
			}
			_, raw, e := s.GetObject("b", sampleKey)
			if e != nil || !bytes.Equal(raw, l.want[sampleKey]) {
				s.Close()
				t.Fatal("same source object bytes", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			n, p, c := lr678HistorySpace(t, dir)
			t.Logf("LR681 space class=%s bytes=%d physical=%d segments=%d", opt.class, n, p, c)
			for i, a := range anchors {
				want, e := readJournalCursor(l.dir, &a)
				if e != nil {
					t.Fatal(e)
				}
				for trial := 0; trial < 7; trial++ {
					for arm := 0; arm < 2; arm++ {
						mode := (trial + arm) % 2
						chosen := []string{l.dir, dir}[mode]
						began := time.Now()
						for range 4 {
							got, e := readJournalCursor(chosen, &a)
							if e != nil || got != want {
								t.Fatal("exact anchored cursor through new open", got, e)
							}
						}
						t.Logf("LR681 row class=%s anchor=%d trial=%d mode=%d opens=4 wall=%d", opt.class, i, trial, mode, time.Since(began).Nanoseconds())
					}
				}
			}
		})
	}
}
