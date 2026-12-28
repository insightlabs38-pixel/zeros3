package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogVanishedProtectedColumn2530(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	for _, local := range []bool{true, false} {
		t.Run(fmt.Sprint(local), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(filepath.Join(root, "store"))
			must(e)
			defer s.Close()
			must(s.CreateBucket("actual"))
			for i := 0; i < 1<<20; i += 65536 {
				_, e = s.PutObject("actual", fmt.Sprint(i), raw[i:i+65536], "", nil)
				must(e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			_, e = s.repack(&rr, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Layout: layoutLocality})
			must(e)
			snap := s.packSnap()
			var pk packInfo
			for i, p := range snap.packs {
				if !p.open && !snap.isGone(uint32(i)) && p.size > pk.size {
					pk = p
				}
			}
			if pk.size < 512<<10 {
				t.Fatal("actual pack", pk.size)
			}
			p := &protPlaces{beside: local}
			limit := 6
			if local {
				limit = 0
			}
			for i := 0; i <= limit; i++ {
				d := filepath.Join(root, fmt.Sprintf("domain-%d", i))
				must(os.MkdirAll(filepath.Join(d, "tmp"), 0755))
				p.all = append(p.all, protPlace{dir: d, group: fmt.Sprint(i), local: i == 0})
			}
			g := protGeom{k: 4, m: 2, slice: protDefaultSlice, size: pk.size}
			must(protEncodePack(pk.path, pk.id, g, local, p, nil, nil, &protEncodeStats{}, map[int]bool{}))
			sets, e := scanProtSets(p)
			must(e)
			ps := sets[pk.id][0]
			if !ps.complete(g, p, local) {
				t.Fatal("actual full set")
			}
			ok, bad := ps.sound(p)
			if len(ok) != len(ps.files) || len(bad) != 0 {
				t.Fatal("healthy exact")
			}
			f := ps.files[0]
			path := filepath.Join(p.all[f.place].dir, f.name)
			original, e := os.ReadFile(path)
			must(e)
			// Snapshot inventory was captured before the ordinary local storage disappearance.
			must(os.Remove(path))
			// Old predicate's observable result under this benign disappearance.
			legacyGood := 0
			for _, x := range ps.files {
				q := filepath.Join(p.all[x.place].dir, x.name)
				if e := protFileSound(q, x); e == nil || !protExists(q) {
					legacyGood++
				}
			}
			good, bad := ps.sound(p)
			if legacyGood != len(ps.files) || len(good) != len(ps.files)-1 || len(bad) != 0 {
				t.Fatal("missing file must never be a verified repair source", legacyGood, len(good), len(bad))
			}
			touch := map[int]bool{}
			must(ps.rewrite(pk.path, good, p, touch))
			for i := range touch {
				must(syncDir(p.all[i].dir))
			}
			got, e := os.ReadFile(path)
			must(e)
			if !bytes.Equal(got, original) {
				t.Fatal("exact repaired native set bytes")
			}
			// Existing present-but-damaged behavior remains explicit and rebuildable.
			fd, e := os.OpenFile(path, os.O_RDWR, 0600)
			must(e)
			_, e = fd.WriteAt([]byte{original[g.metaLen(f.first, map[bool]int{true: g.m, false: 1}[local], local)] ^ 1}, g.metaLen(f.first, map[bool]int{true: g.m, false: 1}[local], local))
			must(e)
			must(fd.Close())
			good, bad = ps.sound(p)
			if len(good) != len(ps.files)-1 || len(bad) != 1 {
				t.Fatal("present damage unchanged")
			}
			must(ps.rewrite(pk.path, good, p, map[int]bool{}))
			got, e = os.ReadFile(path)
			must(e)
			if !bytes.Equal(got, original) {
				t.Fatal("exact restored set bytes")
			}
			// If the complete logical path disappears, the exact-shape rewrite cannot
			// pretend success or create a new domain directory. All scratch paths owned.
			home := p.all[f.place].dir
			held := home + ".held"
			must(os.Rename(home, held))
			good, bad = ps.sound(p)
			if len(good) != len(ps.files)-1 || len(bad) != 0 {
				t.Fatal("vanished path not proof")
			}
			if e = ps.rewrite(pk.path, good, p, map[int]bool{}); e == nil {
				t.Fatal("missing domain falsely repaired")
			}
			if _, e = os.Stat(home); !os.IsNotExist(e) {
				t.Fatal("missing domain recreated")
			}
			must(os.Rename(held, home))
			good, bad = ps.sound(p)
			if len(good) != len(ps.files) || len(bad) != 0 {
				t.Fatal("exact restored domain")
			}
			rd, e := openProtSet(ps, p, pk.path)
			must(e)
			want, e := os.ReadFile(pk.path)
			must(e)
			buf := make([]byte, len(want))
			_, e = rd.ReadAt(buf, 0)
			must(e)
			rd.close()
			if !bytes.Equal(buf, want) {
				t.Fatal("exact native protected source")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("local=%v native set files=%d old good=%d missing verified=%d exact repaired bytes=%d", local, len(ps.files), legacyGood, len(ps.files)-1, len(original))
		})
	}
}
