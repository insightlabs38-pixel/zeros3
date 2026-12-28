package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogTreePathProtection2531(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	owner, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(owner)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	sift, e := os.ReadFile("/tmp/zs-resume/studies/2337/fixtures/base.bin")
	must(e)
	fashion, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-fashion2350/t10k-images-idx3-ubyte.gz")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(sift)) != "14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72" || fmt.Sprintf("%x", sha256.Sum256(fashion)) != "346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073" {
		t.Fatal("source pins")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	for _, d := range []string{"/critical/nested", "/critical-other", "/scratch", "/archive"} {
		must(w.MkdirAll(d, 0755))
	}
	put := func(w *FileTree, path string, b []byte) {
		f, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
	}
	wantA := owner[:1<<20]
	wantB := owner[4<<20 : 5<<20]
	put(w, "/critical/main", wantA)
	put(w, "/critical/nested/moving", wantB)
	put(w, "/scratch/sift", sift)
	put(w, "/archive/fashion", fashion)
	put(w, "/critical-other/name", owner[6<<20:7<<20])
	must(w.Link("/critical/main", "/scratch/hard"))
	must(w.Symlink("/scratch/sift", "/critical/link"))
	f, e := w.OpenFile("/critical/sparse", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	must(f.Truncate(32 << 20))
	_, e = f.WriteAt(owner[8<<20:(8<<20)+65536], 24<<20)
	must(e)
	must(f.Close())
	r0, e := w.Commit()
	must(e)
	must(w.Close())
	w, e = s.FileTreeOpen(r0.Tree, r0.Gen)
	must(e)
	must(w.Rename("/critical/nested/moving", "/archive/moved"))
	put(w, "/critical/new", owner[9<<20:10<<20])
	r1, e := w.Commit()
	must(e)
	must(w.Close())
	type closure map[[32]byte]int64
	all, selected, head, outside := closure{}, closure{}, closure{}, closure{}
	add := func(m closure, h [32]byte, n int64) {
		if v, ok := m[h]; ok && v != n {
			t.Fatal("contradictory digest length")
		}
		m[h] = n
	}
	var visitedLinks, hardlinks int
	dataOf := func(rd *FileTreeReader, path string, m closure) {
		must(rd.Walk(path, func(x FileTreeInfo) error {
			p := strings.TrimRight(path, "/")
			if x.Path != "" {
				p += "/" + x.Path
			}
			if x.Type&os.ModeSymlink != 0 {
				visitedLinks++
				if x.Target != "/scratch/sift" {
					t.Fatal("actual symlink target")
				}
				return nil
			}
			if x.Type != 0 {
				return nil
			}
			if x.Nlink > 1 {
				hardlinks++
			}
			f, e := rd.Open(p)
			if e != nil {
				return e
			}
			ext, e := f.extents(0, x.Size, func(e ftExt) ftExt { return e })
			if e != nil {
				return e
			}
			for _, r := range ext {
				r.chunks(func(h [32]byte, n int64) { add(m, h, n) })
			}
			if strings.HasSuffix(p, "/sparse") {
				if x.Size != 32<<20 {
					t.Fatal("actual sparse file size")
				}
				buf := make([]byte, 4096)
				_, e = f.ReadAt(buf, 0)
				if e != nil && e != io.EOF {
					return e
				}
				if !allZero(buf) {
					t.Fatal("sparse hole")
				}
				_, e = f.ReadAt(buf, 24<<20)
				if e != nil && e != io.EOF {
					return e
				}
				if !bytes.Equal(buf, owner[8<<20:(8<<20)+4096]) {
					t.Fatal("sparse data")
				}
			}
			return nil
		}))
	}
	for i, r := range []*FileTreeRoot{r0, r1} {
		inner := map[[32]byte]bool{}
		need, e := s.ftNeedsOf(r, nil, inner)
		must(e)
		for _, d := range need {
			add(all, d.sha, int64(d.length))
			if inner[d.sha] {
				add(selected, d.sha, int64(d.length))
				if i == 1 {
					add(head, d.sha, int64(d.length))
				}
			}
		}
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		dataOf(rd, "/critical", selected)
		if i == 1 {
			dataOf(rd, "/critical", head)
		}
		dataOf(rd, "/critical-other", outside)
		dataOf(rd, "/scratch", outside)
		dataOf(rd, "/archive", outside)
		must(rd.Check())
		must(rd.Close())
	}
	if hardlinks == 0 || visitedLinks == 0 || len(selected) >= len(all) {
		t.Fatal("actual distinct path closure", hardlinks, visitedLinks, len(selected), len(all))
	}
	sum := func(m closure) (n int64) {
		for _, x := range m {
			n += x
		}
		return
	}
	shared := 0
	omitted := 0
	oldOnly := 0
	for h, n := range selected {
		if all[h] != n {
			t.Fatal("selected not native total")
		}
		if outside[h] > 0 {
			shared++
		}
		if head[h] == 0 {
			oldOnly++
		}
	}
	for h := range all {
		if selected[h] == 0 {
			omitted++
		}
	}
	if shared == 0 || omitted == 0 || oldOnly == 0 {
		t.Fatal("need real historical/shared/omitted content", shared, omitted, oldOnly)
	}
	t.Logf("actual tree records=%d/%d bytes=%d/%d head=%d oldOnly=%d sharedOutside=%d omitted=%d symlinks=%d hardlinks=%d", len(selected), len(all), sum(selected), sum(all), len(head), oldOnly, shared, omitted, visitedLinks, hardlinks)
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	st := s.packSnap()
	packs, scoped := map[string]bool{}, map[string]bool{}
	var loose int
	for h := range all {
		loc, ok := st.lookup(h)
		if !ok || int(loc.pack) >= len(st.packs) || st.packs[loc.pack].open {
			loose++
			continue
		}
		pk := st.packs[loc.pack]
		packs[pk.id] = true
		if selected[h] > 0 {
			scoped[pk.id] = true
		}
	}
	if len(scoped) == 0 || len(scoped) >= len(packs) {
		t.Fatal("actual selective physical packs", len(scoped), len(packs))
	}
	cfg := &protectConfig{K: 4, M: 1, Slice: protDefaultSlice, Column: 128 << 10}
	var nbytes [3]int64
	var checks [3]int
	for i := 0; i < 3; i++ {
		d := t.TempDir()
		must(os.MkdirAll(filepath.Join(d, "tmp"), 0755))
		p := &protPlaces{all: []protPlace{{dir: d, local: true}}, beside: true}
		for _, pk := range st.packs {
			if !packs[pk.id] {
				continue
			}
			need := cfg.base()
			if i == 2 || i == 1 && scoped[pk.id] {
				need = protNeed{m: 2, whole: true}
			}
			g := cfg.geomFor(pk.size, need)
			must(protEncodePack(pk.path, pk.id, g, true, p, nil, nil, &protEncodeStats{}, map[int]bool{}))
		}
		sets, e := scanProtSets(p)
		must(e)
		for _, pk := range st.packs {
			if !packs[pk.id] {
				continue
			}
			ps := sets[pk.id][0]
			for _, f := range ps.files {
				nbytes[i] += allocatedBytes(filepath.Join(d, f.name))
			}
			source := pk.path
			if i == 2 || i == 1 && scoped[pk.id] {
				source = ""
			}
			rd, e := openProtSet(ps, p, source)
			must(e)
			if source != "" {
				rd.src[0] = nil
			}
			want, e := os.ReadFile(pk.path)
			must(e)
			got := make([]byte, len(want))
			_, e = rd.ReadAt(got, 0)
			must(e)
			if !bytes.Equal(got, want) {
				t.Fatal("actual native protected pack restore")
			}
			rd.close()
			checks[i]++
		}
	}
	t.Logf("actual physical packs=%d scoped=%d loose=%d allocation=%v exact native restore checks=%v", len(packs), len(scoped), loose, nbytes, checks)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
