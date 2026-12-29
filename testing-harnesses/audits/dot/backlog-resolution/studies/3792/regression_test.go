package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Construct the same existing ZVN2 relative node grammar using one data
// chunk and repeated full subtrees, memoized by level and coverage.
func stageRepeatDAG3649(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
	geo := w.view.geo
	blocks := geo.blocks(w.size)
	st := VolumeCommitStats{}
	k := w.s.newVolSink(64<<10, &st)
	defer k.abort()
	chunkBytes := max(int64(64<<10), geo.block())
	data := make([]byte, int(chunkBytes))
	for i := range data {
		data[i] = pattern[i%len(pattern)]
	}
	sum := sha256.Sum256(data)
	if e := k.put(sum, data, false); e != nil {
		return st, 0, e
	}
	per := uint64(chunkBytes / geo.block())
	type key struct {
		level  int
		blocks uint64
	}
	memo := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, n uint64) (volChild, error) {
		if n == 0 || n > geo.span(level) {
			return volChild{}, fmt.Errorf("repeat coverage")
		}
		m := key{level, n}
		if x, ok := memo[m]; ok {
			return x, nil
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		if level == 0 {
			for at := uint64(0); at < n; {
				c := min(n-at, per)
				node.rows = append(node.rows, volRow{start: at, n: c, sum: sum, clen: uint32(chunkBytes), kind: volData, log: geo.blockLog})
				at += c
			}
		} else {
			span := geo.span(level - 1)
			for at := uint64(0); at < n; {
				c := min(span, n-at)
				child, e := build(level-1, c)
				if e != nil {
					return volChild{}, e
				}
				node.kids = append(node.kids, volKid{slot: int(at / span), volChild: child})
				at += c
			}
		}
		body := node.encode()
		id := sha256.Sum256(body)
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(id, body, true); e != nil {
			return volChild{}, e
		}
		x := volChild{ref: volRef{sum: id, n: uint32(len(body)), level: uint8(level)}, data: n}
		memo[m] = x
		return x, nil
	}
	level := 0
	for geo.span(level) < blocks {
		level++
	}
	root, e := build(level, blocks)
	if e != nil {
		return st, 0, e
	}
	if e = k.flush(); e != nil {
		return st, 0, e
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return st, len(memo), nil
}
func repeatArchivePython3735(t *testing.T, path, dir, name string) string {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	tr := tar.NewReader(f)
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == "zeros3-archive/zs3archive.py" {
			data, e := io.ReadAll(tr)
			if e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(dir, name)
			if e = os.WriteFile(p, data, 0600); e != nil {
				t.Fatal(e)
			}
			return p
		}
	}
	t.Fatal("portable reader missing")
	return ""
}
func repeatArchiveInspect3735(t *testing.T, path string) (archiveHeader, []byte, int64) {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	a, e := openArchive(f, st.Size(), path)
	if e != nil {
		t.Fatal(e)
	}
	var raw int64
	for _, row := range a.rows {
		if row.typ == archMemberCatalog {
			raw += row.raw
		}
	}
	return a.hdr, bytes.Clone(a.recs), raw
}
func repeatArchiveNativeSHA3735(t *testing.T, path, vol string, gen uint64, size int64) []byte {
	t.Helper()
	s, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(s)
	r, e := s.VolumeOpenReader(vol, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	h := sha256.New()
	if _, e = io.Copy(h, io.NewSectionReader(r, 0, size)); e != nil {
		t.Fatal(e)
	}
	return h.Sum(nil)
}
func repeatArchivePortableSHA3735(t *testing.T, script, path, root, dir string) []byte {
	t.Helper()
	out := filepath.Join(dir, "extract.raw")
	cmd := exec.Command("python3", script, "extract", path, "-r", root, "-o", out)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("portable extract: %v %s", e, b)
	}
	f, e := os.Open(out)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	_, e = io.Copy(h, f)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(out); e != nil {
		t.Fatal(e)
	}
	return h.Sum(nil)
}
func TestBacklogNativeRepeatArchive3735(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	must(e)
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		Logical             int64
		ExternalFull        bool `json:"external_full"`
	}
	must(json.Unmarshal(b, &rows))
	for _, p := range rows {
		if !p.ExternalFull {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			wire, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
				t.Fatal("actual source")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern); must(e) }()
			root, e := w.Commit()
			must(e)
			must(w.Close())
			dir := t.TempDir()
			makeArchive := func(name string, rs []archiveRoot, codec uint8, legacy bool) (string, int) {
				var out bytes.Buffer
				_, e := writeArchive(s, nil, rs, &out, archiveOptions{codec: codec, workers: 1, legacyVolumeMap: legacy})
				must(e)
				path := filepath.Join(dir, name+".zsa")
				must(os.WriteFile(path, out.Bytes(), 0600))
				v, e := verifyArchives([]string{path})
				must(e)
				if len(v) != 1 || v[0].Status != "verified" {
					t.Fatal("native archive proof", name)
				}
				return path, out.Len()
			}
			one := []archiveRoot{{Kind: "volume", ID: root.Volume, Generation: root.Gen}}
			for _, codec := range []uint8{archRaw, archGzip} {
				lp, ln := makeArchive(fmt.Sprintf("legacy-%d", codec), one, codec, true)
				np, nn := makeArchive(fmt.Sprintf("repeat-%d", codec), one, codec, false)
				old, orecs, oc := repeatArchiveInspect3735(t, lp)
				fresh, nrecs, nc := repeatArchiveInspect3735(t, np)
				if old.Roots[0].PortableMap != "" || fresh.Roots[0].PortableMap != archiveVolumeRepeatMap || !slices.Contains(fresh.Features, archiveVolumeRepeatFeature) || !bytes.Equal(orecs, nrecs) || nc >= oc {
					t.Fatal("native repeat feature/catalog/record identity", old.Features, fresh.Features, oc, nc)
				}
				if codec == archRaw && nn >= ln {
					t.Fatal("raw archive not smaller", ln, nn)
				}
				for _, path := range []string{lp, np} {
					if fmt.Sprintf("%x", repeatArchiveNativeSHA3735(t, path, root.Volume, root.Gen, p.Logical)) != p.RawSHA {
						t.Fatal("native source SHA")
					}
					script := repeatArchivePython3735(t, path, dir, "portable.py")
					if fmt.Sprintf("%x", repeatArchivePortableSHA3735(t, script, path, root.Volume, dir)) != p.RawSHA {
						t.Fatal("bundled independent portable SHA")
					}
				}
				if p.Name == "radix" && codec == archRaw {
					// Repair an archive via its existing exact-source member path.
					repair := filepath.Join(dir, "repair.zsa")
					_, _, e = repairArchive([]string{np}, repair)
					must(e)
					x, e := os.ReadFile(np)
					must(e)
					y, e := os.ReadFile(repair)
					must(e)
					if !bytes.Equal(x, y) {
						t.Fatal("exact repair")
					}
				}
				t.Logf("actual codec=%d legacy=%d repeat=%d catalog=%d->%d exact records and native/portable SHA", codec, ln, nn, oc, nc)
			}
			// Actual real writer overlays and base-relative clipping of a repeated map.
			edit, e := s.VolumeOpenWriter(root.Volume, root.Gen)
			must(e)
			bs := root.Block
			data := bytes.Repeat([]byte{0x31, 0x7a}, int(bs/2))
			_, e = edit.WriteAt(data, 3*bs)
			must(e)
			must(edit.WriteZeroes(5*bs, bs))
			must(edit.Discard(7*bs, bs))
			next, e := edit.Commit()
			must(e)
			must(edit.Close())
			want, e := s.VolumeOpenReader(next.Volume, next.Gen)
			must(e)
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(want, 0, p.Logical))
			must(e)
			must(want.Close())
			digest := h.Sum(nil)
			both := append(append([]archiveRoot(nil), one...), archiveRoot{Kind: "volume", ID: next.Volume, Generation: next.Gen})
			path, _ := makeArchive("base-and-overlay", both, archGzip, false)
			hdr, _, _ := repeatArchiveInspect3735(t, path)
			if len(hdr.Roots) != 2 || hdr.Roots[0].PortableMap != archiveVolumeRepeatMap || hdr.Roots[1].PortableMap != "" || hdr.Roots[1].Base == "" {
				t.Fatal("legacy semantic delta required", hdr.Roots)
			}
			script := repeatArchivePython3735(t, path, dir, "portable.py")
			if !bytes.Equal(repeatArchivePortableSHA3735(t, script, path, fmt.Sprintf("%s@%d", next.Volume, next.Gen), dir), digest) {
				t.Fatal("later overlay clips repeat row")
			}
			if !bytes.Equal(repeatArchiveNativeSHA3735(t, path, next.Volume, next.Gen, p.Logical), digest) {
				t.Fatal("native overlay")
			}
			// Full archive of the real later generation uses compact map if its verified
			// base tree remains ordinary and the exact overlay summary supports it.
			full, _ := makeArchive("overlay-only", both[1:], archRaw, false)
			fh, _, _ := repeatArchiveInspect3735(t, full)
			if fh.Roots[0].PortableMap != archiveVolumeRepeatMap {
				t.Fatal("actual overlay periodic map not selected")
			}
			script = repeatArchivePython3735(t, full, dir, "portable.py")
			if !bytes.Equal(repeatArchivePortableSHA3735(t, script, full, next.Volume, dir), digest) {
				t.Fatal("full overlay independent SHA")
			}
			must(s.VolumeDelete(root.Volume))
			if !bytes.Equal(repeatArchiveNativeSHA3735(t, full, next.Volume, next.Gen, p.Logical), digest) {
				t.Fatal("source-retired exact archive")
			}
		})
	}
}
func TestBacklogNativeRepeatArchiveLegacy3735(t *testing.T) {
	// The binary fixture comes from a separately qualified unchanged DF235 writer.
	b, e := os.ReadFile("/tmp/zs-resume/studies/3736/out/fixture.json")
	if e != nil {
		t.Fatal(e)
	}
	var p struct {
		ArchiveSHA string `json:"archive_sha256"`
		LogicalSHA string `json:"logical_sha256"`
		Volume     string
		Gen        uint64
		Logical    int64
	}
	if e = json.Unmarshal(b, &p); e != nil {
		t.Fatal(e)
	}
	path := "/tmp/zs-resume/studies/3736/out/legacy.zsa"
	raw, e := os.ReadFile(path)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.ArchiveSHA {
		t.Fatal("old wire identity", e)
	}
	v, e := verifyArchives([]string{path})
	if e != nil || len(v) != 1 || v[0].Status != "verified" {
		t.Fatal("old unchanged archive replay", e)
	}
	if fmt.Sprintf("%x", repeatArchiveNativeSHA3735(t, path, p.Volume, p.Gen, p.Logical)) != p.LogicalSHA {
		t.Fatal("old full data")
	}
	dir := t.TempDir()
	old := repeatArchivePython3735(t, path, dir, "old.py")
	newScript := filepath.Join(dir, "new.py")
	if e = os.WriteFile(newScript, []byte(archiveReader), 0600); e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", repeatArchivePortableSHA3735(t, newScript, path, p.Volume, dir)) != p.LogicalSHA {
		t.Fatal("new reader on old archive")
	}
	// Real archive emitted by current candidate from old root, no source repository needed.
	s, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(s)
	var out bytes.Buffer
	if _, e = writeArchive(s, nil, []archiveRoot{{Kind: "volume", ID: p.Volume, Generation: p.Gen}}, &out, archiveOptions{codec: archRaw, workers: 1}); e != nil {
		t.Fatal(e)
	}
	np := filepath.Join(dir, "new.zsa")
	if e = os.WriteFile(np, out.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	hdr, _, _ := repeatArchiveInspect3735(t, np)
	if hdr.Roots[0].PortableMap != archiveVolumeRepeatMap {
		t.Fatal("new compact archive")
	}
	if output, e := exec.Command("python3", old, "list", np).CombinedOutput(); e == nil || !strings.Contains(string(output), "made for a newer reader") {
		t.Fatal("old portable reader did not explicitly refuse new feature", e, string(output))
	}
	if fmt.Sprintf("%x", repeatArchivePortableSHA3735(t, newScript, np, p.Volume, dir)) != p.LogicalSHA {
		t.Fatal("new portable full SHA")
	}
}
func TestBacklogNativeRepeatArchiveGiantPlan3735(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		Logical             int64
		ExternalFull        bool `json:"external_full"`
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, i := range rows {
		if i.ExternalFull {
			continue
		}
		wire, e := os.ReadFile(i.Path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(wire)) != i.WireSHA {
			t.Fatal("source", e)
		}
		pattern, e := hex.DecodeString(i.Pattern)
		if e != nil {
			t.Fatal(e)
		}
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		w, e := s.volumeCreateWriter(i.Logical, VolumeGeometry{})
		if e != nil {
			t.Fatal(e)
		}
		defer w.Close()
		func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern) }()
		if e != nil {
			t.Fatal(e)
		}
		r0 := &VolumeRoot{Volume: w.vol, Gen: 1, Size: i.Logical, Created: time.Now().UTC(), geo: w.view.geo, tree: w.view.tree.ref, Data: w.view.tree.data, Zero: w.view.tree.zero}
		r0.seal()
		r := &VolumeReader{s: s, root: r0, view: w.view}
		p := &archivePlanner{s: s, allowVolumeRepeat: true, num: map[[32]byte]int64{}, metaNum: map[[32]byte]uint32{}, files: map[string]archiveFileRef{}, names: map[string]string{}, groups: map[string]uint32{}, records: newArchiveSpool(archDiscard, 1, archiveBlockBytes/4), catalog: newArchiveSpool(archDiscard, 1, archiveBlockBytes), hdr: archiveHeader{Features: []string{}}, quiet: true}
		defer p.records.wg.Wait()
		defer p.catalog.wg.Wait()
		root := archiveRoot{Kind: "volume", ID: w.vol, Generation: 1}
		if e = p.volumeMapped(&root, r, nil, false); e != nil {
			t.Fatal(e)
		}
		p.number()
		if e = p.volumeMapped(&root, r, nil, true); e != nil {
			t.Fatal(e)
		}
		p.catalog.finish()
		if root.PortableMap != archiveVolumeRepeatMap || !reflect.DeepEqual(p.hdr.Features, []string{archiveVolumeRepeatFeature}) || p.lines > 4 || len(p.data) != 1 || len(p.meta) > 64 {
			t.Fatal("bounded private giant plan", root, p.lines, len(p.data), len(p.meta))
		}
		t.Logf("actual private logical=%d catalog lines=%d data records=%d metadata=%d; no giant archive publication/full hash", i.Logical, p.lines, len(p.data), len(p.meta))
	}
}
