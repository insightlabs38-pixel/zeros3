package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeTreePath2538(t *testing.T) {
	t.Run("prior-volume", testPriorVolume2538)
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
	defer func() { s.Close() }()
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
	must(s.Close())
	must(protectInit(root, protInitOptions{K: 4, M: 1, SegmentCopies: true}))
	s, e = OpenStore(root)
	must(e)
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	baseName := "tree-path:" + r0.Tree + ":"
	main, weak, link, absent := baseName+"/critical", baseName+"/critical/nested", baseName+"/critical/link", baseName+"/missing"
	for _, cl := range []protClass{{Root: main, M: 2, Whole: true}, {Root: weak, M: 0}, {Root: link, M: 2, Whole: true}, {Root: absent, M: 2, Whole: true}} {
		_, e = protectSetClass(root, cl, false)
		must(e)
	}
	cfg, e := readProtectConfig(root)
	must(e)
	prior, e := os.ReadFile(filepath.Join(root, protConfigName))
	must(e)
	for _, bad := range []string{baseName + "critical", baseName + "/critical/", baseName + "//critical", baseName + "/critical/../scratch", baseName + "/critical/./nested", "tree-path:bad:/critical", baseName + "/bad\x00path"} {
		if _, e = protectSetClass(root, protClass{Root: bad, M: 2, Whole: true}, false); e == nil {
			t.Fatal("noncanonical class accepted", bad)
		}
		b, e := os.ReadFile(filepath.Join(root, protConfigName))
		must(e)
		if !bytes.Equal(b, prior) {
			t.Fatal("invalid path changed config")
		}
	}
	c, e := s.protClassify(cfg)
	must(e)
	if !c.complete {
		t.Fatal(c.why)
	}
	got := map[string]bool{}
	for id := range c.roots[main].packs {
		got[id] = true
	}
	if !maps.Equal(got, scoped) {
		t.Fatal("actual independent selected pack sets differ", len(got), len(scoped), got, scoped)
	}
	if !c.roots[main].any || !c.roots[link].any || !c.roots[weak].any || c.roots[absent].any || len(c.roots[absent].packs) != 0 {
		t.Fatal("exact scope presence")
	}
	// A link's own map is protected, but none of its target's data is attributed.
	linkWant := map[string]bool{}
	for _, r := range []*FileTreeRoot{r0, r1} {
		inner := map[[32]byte]bool{}
		_, e := s.ftNeedsOf(r, nil, inner)
		must(e)
		for h := range inner {
			if loc, ok := st.lookup(h); ok {
				linkWant[st.packs[loc.pack].id] = true
			}
		}
	}
	linkGot := map[string]bool{}
	for id := range c.roots[link].packs {
		linkGot[id] = true
	}
	if !maps.Equal(linkWant, linkGot) {
		t.Fatal("symlink target incorrectly included", linkGot, linkWant)
	}
	for i, pk := range s.packSnap().packs {
		if pk.open || s.packSnap().isGone(uint32(i)) {
			continue
		}
		want := cfg.base()
		if scoped[pk.id] {
			want = protNeed{m: 2, whole: true}
		}
		if c.need(cfg, pk.id) != want {
			t.Fatal("exact physical class join", pk.id, c.need(cfg, pk.id), want)
		}
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	receipt, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !receipt.Complete {
		t.Fatal(receipt.Issue)
	}
	for _, x := range receipt.Roots {
		if x.Root == absent {
			if x.Present || x.Met {
				t.Fatal("absent scope falsely present")
			}
			continue
		}
		if !x.Present || !x.Met || !strings.Contains(x.Survives, "not the entire tree") {
			t.Fatal("actual path receipt", x)
		}
		if x.M == 2 && (x.Packs != x.AtClass || x.Packs != x.Verified) {
			t.Fatal("deep path proof", x)
		}
		t.Logf("scope=%s physical packs=%d deep=%d met=%v", x.Root, x.Packs, x.Verified, x.Met)
	}
	pl, e := openProtPlaces(root, cfg, false)
	must(e)
	defer pl.close()
	sets, e := scanProtSets(pl)
	must(e)
	restored := 0
	for _, pk := range s.packSnap().packs {
		if !scoped[pk.id] {
			continue
		}
		var ss *protSet
		for _, x := range sets[pk.id] {
			g := protGeom{k: x.k, m: x.m, slice: x.slice, size: pk.size}
			if (protNeed{m: 2, whole: true}).meets(g, true) && x.complete(g, pl, true) {
				ss = x
				break
			}
		}
		if ss == nil {
			t.Fatal("actual scoped parity missing")
		}
		rd, e := openProtSet(ss, pl, "")
		must(e)
		want, e := os.ReadFile(pk.path)
		must(e)
		buf := make([]byte, len(want))
		_, e = rd.ReadAt(buf, 0)
		must(e)
		rd.close()
		if !bytes.Equal(buf, want) {
			t.Fatal("exact selected native pack recovery")
		}
		restored++
	}
	q, ok := parseProtTreePath(main)
	if !ok {
		t.Fatal("parse")
	}
	u := &ownerMarks{protTreePaths: map[string][]protTreePath{q.id: {q}}, inline: func(sha [32]byte) bool { _, ok := s.packLookup(sha); return ok }}
	old, e := s.reachabilityScanOpts(reachOpts{owners: u})
	must(e)
	oldRoots := len(u.protTreeRoots)
	if oldRoots < 2 {
		t.Fatal("captured generations")
	}
	w, e = s.FileTreeOpen(r1.Tree, r1.Gen)
	must(e)
	must(w.Rename("/critical/new", "/archive/new-old"))
	put(w, "/critical/replacement", owner[3<<20:(3<<20)+65536])
	r2, e := w.Commit()
	must(e)
	must(w.Close())
	must(s.protTreePathData(u, old.tbl))
	if len(u.protTreeRoots) != oldRoots {
		t.Fatal("captured roots changed")
	}
	for _, r := range u.protTreeRoots {
		if r.Gen == r2.Gen {
			t.Fatal("new generation leaked into old cut")
		}
	}
	fresh, e := s.protClassify(cfg)
	must(e)
	if !fresh.complete {
		t.Fatal(fresh.why)
	}
	for _, r := range []*FileTreeRoot{r0, r1, r2} {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		must(rd.Check())
		must(rd.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native path packs=%d of %d exact parity-only physical restores=%d old captures=%d then generation=%d", len(scoped), len(packs), restored, oldRoots, r2.Gen)
}

func testPriorVolume2538(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	sift, e := os.ReadFile("/tmp/zs-resume/studies/2337/fixtures/base.bin")
	must(e)
	fashion, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-fashion2350/t10k-images-idx3-ubyte.gz")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(sift)) != "14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72" || fmt.Sprintf("%x", sha256.Sum256(fashion)) != "346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073" {
		t.Fatal("producer source")
	}
	const size = int64(64 << 20)
	home := t.TempDir()
	image := filepath.Join(home, "actual.raw")
	f, e := os.Create(image)
	must(e)
	must(f.Truncate(size))
	must(f.Close())
	tool := os.Getenv("ZEROS3_2505_SFDISK")
	if tool == "" {
		t.Fatal("actual GPT producer required")
	}
	script := "label: gpt\nlabel-id: 12D41E02-380B-4D0C-A196-87FEA7D03408\nunit: sectors\nsector-size: 512\n\nstart=2048,size=8192,type=0FC63DAF-8483-4772-8E79-3D69D8477DE4,uuid=7B819B62-8984-4CEB-A047-93E2F7D77108,name=\"system\"\nstart=24576,size=24576,type=0FC63DAF-8483-4772-8E79-3D69D8477DE4,uuid=FA07BA52-8976-4D4F-80E2-67D913FA5008,name=\"data\"\nstart=65536,size=32768,type=0FC63DAF-8483-4772-8E79-3D69D8477DE4,uuid=43BC3045-B659-4839-8641-7B637DDE1819,name=\"scratch\"\n"
	cmd := exec.Command(tool, "--sector-size", "512", "--no-reread", "--no-tell-kernel", image)
	cmd.Stdin = strings.NewReader(script)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	out, e := exec.Command(tool, "--json", image).Output()
	must(e)
	var table struct {
		PartitionTable struct {
			SectorSize int64 `json:"sectorsize"`
			Partitions []struct {
				Start, Size int64
				Name        string
			}
		} `json:"partitiontable"`
	}
	must(json.Unmarshal(out, &table))
	if table.PartitionTable.SectorSize != 512 || len(table.PartitionTable.Partitions) != 3 {
		t.Fatal("actual GPT geometry", string(out))
	}
	part := table.PartitionTable.Partitions[0]
	if part.Name != "system" || part.Start*512 != 1<<20 || part.Size*512 != 4<<20 {
		t.Fatal("actual selected partition")
	}
	f, e = os.OpenFile(image, os.O_RDWR, 0600)
	must(e)
	for _, x := range []struct {
		off int64
		b   []byte
	}{{1 << 20, raw[:2<<20]}, {(5 << 20) - 4096, raw[8<<20 : (8<<20)+4096]}, {12 << 20, sift}, {18 << 20, raw[:256<<10]}, {32 << 20, fashion}} {
		n, e := f.WriteAt(x.b, x.off)
		must(e)
		if n != len(x.b) {
			t.Fatal("fixture write")
		}
	}
	must(f.Sync())
	must(f.Close())
	diskSHA := func() [32]byte {
		f, e := os.Open(image)
		must(e)
		defer f.Close()
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		return [32]byte(h.Sum(nil))
	}
	want := [2][32]byte{diskSHA(), {}}
	root := filepath.Join(home, "store")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	r0, e := s.VolumeImportFile(image, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	w, e := s.VolumeOpenWriter(r0.Volume, r0.Gen)
	must(e)
	f, e = os.OpenFile(image, os.O_RDWR, 0600)
	must(e)
	for _, x := range []struct {
		off int64
		b   []byte
	}{{(1 << 20) + 4096, raw[9<<20 : (9<<20)+4096]}, {(12 << 20) + 8192, raw[10<<20 : (10<<20)+4096]}} {
		n, e := w.WriteAt(x.b, x.off)
		must(e)
		if n != len(x.b) {
			t.Fatal("native edit")
		}
		n, e = f.WriteAt(x.b, x.off)
		must(e)
		if n != len(x.b) {
			t.Fatal("external edit")
		}
	}
	must(f.Close())
	want[1] = diskSHA()
	r1, e := w.Commit()
	must(e)
	must(w.Close())
	must(s.CreateBucket("unrelated"))
	_, e = s.PutObject("unrelated", "actual-shared", raw[:256<<10], "", nil)
	must(e)
	_, e = s.PutObject("unrelated", "actual-other", raw[6<<20:7<<20], "", nil)
	must(e)
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	rp, e := s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	if rp.PacksWritten < 2 {
		t.Fatal("actual pack geometry", rp)
	}
	type closure map[[32]byte]int64
	add := func(m closure, h [32]byte, n int64) {
		if prev, ok := m[h]; ok && prev != n {
			t.Fatal("digest length")
		}
		m[h] = n
	}
	all, scoped, head, mapsOnly := closure{}, closure{}, closure{}, closure{}
	checkRoots := func() {
		for i, r := range []*VolumeRoot{r0, r1} {
			r, e := s.VolumeRootAt(r.Volume, r.Gen)
			must(e)
			rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			h := sha256.New()
			buf := make([]byte, 256<<10)
			for at := int64(0); at < size; {
				n, e := rd.ReadAt(buf[:min(int64(len(buf)), size-at)], at)
				if e != nil && e != io.EOF {
					must(e)
				}
				if n == 0 {
					t.Fatal("complete native volume")
				}
				h.Write(buf[:n])
				at += int64(n)
			}
			if !bytes.Equal(h.Sum(nil), want[i][:]) {
				t.Fatal("native full disk SHA", i)
			}
			nodes := map[[32]byte]bool{}
			refs, e := s.volNeedsOf(r, nil, nodes)
			must(e)
			for _, d := range refs {
				add(all, d.sha, int64(d.length))
				if nodes[d.sha] {
					add(scoped, d.sha, int64(d.length))
					add(mapsOnly, d.sha, int64(d.length))
					if i == 1 {
						add(head, d.sha, int64(d.length))
					}
				}
			}
			for _, q := range [][2]int64{{0, 64 << 10}, {size - (64 << 10), 64 << 10}, {part.Start * 512, part.Size * 512}} {
				ext, e := rd.extents(q[0], q[1], func(x ftExt) ftExt { return x })
				must(e)
				for _, x := range ext {
					x.chunks(func(sum [32]byte, n int64) {
						add(scoped, sum, n)
						if i == 1 {
							add(head, sum, n)
						}
					})
				}
			}
			must(rd.Close())
		}
	}
	checkRoots()
	for h, n := range scoped {
		if all[h] != n {
			t.Fatal("selected exact native closure not contained in full")
		}
	}
	for h, n := range head {
		if scoped[h] != n {
			t.Fatal("head subset")
		}
	}
	if len(scoped) >= len(all) || len(head) > len(scoped) {
		t.Fatal("no actual selective closure", len(all), len(scoped))
	}
	sum := func(m closure) (n int64) {
		for _, z := range m {
			n += z
		}
		return
	}
	t.Logf("actual full records=%d bytes=%d scoped all generations=%d bytes=%d head-only=%d bytes=%d structural map records=%d bytes=%d", len(all), sum(all), len(scoped), sum(scoped), len(head), sum(head), len(mapsOnly), sum(mapsOnly))
	type geometry struct {
		all, selected        map[string]bool
		loose, looseSelected int64
	}
	get := func() geometry {
		g := geometry{all: map[string]bool{}, selected: map[string]bool{}}
		p := s.packSnap()
		for h, n := range all {
			loc, ok := p.lookup(h)
			if !ok || int(loc.pack) >= len(p.packs) || p.packs[loc.pack].open {
				g.loose += n
				if scoped[h] > 0 {
					g.looseSelected += n
				}
				continue
			}
			id := p.packs[loc.pack].id
			g.all[id] = true
			if scoped[h] > 0 {
				g.selected[id] = true
			}
		}
		return g
	}
	g := get()
	if len(g.selected) == 0 || len(g.all) == 0 {
		t.Fatal("no physical pack assignment")
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	g2 := get()
	if !maps.Equal(g.all, g2.all) || !maps.Equal(g.selected, g2.selected) || g.loose != g2.loose || g.looseSelected != g2.looseSelected {
		t.Fatal("physical assignment after reopen")
	}
	t.Logf("actual volume physical packs=%d scoped stronger packs=%d remaining loose bytes=%d scoped loose=%d", len(g.all), len(g.selected), g.loose, g.looseSelected)
	must(s.Close())
	must(protectInit(root, protInitOptions{K: 4, M: 1, SegmentCopies: true}))
	s, e = OpenStore(root)
	must(e)
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	selected := []string{fmt.Sprintf("volume-range:%s:%d:%d", r0.Volume, int64(0), int64(64<<10)), fmt.Sprintf("volume-range:%s:%d:%d", r0.Volume, part.Start*512, part.Size*512), fmt.Sprintf("volume-range:%s:%d:%d", r0.Volume, size-(64<<10), int64(64<<10))}
	outside := fmt.Sprintf("volume-range:%s:%d:1", r0.Volume, size+1)
	weak := fmt.Sprintf("volume-range:%s:%d:1", r0.Volume, part.Start*512+1)
	for _, name := range selected {
		_, e = protectSetClass(root, protClass{Root: name, M: 2, Whole: true}, false)
		must(e)
	}
	_, e = protectSetClass(root, protClass{Root: outside, M: 2, Whole: true}, false)
	must(e)
	_, e = protectSetClass(root, protClass{Root: weak, M: 0}, false)
	must(e)
	for _, bad := range []string{fmt.Sprintf("volume-range:%s:0:0", r0.Volume), fmt.Sprintf("volume-range:%s:-1:2", r0.Volume), fmt.Sprintf("volume-range:%s:9223372036854775807:1", r0.Volume), fmt.Sprintf("volume-range:%s:01:2", r0.Volume), "volume-range:bad:0:1"} {
		if _, e = protectSetClass(root, protClass{Root: bad, M: 2, Whole: true}, false); e == nil {
			t.Fatal("invalid range accepted", bad)
		}
	}
	cfg, e := readProtectConfig(root)
	must(e)
	c, e := s.protClassify(cfg)
	must(e)
	if !c.complete {
		t.Fatal("native scoped classification", c.why)
	}
	selectedPacks := map[string]bool{}
	for _, name := range selected {
		cov := c.roots[name]
		if cov == nil || !cov.any {
			t.Fatal("scope missing", name)
		}
		for id := range cov.packs {
			selectedPacks[id] = true
		}
	}
	if !maps.Equal(selectedPacks, g2.selected) {
		t.Fatal("actual independent scope pack geometry", len(selectedPacks), len(g2.selected), selectedPacks, g2.selected)
	}
	if c.roots[outside].any || len(c.roots[outside].packs) != 0 || !c.roots[weak].any {
		t.Fatal("range intersect presence")
	}
	for i, pk := range s.packSnap().packs {
		if pk.open || s.packSnap().isGone(uint32(i)) {
			continue
		}
		want := cfg.base()
		if selectedPacks[pk.id] {
			want = protNeed{m: 2, whole: true}
		}
		if c.need(cfg, pk.id) != want {
			t.Fatal("exact strongest class join", pk.id, c.need(cfg, pk.id), want)
		}
	}
	before, e := s.protectCommitments(context.Background(), true)
	must(e)
	for _, x := range before.Roots {
		if x.Root == outside && x.Met {
			t.Fatal("outside met")
		}
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	after, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !after.Complete {
		t.Fatal(after.Issue)
	}
	for _, x := range after.Roots {
		if x.Root == outside {
			if x.Present || x.Met {
				t.Fatal("outside claim")
			}
			continue
		}
		if !x.Present || !x.Met {
			t.Fatal("actual range not met", x)
		}
		if x.M > 0 && (!strings.Contains(x.Survives, "not the entire volume") || x.AtClass != x.Packs || x.Verified != x.Packs) {
			t.Fatal("scope honest receipt", x)
		}
		t.Logf("range=%s packs=%d at=%d verified=%d shared=%d met=%v", x.Root, x.Packs, x.AtClass, x.Verified, x.Shared, x.Met)
	}
	// Check actual whole selected physical packs through their local stronger parity alone.
	places, e := openProtPlaces(root, cfg, false)
	must(e)
	defer places.close()
	sets, e := scanProtSets(places)
	must(e)
	for _, pk := range s.packSnap().packs {
		if !selectedPacks[pk.id] {
			continue
		}
		var set *protSet
		for _, ss := range sets[pk.id] {
			gg := protGeom{k: ss.k, m: ss.m, slice: ss.slice, size: pk.size}
			if (protNeed{m: 2, whole: true}).meets(gg, true) && ss.complete(gg, places, true) {
				set = ss
				break
			}
		}
		if set == nil {
			t.Fatal("scope actual stronger set missing", pk.id)
		}
		rd, e := openProtSet(set, places, "")
		must(e)
		want, e := os.ReadFile(pk.path)
		must(e)
		got := make([]byte, len(want))
		_, e = rd.ReadAt(got, 0)
		must(e)
		if !bytes.Equal(got, want) {
			t.Fatal("exact selected pack restore")
		}
		rd.close()
	}
	// Exact capture, then publish another generation before projecting selected data. The old
	// capture's pointers are immutable and never replaced by newest-root lookup.
	u := &ownerMarks{protRanges: map[string][]protVolumeRange{}, inline: func(sha [32]byte) bool { _, ok := s.packLookup(sha); return ok }}
	for _, name := range selected {
		q, ok := parseProtVolumeRange(name)
		if !ok {
			t.Fatal("range parse")
		}
		u.protRanges[q.id] = append(u.protRanges[q.id], q)
	}
	oldRR, e := s.reachabilityScanOpts(reachOpts{owners: u})
	must(e)
	if len(u.protRoots) != 2 {
		t.Fatal("exact captured volume roots", len(u.protRoots))
	}
	wr, e := s.VolumeOpenWriter(r1.Volume, r1.Gen)
	must(e)
	n, e := wr.WriteAt(raw[7<<20:(7<<20)+4096], (2<<20)+4096)
	must(e)
	if n != 4096 {
		t.Fatal("actual generation write")
	}
	r2, e := wr.Commit()
	must(e)
	must(wr.Close())
	if r2.Gen == r1.Gen {
		t.Fatal("actual publication")
	}
	must(s.protRangeData(u, oldRR.tbl))
	if len(u.protRoots) != 2 || u.protRoots[1].commit != r1.commit {
		t.Fatal("old scope changed")
	}
	next, e := s.protClassify(cfg)
	must(e)
	if !next.complete {
		t.Fatal("new scan", next.why)
	}
	t.Logf("independent selected=%d of volume packs=%d exact captured roots2 then generation%d", len(selectedPacks), len(g2.all), r2.Gen)
	checkRoots()
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
