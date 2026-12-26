package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ociCut1608 struct {
	file   ociFile
	chunks map[[32]byte]ociSrc
}

func exactCut1608(t *testing.T, dir, name string, raw []byte) ociCut1608 {
	t.Helper()
	p := filepath.Join(dir, name)
	if e := os.WriteFile(p, raw, 0600); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	id := sha256.Sum256(raw)
	file, src, e := ociCut(f, int64(len(raw)), id, "reference/"+name)
	if e != nil {
		t.Fatal(e)
	}
	if file.how == ociInline {
		if !bytes.Equal(file.data, raw) {
			t.Fatal("inline exact")
		}
		return ociCut1608{file, src}
	}
	data := make(map[[32]byte][]byte, len(src))
	for k, v := range src {
		b, e := v.read(f)
		if e != nil || sha256.Sum256(b) != k || int64(len(b)) != v.n {
			t.Fatal("actual native chunk proof", e)
		}
		data[k] = b
	}
	h := sha256.New()
	var n int64
	zero := make([]byte, 64<<10)
	for _, p := range file.pieces {
		n += p.n
		if p.chunk < 0 {
			for left := p.n; left > 0; {
				k := min(left, int64(len(zero)))
				h.Write(zero[:k])
				left -= k
			}
		} else {
			v := data[file.chunks[p.chunk].sum]
			if p.off < 0 || p.n < 0 || p.off+p.n > int64(len(v)) {
				t.Fatal("piece geometry")
			}
			h.Write(v[p.off : p.off+p.n])
		}
	}
	if n != int64(len(raw)) || [32]byte(h.Sum(nil)) != id {
		t.Fatal("exact complete native cut", name, n)
	}
	return ociCut1608{file, src}
}
func price1608(t *testing.T, files []ociCut1608) (int64, int64, int) {
	all := map[[32]byte]int64{}
	set := ociSet{}
	for _, v := range files {
		set.files = append(set.files, v.file)
		for k, x := range v.chunks {
			if n, ok := all[k]; ok && n != x.n {
				t.Fatal("digest geometry")
			}
			all[k] = x.n
		}
	}
	var n int64
	for _, v := range all {
		n += v
	}
	wire := set.encode()
	if x, e := parseOCISet(wire); e != nil || len(x.files) != len(files) {
		t.Fatal("native file-plan metadata", e)
	}
	return n, int64(len(wire)), len(all)
}
func zstd1608(t *testing.T, p []byte, level string) []byte {
	t.Helper()
	c := exec.Command("zstd", "-q", "-c", "-"+level)
	c.Stdin = bytes.NewReader(p)
	raw, e := c.Output()
	if e != nil {
		t.Fatal("fixture compressor", e)
	}
	return raw
}
func tar1608(t *testing.T, owner, common []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, v := range []struct {
		name string
		p    []byte
	}{{"usr/src/zeros3.go", owner}, {"usr/src/shared.go", common}} {
		if e := w.WriteHeader(&tar.Header{Name: v.name, Size: int64(len(v.p)), Mode: 0644, Typeflag: tar.TypeReg}); e != nil {
			t.Fatal(e)
		}
		if _, e := w.Write(v.p); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func itemsDigest1614(a, b []ociCut1608) map[string][32]byte {
	out := map[string][32]byte{}
	for _, group := range [][]ociCut1608{a, b} {
		for _, x := range group {
			out[strings.TrimSuffix(x.file.path, ".blob")] = x.file.sum
		}
	}
	return out
}

func alloc1614(dir string) (int64, int64, error) {
	var logical, allocated int64
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if st, ok := i.Sys().(*syscall.Stat_t); ok {
			allocated += st.Blocks * 512
		}
		if i.Mode().IsRegular() {
			logical += i.Size()
		}
		return nil
	})
	return logical, allocated, err
}

func physical1614(t *testing.T, arm string, files []ociCut1608, inputs map[string][32]byte) (int64, time.Duration) {
	t.Helper()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	root, err := s.FileTreeCreate()
	if err != nil {
		t.Fatal(err)
	}
	baseLogical, baseAllocated, err := alloc1614(dir)
	if err != nil {
		t.Fatal(err)
	}
	set := ociSet{gen: root.Gen, commit: root.commit}
	seen := map[[32]byte]bool{}
	now := time.Now()
	for _, f := range files {
		set.files = append(set.files, f.file)
		for id, x := range f.chunks {
			if seen[id] {
				continue
			}
			seen[id] = true
			fd, e := os.Open(x.path)
			if e != nil {
				t.Fatal(e)
			}
			body, e := x.read(fd)
			fd.Close()
			if e != nil || sha256.Sum256(body) != id || int64(len(body)) != x.n {
				t.Fatal("actual cut proof", e)
			}
			if _, e = s.casWriteSum(id, body); e != nil {
				t.Fatal(e)
			}
		}
	}
	got, err := s.ociCommit(root.Tree, &set, 0)
	if err != nil || got.Status != "committed" {
		t.Fatal("native commit reference files", got.Status, err)
	}
	ingest := time.Since(now)
	check := func(s *Store) {
		rd, e := s.FileTreeOpenReader(root.Tree, 0)
		if e != nil {
			t.Fatal(e)
		}
		defer rd.Close()
		bodies := map[string][]byte{}
		for _, want := range set.files {
			f, e := rd.Open(want.path)
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, want.size)
			n, e := f.ReadAt(b, 0)
			if e != nil || int64(n) != want.size || sha256.Sum256(b) != want.sum {
				t.Fatal("native exact file reopen", want.path, n, e)
			}
			bodies[want.path] = b
		}
		// Exact original replay from the persisted reference files, not
		// the input plaintext buffers. These are test-only envelopes.
		for name, raw := range bodies {
			if !strings.HasSuffix(name, ".ref") {
				continue
			}
			if len(raw) < 40 || string(raw[:8]) != "ZSZREF01" {
				t.Fatal("reference header")
			}
			var diff [32]byte
			copy(diff[:], raw[8:40])
			p := raw[40:]
			var lens [4]int
			for i := range lens {
				n, k := binary.Uvarint(p)
				if k <= 0 || n > 1<<30 {
					t.Fatal("reference length")
				}
				lens[i] = int(n)
				p = p[k:]
			}
			if len(p) != lens[2]+lens[3] {
				t.Fatal("reference bounds")
			}
			var plain []byte
			for _, b := range bodies {
				if len(b) == lens[1] && sha256.Sum256(b) == diff {
					plain = b
					break
				}
			}
			if plain == nil {
				t.Fatal("native plain missing")
			}
			h := sha256.New()
			n, e := repZSReplay(h, p[:lens[2]], bytes.NewReader(p[lens[2]:]), bytes.NewReader(plain), repZSDefaultLimits())
			want := inputs[strings.TrimSuffix(name, ".ref")]
			if e != nil || n != int64(lens[0]) || [32]byte(h.Sum(nil)) != want {
				t.Fatal("native persisted original", name, n, e)
			}
		}
		rep, e := s.Verify(true)
		if e != nil || !rep.OK() {
			t.Fatal("native deep", e, rep.Issues)
		}
	}
	check(s)
	logical, allocated, err := alloc1614(dir)
	if err != nil {
		t.Fatal(err)
	}
	now = time.Now()
	rr, err := s.reachabilityScan(false, nil)
	if err != nil || !rr.OK() {
		t.Fatal("native roots", err, rr.Issues)
	}
	_, err = s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	if err != nil {
		t.Fatal(err)
	}
	rr, err = s.reachabilityScan(false, nil)
	if err != nil || !rr.OK() {
		t.Fatal("native roots after repack", err)
	}
	_, err = s.compactLive(rr.liveSet(), compactOptions{TargetBytes: 1 << 20, MinBytes: (1 << 20) / packMinFraction, Compress: true, Layout: layoutLocality})
	if err != nil {
		t.Fatal(err)
	}
	maintenance := time.Since(now)
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	finalLogical, finalAllocated, err := alloc1614(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	check(s)
	cost1652(t, s, root.Tree, set.files, inputs, arm)
	t.Logf("oci1614 arm=%s native_files=%d unique_chunks=%d baseline_logical=%d baseline_alloc=%d initial_logical=%d initial_alloc=%d settled_logical=%d settled_alloc=%d ingest_ns=%d maintenance_ns=%d exact_reopened=true", arm, len(files), len(seen), baseLogical, baseAllocated, logical-baseLogical, allocated-baseAllocated, finalLogical-baseLogical, finalAllocated-baseAllocated, ingest.Nanoseconds(), maintenance.Nanoseconds())
	return finalAllocated - baseAllocated, maintenance
}

func TestBacklogOCIReplayReadCost1652(t *testing.T) {
	dir := t.TempDir()
	p := os.Getenv("ZEROS3_1596_FIXTURES")
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	const stem = "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	plain := read(filepath.Join(p, stem+".tar"))
	pub := read(filepath.Join(p, stem+".zst"))
	if fmt.Sprintf("%x", sha256.Sum256(pub)) != stem || fmt.Sprintf("%x", sha256.Sum256(plain)) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("public identity")
	}
	source := read("/tmp/zs-base199/zeros3.go")
	other := tar1608(t, source, source[:1<<20])
	for _, family := range []struct {
		name       string
		plain, pub []byte
		levels     []string
	}{{"alpine", plain, pub, []string{"1", "3", "10", "19"}}, {"source-tar", other, nil, []string{"1", "3", "10"}}} {
		type item struct {
			name string
			raw  []byte
		}
		var items []item
		if family.pub != nil {
			items = append(items, item{family.name + "-original", family.pub})
		}
		for _, lv := range family.levels {
			items = append(items, item{family.name + "-" + lv, zstd1608(t, family.plain, lv)})
		}
		var raws, recipes []ociCut1608
		base := exactCut1608(t, dir, family.name+"-plain.tar", family.plain)
		inputs := map[string][32]byte{}
		lim := repZSDefaultLimits()
		for _, v := range items {
			var out, units bytes.Buffer
			res, e := repZSParse(bytes.NewReader(v.raw), &out, &units, repZSOptions{repZSLimits: lim})
			if e != nil || !bytes.Equal(out.Bytes(), family.plain) {
				t.Fatal("actual native parse", v.name, e)
			}
			h := sha256.New()
			n, e := repZSReplay(h, res.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(family.plain), lim)
			if e != nil || n != int64(len(v.raw)) || [32]byte(h.Sum(nil)) != sha256.Sum256(v.raw) {
				t.Fatal("actual native replay", v.name, e)
			}
			diff := sha256.Sum256(family.plain)
			rec := append([]byte("ZSZREF01"), diff[:]...)
			for _, n := range []int{len(v.raw), len(family.plain), len(res.Raw), units.Len()} {
				rec = binary.AppendUvarint(rec, uint64(n))
			}
			rec = append(rec, res.Raw...)
			rec = append(rec, units.Bytes()...)
			rr := exactCut1608(t, dir, v.name+".blob", v.raw)
			rp := exactCut1608(t, dir, v.name+".ref", rec)
			raws = append(raws, rr)
			recipes = append(recipes, rp)
			inputs[strings.TrimSuffix(rp.file.path, ".ref")] = sha256.Sum256(v.raw)
		}
		for _, n := range []int{2} {
			if n < 2 {
				continue
			}
			baseRaw, rawTime := physical1614(t, fmt.Sprintf("%s-%d-raw", family.name, n), raws[:n], inputs)
			all := append([]ociCut1608{base}, recipes[:n]...)
			baseRef, refTime := physical1614(t, fmt.Sprintf("%s-%d-ref", family.name, n), all, inputs)
			t.Logf("cohort1641 family=%s n=%d native_alloc_raw=%d native_alloc_ref=%d ratio=%.5f maintenance_ratio=%.5f", family.name, n, baseRaw, baseRef, float64(baseRef)/float64(baseRaw), float64(refTime)/float64(rawTime))
			if n == len(items) && n > 2 {
				// Mixed cohort: two smallest raw replay recipes plus untouched
				// remaining original blobs. Preserve exact original identities.
				idx := make([]int, n)
				for i := range idx {
					idx[i] = i
				}
				slices.SortFunc(idx, func(i, j int) int {
					if recipes[i].file.size < recipes[j].file.size {
						return -1
					}
					if recipes[i].file.size > recipes[j].file.size {
						return 1
					}
					return i - j
				})
				is := map[int]bool{idx[0]: true, idx[1]: true}
				mix := []ociCut1608{base}
				for i := range raws {
					if is[i] {
						mix = append(mix, recipes[i])
					} else {
						mix = append(mix, raws[i])
					}
				}
				m, mTime := physical1614(t, fmt.Sprintf("%s-%d-mixed", family.name, n), mix, inputs)
				t.Logf("cohort1641 family=%s mixed selected=%v native_alloc=%d ratio=%.5f maintenance_ratio=%.5f", family.name, idx[:2], m, float64(m)/float64(baseRaw), float64(mTime)/float64(rawTime))
			}
		}
	}
}

type sampleWriter1652 struct {
	pos, lo, hi int64
	selected    []byte
	h           io.Writer
}

func (w *sampleWriter1652) Write(b []byte) (int, error) {
	n, e := w.h.Write(b)
	if e != nil || n != len(b) {
		return n, e
	}
	l, h := max(w.lo, w.pos), min(w.hi, w.pos+int64(len(b)))
	if h > l {
		w.selected = append(w.selected, b[l-w.pos:h-w.pos]...)
	}
	w.pos += int64(len(b))
	return len(b), nil
}
func cost1652(t *testing.T, s *Store, tree string, files []ociFile, inputs map[string][32]byte, arm string) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	r, e := s.FileTreeOpenReader(tree, 0)
	ok(e)
	defer r.Close()
	var base *ociFile
	for i := range files {
		if strings.HasSuffix(files[i].path, ".tar") {
			base = &files[i]
			break
		}
	}
	read := func(f *ociFile, off, n int64) []byte {
		rd, e := r.Open(f.path)
		ok(e)
		b := make([]byte, n)
		z, e := rd.ReadAt(b, off)
		ok(e)
		if int64(z) != n {
			t.Fatal("native read short")
		}
		return b
	}
	for _, f := range files {
		if strings.HasSuffix(f.path, ".tar") {
			continue
		}
		isRef := strings.HasSuffix(f.path, ".ref")
		var whole [32]byte
		var length int64
		var expected []byte
		if isRef {
			q := read(&f, 0, f.size)
			p := q[40:]
			length, _ = readVar1652(&p)
			whole = inputs[strings.TrimSuffix(f.path, ".ref")]
		} else {
			whole = f.sum
			length = f.size
		}
		lo, hi := length/2, min(length, length/2+4096)
		for trial := 0; trial < 4; trial++ {
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			begin := time.Now()
			var result []byte
			var nbytes int64
			if isRef {
				raw := read(&f, 0, f.size)
				plain := read(base, 0, base.size)
				nbytes = f.size + base.size
				if len(raw) < 40 || string(raw[:8]) != "ZSZREF01" || sha256.Sum256(plain) != [32]byte(raw[8:40]) {
					t.Fatal("reference proof")
				}
				p := raw[40:]
				var lens [4]int64
				for i := range lens {
					lens[i], e = readVar1652(&p)
					ok(e)
				}
				if lens[0] != length || lens[1] != int64(len(plain)) || lens[2]+lens[3] != int64(len(p)) {
					t.Fatal("reference bounds")
				}
				h := sha256.New()
				out := &sampleWriter1652{lo: lo, hi: hi, h: h}
				n, e := repZSReplay(out, p[:lens[2]], bytes.NewReader(p[lens[2]:]), bytes.NewReader(plain), repZSDefaultLimits())
				ok(e)
				if n != length || [32]byte(h.Sum(nil)) != whole || int64(len(out.selected)) != hi-lo {
					t.Fatal("whole replay proof")
				}
				result = out.selected
			} else {
				result = read(&f, lo, hi-lo)
				nbytes = hi - lo
			}
			elapsed := time.Since(begin)
			runtime.ReadMemStats(&b)
			if trial == 0 {
				expected = bytes.Clone(result)
			}
			if !bytes.Equal(result, expected) {
				t.Fatal("native repeated range changed")
			}
			t.Logf("read1652 arm=%s file=%s trial=%d input_logical=%d selected=%d ns=%d alloc=%d range_sha=%x", arm, f.path, trial, nbytes, len(result), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, sha256.Sum256(result))
		}
	}
}
func readVar1652(p *[]byte) (int64, error) {
	n, k := binary.Uvarint(*p)
	if k <= 0 || n > 1<<30 {
		return 0, fmt.Errorf("length")
	}
	*p = (*p)[k:]
	return int64(n), nil
}
