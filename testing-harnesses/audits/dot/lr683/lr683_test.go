//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func lr683Round(n, block int64) int64 { return ((n + block - 1) / block) * block }
func lr683GroupSize(segs []sealSegMeta) int64 {
	var bytes int64
	for _, s := range segs {
		bytes += s.Size
	}
	// Reuse compressed bytes and each original index entry. The group
	// retains one header and one trailer instead of one for each file.
	return bytes - int64(len(segs)-1)*(sealSegHeaderSize+32)
}
func lr683Cost(d *sealDesc, groups []int, block int64) int64 {
	offset := 0
	total := lr683Round(int64(len(d.encode())-len(d.Segs)*sealDescSegSize+len(groups)*sealDescSegSize), block)
	for _, n := range groups {
		total += lr683Round(lr683GroupSize(d.Segs[offset:offset+n]), block)
		offset += n
	}
	return total
}

// DP keeps number of resulting files in the state, because descriptor
// allocation couples that count with all segment group decisions.
func lr683Plan(d *sealDesc, protected map[int]bool, block int64) []int {
	n := len(d.Segs)
	cost := make([][]int64, n+1)
	previous := make([][]int, n+1)
	for i := range cost {
		cost[i] = make([]int64, n+1)
		previous[i] = make([]int, n+1)
		for k := range cost[i] {
			cost[i][k] = math.MaxInt64
		}
	}
	cost[0][0] = 0
	for i := 1; i <= n; i++ {
		for g := 1; g <= 4 && g <= i; g++ {
			start := i - g
			if g > 1 && protected[start+1] {
				break
			}
			bad := false
			for j := start + 1; j < i; j++ {
				if protected[j] {
					bad = true
					break
				}
			}
			if bad {
				continue
			}
			price := lr683Round(lr683GroupSize(d.Segs[start:i]), block)
			for old := 0; old < n; old++ {
				if cost[start][old] == math.MaxInt64 {
					continue
				}
				if next := cost[start][old] + price; next < cost[i][old+1] {
					cost[i][old+1] = next
					previous[i][old+1] = g
				}
			}
		}
	}
	minCost := int64(math.MaxInt64)
	kBest := 0
	for k := n; k >= 1; k-- {
		if cost[n][k] == math.MaxInt64 {
			continue
		}
		desc := lr683Round(int64(len(d.encode())-n*sealDescSegSize+k*sealDescSegSize), block)
		if total := cost[n][k] + desc; total < minCost {
			minCost = total
			kBest = k
		}
	}
	var groups []int
	for i, k := n, kBest; i > 0; k-- {
		g := previous[i][k]
		if g == 0 {
			panic("missing exact coalescing plan")
		}
		groups = append(groups, g)
		i -= g
	}
	slices.Reverse(groups)
	return groups
}

func lr683Build(t *testing.T, dir, id string, groups []int) {
	t.Helper()
	journal := filepath.Join(dir, "journal")
	old, e := loadSealState(journal, id)
	if e != nil || old == nil {
		t.Fatal(e)
	}
	desc := *old.desc
	desc.Generation++
	desc.Segs = nil
	var remove []string
	start := 0
	for _, n := range groups {
		strip := old.segs[start : start+n]
		start += n
		if n == 1 {
			desc.Segs = append(desc.Segs, strip[0].meta)
			continue
		}
		first, last := strip[0].meta, strip[n-1].meta
		meta := sealSegMeta{Start: first.Start, End: last.End, FirstSeq: first.FirstSeq, LastSeq: last.LastSeq}
		buf := make([]byte, sealSegHeaderSize)
		var entries []sealIndexEntry
		for _, seg := range strip {
			remove = append(remove, seg.path)
			f, e := os.Open(seg.path)
			if e != nil {
				t.Fatal(e)
			}
			for _, item := range seg.idx {
				at := len(buf)
				buf = append(buf, make([]byte, item.compLen)...)
				if _, e = f.ReadAt(buf[at:], item.compOff); e != nil {
					f.Close()
					t.Fatal(e)
				}
				item.compOff = int64(at)
				entries = append(entries, item)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
		}
		copy(buf, sealSegHeader(desc.Store, meta, len(entries)))
		for _, v := range entries {
			buf = append(buf, v.encode()...)
		}
		inner := sha256.Sum256(buf)
		buf = append(buf, inner[:]...)
		meta.Size, meta.SHA = int64(len(buf)), sha256.Sum256(buf)
		f, e := os.OpenFile(filepath.Join(journal, journalHistoryDir, meta.name()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		desc.Segs = append(desc.Segs, meta)
	}
	if start != len(old.segs) {
		t.Fatal("uncovered segments")
	}
	if e = writeFileDurable(filepath.Join(dir, "tmp"), filepath.Join(journal, journalSealDesc), desc.encode()); e != nil {
		t.Fatal(e)
	}
	checked, e := loadSealState(journal, id)
	if e != nil || checked == nil || len(checked.segs) != len(groups) {
		t.Fatal("native loaded planned scratch", e)
	}
	for _, p := range remove {
		if e = os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
	if e = syncDir(filepath.Join(journal, journalHistoryDir)); e != nil {
		t.Fatal(e)
	}
}

func TestLR683ExactProtectedSealPlan(t *testing.T) {
	splitJournalWriter(t)
	l := newAuthLab(t)
	payload := bytes.Repeat([]byte("survives an offline exact merge\n"), 180)
	var anchors []journalCursor
	preserve := map[int]bool{8: true, 16: true, 24: true}
	var sample string
	for wave := 0; wave < 32; wave++ {
		n := []int{16, 52, 21, 17, 38, 8, 45, 15}[wave%8]
		for i := 0; i < n; i++ {
			k := fmt.Sprintf("manual/%02d/%02d", wave, i)
			var scratch [8]byte
			binary.LittleEndian.PutUint64(scratch[:], uint64(wave*128+i))
			hash := sha256.Sum256(scratch[:])
			if wave%3 != 0 {
				k += fmt.Sprintf("/%x", hash)
			}
			l.put(k, payload)
			sample = k
		}
		if e := l.s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		if rep := df40Seal(t, l.s); rep.NewSegments != 1 {
			t.Fatal(rep)
		}
		if preserve[wave+1] {
			p, e := readJournalCursorJ1(l.s, nil)
			if e != nil {
				t.Fatal(e)
			}
			anchors = append(anchors, p)
		}
	}
	id := l.s.formatSnapshot().StoreID
	d := *l.s.journal.log.st.Load().desc
	l.close()
	var fs syscall.Statfs_t
	if e := syscall.Statfs(l.dir, &fs); e != nil || fs.Bsize <= 0 {
		t.Fatal("owned ext4 allocation unit", e)
	}
	block := int64(fs.Bsize)
	a, b, n := lr678HistorySpace(t, l.dir)
	t.Logf("LR683 space class=stock logical=%d allocated=%d files=%d unit=%d", a, b, n, block)
	base, e := OpenStoreShared(l.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer base.Close()
	snap := df40Raw(t, base)
	pair := make([]int, 16)
	for i := range pair {
		pair[i] = 2
	}
	chosen := lr683Plan(&d, preserve, block)
	if lr683Cost(&d, chosen, block) > lr683Cost(&d, pair, block) {
		t.Fatal("DP did worse than valid paired control")
	}
	for _, o := range []struct {
		name   string
		groups []int
	}{{"pair", pair}, {"exact-dp", chosen}} {
		t.Run(o.name, func(t *testing.T) {
			dir := t.TempDir()
			if e := os.CopyFS(dir, os.DirFS(l.dir)); e != nil {
				t.Fatal(e)
			}
			lr683Build(t, dir, id, o.groups)
			s, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if got := df40Raw(t, s); !bytes.Equal(got, snap) {
				t.Fatal("journal changed")
			}
			ver, e := s.Verify(true)
			if e != nil || !ver.OK() {
				t.Fatal("native deep verify", e)
			}
			if _, body, e := s.GetObject("b", sample); e != nil || !bytes.Equal(body, payload) {
				t.Fatal("same survivor", e)
			}
			a, b, n := lr678HistorySpace(t, dir)
			t.Logf("LR683 space class=%s logical=%d allocated=%d files=%d predicted=%d groups=%v", o.name, a, b, n, lr683Cost(&d, o.groups, block), o.groups)
			for i, anchor := range anchors {
				target, e := readJournalCursorJ1(base, &anchor)
				if e != nil {
					t.Fatal(e)
				}
				for rep := 0; rep < 7; rep++ {
					for arm := 0; arm < 2; arm++ {
						mode := (arm + rep) % 2
						chosen := []*Store{base, s}[mode]
						runtime.GC()
						start := time.Now()
						for range 7 {
							got, e := readJournalCursorJ1(chosen, &anchor)
							if e != nil || got != target {
								t.Fatal("every protected cursor exact", e)
							}
						}
						t.Logf("LR683 row class=%s anchor=%d rep=%d mode=%d checks=7 wall=%d", o.name, i, rep, mode, time.Since(start).Nanoseconds())
					}
				}
			}
		})
	}
}
