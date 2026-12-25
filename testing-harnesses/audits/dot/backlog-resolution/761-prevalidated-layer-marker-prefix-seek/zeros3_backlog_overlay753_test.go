package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type ov753Cursor struct {
	it           *ftIter
	dir          ov748Dir
	prefix, name string
	active       bool
}

func (c *ov753Cursor) advance(v *ov748Point, prevalidated bool) error {
	c.active = false
	for c.it.next() {
		if !strings.HasPrefix(c.it.key, c.prefix) {
			return nil
		}
		n := c.it.key[len(c.prefix):]
		if strings.HasPrefix(n, ".wh.") {
			if prevalidated {
				// Every marker in these pinned layers was validated once at
				// admission. Slash is not a valid basename byte, so ".wh/" is
				// the exact upper lexicographic bound of the ".wh." prefix range.
				c.it = v.rs[c.dir.layer].st.view.iter(ftEntryKey(c.dir.ino, ".wh/"))
				continue
			}

			if _, e := v.marker(c.dir, n); e != nil {
				return e
			}
			continue
		}
		c.name = n
		c.active = true
		return nil
	}
	return c.it.err()
}

// Page an already selected directory, in name order, after an exclusive name.
// The caller owns immutable pinned readers. No entire directory is materialized.
func ov753Page(v *ov748Point, parent ov747Entry, after string, limit int, prevalidated bool) ([]ov747Entry, error) {
	if parent.info.Type != fs.ModeDir || limit < 1 {
		return nil, fmt.Errorf("invalid page")
	}
	done := v.rs[0].st.s.beginRead()
	defer done()
	var curs []ov753Cursor
	for _, l := range parent.dirs {
		r := v.rs[l]
		if r.st.s != v.rs[0].st.s {
			return nil, fmt.Errorf("cross store")
		}
		ino, typ, e := r.st.lookup("overlay", parent.info.Path)
		if e != nil || typ != ftDir {
			return nil, fmt.Errorf("source directory %v", e)
		}
		d := ov748Dir{l, ino}
		opaque, e := v.marker(d, ".wh..wh..opq")
		if e != nil {
			return nil, e
		}
		from := ftEntryKey(ino, after)
		if after != "" {
			from += "\x00"
		}
		c := ov753Cursor{it: r.st.view.iter(from), dir: d, prefix: ftKey(ino, ftKindEntry)}
		if e = c.advance(v, prevalidated); e != nil {
			return nil, e
		}
		curs = append(curs, c)
		if opaque {
			break
		}
	}
	out := make([]ov747Entry, 0, limit)
	for len(out) < limit {
		best := ""
		found := false
		for _, c := range curs {
			if c.active && (!found || c.name < best) {
				best = c.name
				found = true
			}
		}
		if !found {
			break
		}
		var x ov747Entry
		visible := false
		path := ov747Join(parent.info.Path, best)
		for j := range curs {
			c := &curs[j]
			white, e := v.marker(c.dir, ".wh."+best)
			if e != nil {
				return nil, e
			}
			if c.active && c.name == best {
				_, ino, e := ftDecodeEntry(c.it.val)
				if e != nil {
					return nil, e
				}
				in, e := v.rs[c.dir.layer].st.inode(ino)
				if e != nil {
					return nil, e
				}
				i := ftInfo(path, ino, &in)
				if !visible {
					x = ov747Entry{info: i, layer: c.dir.layer}
					visible = true
				}
				if i.Type != fs.ModeDir || x.info.Type != fs.ModeDir {
					break
				}
				x.dirs = append(x.dirs, c.dir.layer)
			}
			if white {
				break
			}
		}
		// Advance even lower, suppressed occurrences of the same name. For the
		// final requested row the caller will re-seek strictly after it next page.
		if visible {
			out = append(out, x)
			if len(out) == limit {
				break
			}
		}
		for j := range curs {
			c := &curs[j]
			if c.active && c.name == best {
				if e := c.advance(v, prevalidated); e != nil {
					return nil, e
				}
			}
		}
	}
	return out, nil
}
func ov753ListingPanel(t *testing.T, rs []*FileTreeReader, eager map[string]ov747Entry) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Admission scans every local marker in every pinned source generation.
	// Native Check has already passed on each root. Keep this cost separate
	// from reused-view page latency; never use fast skip before admission.
	runtime.GC()
	var ua, ub runtime.MemStats
	runtime.ReadMemStats(&ua)
	start := time.Now()
	markers, admitRows := 0, 0
	for _, r := range rs {
		must(r.Walk("", func(i FileTreeInfo) error {
			admitRows++
			if i.Path == "" {
				return nil
			}
			i.Path = filepath.Base(i.Path)
			_, mark, e := ov747Marker(i)
			if mark {
				markers++
			}
			return e
		}))
	}
	admitWall := time.Since(start)
	runtime.ReadMemStats(&ub)
	t.Logf("admit761 rows=%d markers=%d alloc=%d wall=%s", admitRows, markers, ub.TotalAlloc-ua.TotalAlloc, admitWall)
	view := func() *ov747View { return &ov747View{readers: rs, cache: map[string][]ov747Entry{}} }
	v := view()
	count := 0
	prevalidated := false
	// Verify recursive stream over all native visible paths, using a tiny page.
	var walk func(ov747Entry)
	walk = func(x ov747Entry) {
		want, ok := eager[x.info.Path]
		if !ok || !ov747Equal(x, want) {
			t.Fatal("page visible mismatch", x, want)
		}
		count++
		if x.info.Type != fs.ModeDir {
			return
		}
		point := &ov748Point{rs: rs}
		after := ""
		for {
			rows, e := ov753Page(point, x, after, 64, prevalidated)
			must(e)
			for _, c := range rows {
				walk(c)
				after = strings.TrimPrefix(c.info.Path, ov747Join(x.info.Path, ""))
				after = strings.TrimPrefix(after, "/")
			}
			if len(rows) < 64 {
				break
			}
		}
	}
	top, e := v.root()
	must(e)
	walk(top)
	if count != len(eager) {
		t.Fatal("recursive exact page coverage", count, len(eager))
	}
	prevalidated = true
	count = 0
	walk(top)
	if count != len(eager) {
		t.Fatal("prevalidated page coverage", count, len(eager))
	}

	parent, e := v.lookup("wide")
	must(e)
	var want []ov747Entry
	for p, x := range eager {
		if strings.HasPrefix(p, "wide/") && !strings.Contains(strings.TrimPrefix(p, "wide/"), "/") {
			want = append(want, x)
		}
	}
	sort.Slice(want, func(i, j int) bool { return want[i].info.Path < want[j].info.Path })
	for _, n := range []int{32, 256, len(want)} {
		for round := 0; round < 3; round++ {
			for arm := 0; arm < 3; arm++ {
				mode := (round + arm) % 3
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				var got []ov747Entry
				point := &ov748Point{rs: rs}
				if mode == 0 {
					v := view()
					x, e := v.lookup("wide")
					must(e)
					rows, e := v.list(x)
					must(e)
					got = rows[:n]
				} else {
					got, e = ov753Page(point, parent, "", n, mode == 2)
					must(e)
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if len(got) != n {
					t.Fatal("page length", len(got), n)
				}
				for j, x := range got {
					if !ov747Equal(x, want[j]) {
						t.Fatal("wide mismatch", j)
					}
				}
				t.Logf("wide761 n=%d mode=%d round=%d probes=%d alloc=%d wall=%s", n, mode, round, point.probes, b.TotalAlloc-a.TotalAlloc, wall)
			}
		}
	}
}
