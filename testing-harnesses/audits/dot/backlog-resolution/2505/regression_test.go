package main

import (
	"bytes"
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

func TestBacklogVolumeRangeProtection2505(t *testing.T) {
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
	cfg := &protectConfig{K: 4, M: 1, Slice: protDefaultSlice, Column: 128 << 10}
	high := protNeed{m: 2, whole: true}
	var written, allocated [3]int64
	var rebuild [3]int
	for arm := 0; arm < 3; arm++ {
		dir := t.TempDir()
		places := &protPlaces{all: []protPlace{{dir: dir, local: true}}}
		must(os.MkdirAll(filepath.Join(dir, "tmp"), 0700))
		need := func(id string) protNeed {
			if arm == 2 || arm == 1 && g.selected[id] {
				return high
			}
			return cfg.base()
		}
		for _, p := range s.packSnap().packs {
			if !g.all[p.id] {
				continue
			}
			n := need(p.id)
			geom := cfg.geomFor(p.size, n)
			if !n.meets(geom, true) {
				t.Fatal("physical geometry")
			}
			var stats protEncodeStats
			must(protEncodePack(p.path, p.id, geom, true, places, nil, nil, &stats, map[int]bool{}))
			written[arm] += stats.Written
		}
		sets, e := scanProtSets(places)
		must(e)
		for _, p := range s.packSnap().packs {
			if !g.all[p.id] {
				continue
			}
			if len(sets[p.id]) != 1 {
				t.Fatal("actual protection set")
			}
			set := sets[p.id][0]
			for _, f := range set.files {
				allocated[arm] += allocatedBytes(filepath.Join(places.all[f.place].dir, f.name))
			}
			expected, e := os.ReadFile(p.path)
			must(e)
			source := p.path
			if need(p.id).whole {
				source = ""
			}
			rd, e := openProtSet(set, places, source)
			must(e)
			if source != "" {
				rd.src[0] = nil
			}
			checked := false
			_, e = protWritePack(rd, filepath.Join(dir, "tmp"), nil, func(staged string, _ packInfo, _ []packEntry) error {
				b, e := os.ReadFile(staged)
				if e != nil {
					return e
				}
				if !bytes.Equal(b, expected) {
					return fmt.Errorf("recovered physical pack bytes")
				}
				_, _, e = verifyPackFile(staged)
				checked = e == nil
				return e
			})
			must(e)
			rd.close()
			if !checked {
				t.Fatal("actual complete pack proof")
			}
			rebuild[arm]++
		}
		t.Logf("arm=%d written=%d allocated=%d actual rebuilds=%d", arm, written[arm], allocated[arm], rebuild[arm])
	}
	if written[1] < written[0] || written[1] > written[2] {
		t.Fatal("monotonic actual price", written)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
