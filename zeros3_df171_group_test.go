//go:build linux

package main

// DF168-DF171 together.

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

// TestDF171GroupLifecycle takes one served store through a life: histories that become joint blocks, documents that share a reference, opaque blobs and versions of
// one long chunk list (DF170) are written and settled; a snapshot holds them while most are deleted; the store restarts as after a crash and goes on with
// what was pending (DF171), its locator read back from runs that refer to the packs' own indexes (DF169). As long as the snapshot lives nothing it names is reclaimed; when it goes, the whole store is
// looked at once, packs are trimmed (DF168), and the file system gets back what the deleted contents took. Marks by the graph equal scans that expand every
// list, the locator finds what the packs hold and nothing they lost, throughout, and every byte is compared with what was written.
func TestDF171GroupLifecycle(t *testing.T) {
	planEveryFamily(t)
	g1CDCSpecific(t, "layout")
	useProductionLayout(t)
	df21Resident(t, 1000) // the rest of the locator is in runs (DF169)
	old := maintNow
	t.Cleanup(func() { maintNow = old })
	l := newDF171(t, defaultServeOptimizePolicy())
	l.c.t = time.Now()
	maintNow = l.c.now
	days := func(n int) (trimmed int, bytes int64, whole int) {
		t.Helper()
		for range n {
			l.c.add(24 * time.Hour)
			for range 6 {
				w := l.q.st.Slices
				did := l.r.optimizeDue(t.Context())
				whole += b2i(l.q.st.Slices > w && l.q.st.Last.Whole)
				l.r.passWith(t.Context(), true)
				if e := l.r.last; e.Error != "" || !e.LiveSetOK {
					t.Fatalf("pass: %+v", e)
				}
				trimmed, bytes = trimmed+l.r.last.Trimmed, bytes+l.r.last.BytesReclaimed
				if l.c.add(time.Hour); !did && !l.r.last.continuation() {
					break
				}
			}
		}
		return
	}
	seen := map[[32]byte]bool{} // every digest a pack ever held
	marks := func(stage string) {
		t.Helper()
		now := map[[32]byte]bool{}
		st := l.s.packSnap()
		for i, p := range st.packs {
			if p.open || st.isGone(uint32(i)) {
				continue
			}
			_, es, err := loadPackFile(p.path)
			mustOK(t, err)
			for _, e := range es {
				now[e.sha], seen[e.sha] = true, true
			}
		}
		for sum := range seen {
			loc, ok := l.s.packLookup(sum)
			if ok != now[sum] && !(ok && st.packs[loc.pack].open) {
				t.Fatalf("%s: record %x in a pack: %v, found: %v", stage, sum[:6], now[sum], ok)
			}
		}
		if l.s.locRuns == nil || len(l.s.locRuns.man.Runs) == 0 {
			t.Fatalf("%s: the locator has no run", stage)
		}
		df170Same(t, l.s, stage)
		l.r.passWith(t.Context(), true)  // after a restart: the graph is built
		l.r.passWith(t.Context(), false) // the graph against the scan
		if m := l.r.last; m.Error != "" || m.GraphMark != "audit" {
			t.Fatalf("%s: explicit pass: graph %q, %s", stage, m.GraphMark, m.Error)
		}
	}

	hist := [][][]byte{jhHistory(31, 10, 120<<10), jhHistory(32, 10, 90<<10)}
	for h, vs := range hist {
		for i, v := range vs[:8] {
			l.put(fmt.Sprintf("h%d/%02d", h, i), v)
		}
	}
	for k, v := range df137Schemas(171, 60) {
		l.put("doc/"+k, v)
	}
	const blob = 150 << 10
	for i := range 40 {
		l.put(fmt.Sprintf("blob/%02d", i), genRandomBytes(int64(1710+i), blob))
	}
	rng, bodies := rand.New(rand.NewPCG(171, 170)), map[string][]byte{}
	rows := df170Rows(t, l.s, rng, 6000, bodies)
	list := func(k string, rows []chunkRef) {
		t.Helper()
		df170Object(t, l.s, k, rows, bodies)
		var all []byte
		for _, r := range rows {
			all = append(all, bodies[r.SHA256]...)
		}
		l.want[k] = all
	}
	for i := range 4 {
		copy(rows[1000*i:], df170Rows(t, l.s, rng, 40, bodies))
		list(fmt.Sprintf("list/%d", i), rows)
	}
	l.s.sealSegments()
	days(3)
	if len(jhMembers(t, &authLab{t: t, s: l.s, want: map[string][]byte{"h0/03": l.want["h0/03"], "h0/04": l.want["h0/04"], "h0/05": l.want["h0/05"]}})) == 0 {
		t.Fatal("no version lives in a block")
	}
	marks("settled")

	ents, err := l.s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	snap, held := newUUIDv7(), map[string][]byte{}
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ents}))
	for k, v := range l.want {
		held[k] = v
	}
	inSnapshot := func(stage string) {
		t.Helper()
		for _, e := range ents {
			sha, err := decodeHexSHA256(e.ManifestSHA256)
			mustOK(t, err)
			m, err := l.s.readVerifiedManifest(e.ManifestUUID, sha)
			mustOK(t, err)
			b, err := l.s.readManifestRange(m, byteRange{0, m.TotalLength - 1})
			if err != nil || !bytes.Equal(b, held[e.Key]) {
				t.Fatalf("%s: %s in the snapshot: %v", stage, e.Key, err)
			}
		}
	}
	days(1)

	// Most is deleted under the snapshot, two versions arrive, and the store dies.
	l.r.sched.save()
	keys := df132Keys(l.want)
	for i, k := range keys {
		if i%5 < 2 {
			l.del(k)
		}
	}
	dead := 0
	for i := range 40 {
		if _, ok := l.want[fmt.Sprintf("blob/%02d", i)]; !ok {
			dead += blob
		}
	}
	for h, vs := range hist {
		l.put(fmt.Sprintf("h%d/08", h), vs[8])
	}
	l.reopen(false)
	fams, whole := l.pending()
	if whole || !slices.Contains(fams, "h0/") || !slices.Contains(fams, "h1/") || !slices.Contains(fams, "blob/") {
		t.Fatalf("after the crash %v are due (whole %v)", fams, whole)
	}
	if n, _, _ := days(20); n != 0 {
		t.Fatalf("%d packs trimmed of what a snapshot holds", n)
	}
	inSnapshot("held")
	marks("held")
	before := diskBytes171(t, l.dir)

	// The snapshot goes: its contents have no other root now.
	mustOK(t, l.s.deleteSnapshot(snap))
	trimmed, reclaimed, sweeps := days(2) // a pass sees that it is gone, then the slice is due
	if sweeps == 0 {
		t.Fatal("the whole store was not looked at after the snapshot went")
	}
	l.reopen(true)
	for range 40 {
		n, b, _ := days(1)
		trimmed, reclaimed = trimmed+n, reclaimed+b
	}
	after := diskBytes171(t, l.dir)
	t.Logf("%d trimmed, %d bytes reclaimed, store %d to %d, %d of opaque blobs were dead", trimmed, reclaimed, before, after, dead)
	if trimmed == 0 {
		t.Error("no pack was trimmed")
	}
	if before-after < int64(dead) || reclaimed < before-after {
		t.Errorf("the store went from %d to %d bytes, passes report %d reclaimed; %d were dead in blobs alone", before, after, reclaimed, dead)
	}
	marks("retired")
	for h, vs := range hist {
		l.put(fmt.Sprintf("h%d/09", h), vs[9])
	}
	days(2)
	l.reopen(false)
	if _, whole := l.pending(); whole || !l.q.status().Resumed {
		t.Fatal("the last restart looks at the whole store")
	}
	marks("reopened")
	l.check()
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
	l.open()
}

// diskBytes171 is what the store's files take, without the disposable plan cache.
func diskBytes171(t *testing.T, dir string) (n int64) {
	t.Helper()
	mustOK(t, filepath.WalkDir(dir, func(_ string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		} else if err != nil {
			return err
		}
		if e.Name() == rgPlanCacheDir {
			return fs.SkipDir
		}
		fi, err := e.Info()
		if err == nil {
			n += fi.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return err
	}))
	return n
}
