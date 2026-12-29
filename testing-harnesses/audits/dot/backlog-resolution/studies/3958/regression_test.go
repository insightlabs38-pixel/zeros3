package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeDirectPackProjection3958(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	d := t.TempDir()
	s, e := OpenStore(d)
	must(e)
	// Three independent committed trees, two with shared data. Seal per tree so
	// a private disjoint tree produces genuinely unrelated physical packs.
	type sample struct {
		r    *FileTreeRoot
		keys map[string][32]byte
	}
	var roots []sample
	for i := 0; i < 3; i++ {
		w, e := s.fileTreeNew()
		must(e)
		keys := map[string][32]byte{}
		for j := 0; j < 24; j++ {
			start := j * (128 << 10)
			if i == 1 && j%3 == 0 {
				start += 64 << 10
			}
			if i == 2 {
				start += 7 << 20
			}
			name := fmt.Sprintf("/f%02d", j)
			p := body[start : start+(128<<10)]
			f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0644)
			must(e)
			n, e := f.WriteAt(p, 0)
			must(e)
			if n != len(p) {
				t.Fatal("short")
			}
			must(f.Close())
			keys[name] = sha256.Sum256(p)
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		s.sealSegments()
		roots = append(roots, sample{root, keys})
	}
	type ident struct {
		tier   tier
		id     string
		size   int64
		digest [32]byte
	}
	collect := func(phase string) {
		st := s.packSnap()
		phys := map[int32]ident{}
		var total int64
		for i, p := range st.packs {
			if p.open {
				t.Fatal("unexpected open segment")
			}
			b, e := os.ReadFile(p.path)
			must(e)
			if int64(len(b)) != p.size {
				t.Fatal("physical pack size")
			}
			phys[int32(i)] = ident{p.tier, p.id, p.size, sha256.Sum256(b)}
			total += p.size
		}
		var prior map[ident]bool
		for i, r := range roots {
			needs, e := s.ftNeeds(r.r, nil)
			must(e)
			packs := map[ident]bool{}
			all := map[ident]bool{}
			var direct, loose, virtual int
			var logical, neededBytes int64
			for _, n := range needs {
				b, v, e := s.casReadOrVirtualH(n.sha, nil)
				must(e)
				if len(b) != int(n.length) || sha256.Sum256(b) != n.sha {
					t.Fatal("closure digest")
				}
				logical += int64(n.length)
				locs := st.appendLocs(nil, n.sha)
				if len(locs) == 0 {
					if v {
						virtual++
					} else {
						loose++
					}
					continue
				}
				loc, ok := st.lookup(n.sha)
				if !ok {
					t.Fatal("no primary")
				}
				direct++
				for _, l := range locs {
					p, ok := phys[l.pack]
					if !ok {
						t.Fatal("invalid physical locator")
					}
					data, e := st.readPacked(n.sha, l)
					must(e)
					if len(data) != int(n.length) || sha256.Sum256(data) != n.sha {
						t.Fatal("packed closure")
					}
					all[p] = true
				}
				p, ok := phys[loc.pack]
				if !ok || !all[p] {
					t.Fatal("primary missing")
				}
				packs[p] = true
			}
			for p := range packs {
				neededBytes += p.size
			}
			var overlap int
			for p := range packs {
				if prior[p] {
					overlap++
				}
			}
			reader, e := s.FileTreeOpenReader(r.r.Tree, r.r.Gen)
			must(e)
			for name, expected := range r.keys {
				f, e := reader.Open(name)
				must(e)
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if n != 128<<10 || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", expected) {
					t.Fatal("root exact")
				}
			}
			must(reader.Close())
			t.Logf("phase=%s root=%d needs=%d direct=%d loose=%d virtual=%d logical=%d primaryPacks=%d allCopiesPacks=%d previousOverlap=%d selectedBytes=%d allBytes=%d", phase, i, len(needs), direct, loose, virtual, logical, len(packs), len(all), overlap, neededBytes, total)
			if direct == 0 || neededBytes > total {
				t.Fatal("empty or inconsistent projection")
			}
			prior = packs
		}
	}
	collect("sealed")
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	opt := defaultCompactOptions()
	opt.PackSmall = true
	opt.Compress = false
	opt.MinBytes = 0
	opt.TargetBytes = 1 << 20
	_, e = s.compactLive(rr.liveSet(), opt)
	must(e)
	s.sealSegments()
	rr, e = s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	collect("repack")
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(d)
	must(e)
	defer s.Close()
	collect("reopen")
}
