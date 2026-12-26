package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
func TestBacklogOCIZstdPhysical1614(t *testing.T) {
	dir := t.TempDir()
	read := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	base := os.Getenv("ZEROS3_1596_FIXTURES")
	stem := "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	plain := read(filepath.Join(base, stem+".tar"))
	raw := read(filepath.Join(base, stem+".zst"))
	if fmt.Sprintf("%x", sha256.Sum256(plain)) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("pinned public DiffID")
	}
	type item struct {
		name       string
		plain, raw []byte
	}
	items := []item{{"public-chunked", plain, raw}}
	for _, level := range []string{"1", "3", "10", "19"} {
		items = append(items, item{"same-zstd-" + level, plain, zstd1608(t, plain, level)})
	}
	a, b := read("/tmp/zs-base195/zeros3.go"), read("/tmp/zs-base199/zeros3.go")
	p1, p2 := tar1608(t, a, a[:1<<20]), tar1608(t, b, a[:1<<20])
	items = append(items, item{"version-a", p1, zstd1608(t, p1, "3")}, item{"version-b", p2, zstd1608(t, p2, "3")})
	var sameRaw, sameRep, samePolicy, versionRaw, versionRep, versionPolicy []ociCut1608
	canonical := exactCut1608(t, dir, "public-layer.tar", plain)
	sameRep = append(sameRep, canonical)
	keptPlain := false
	var eligible int
	lim := repZSDefaultLimits()
	for _, v := range items {
		var p, units bytes.Buffer
		start := time.Now()
		res, e := repZSParse(bytes.NewReader(v.raw), &p, &units, repZSOptions{repZSLimits: lim})
		parseTime := time.Since(start)
		if e != nil || !bytes.Equal(p.Bytes(), v.plain) {
			t.Fatal("actual exact Zstandard plaintext", v.name, e)
		}
		h := sha256.New()
		start = time.Now()
		n, e := repZSReplay(h, res.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(v.plain), lim)
		replayTime := time.Since(start)
		if e != nil || n != int64(len(v.raw)) || [32]byte(h.Sum(nil)) != sha256.Sum256(v.raw) {
			t.Fatal("actual exact Zstandard whole replay", v.name, e)
		}
		// Explicit reference envelope only. No registry wire kind or parser introduced.
		diff := sha256.Sum256(v.plain)
		rec := append([]byte("ZSZREF01"), diff[:]...)
		for _, n := range []int{len(v.raw), len(v.plain), len(res.Raw), units.Len()} {
			rec = binary.AppendUvarint(rec, uint64(n))
		}
		rec = append(rec, res.Raw...)
		rec = append(rec, units.Bytes()...)
		rawCut := exactCut1608(t, dir, v.name+".blob", v.raw)
		recipeCut := exactCut1608(t, dir, v.name+".ref", rec)
		admit := len(rec) <= min(len(v.raw)/ociReplayShare, ociMaxReplay)
		t.Logf("oci1608 name=%s raw=%d plain=%d frames=%d skip=%d skeleton=%d units=%d recipe=%d ratio=%.4f admit_old_share=%v raw_chunks=%d recipe_chunks=%d parse_ns=%d replay_ns=%d blob=%x diff=%x", v.name, len(v.raw), len(v.plain), res.Stats.Frames, res.Stats.Skippable, len(res.Raw), units.Len(), len(rec), float64(len(rec))/float64(len(v.raw)), admit, len(rawCut.chunks), len(recipeCut.chunks), parseTime.Nanoseconds(), replayTime.Nanoseconds(), sha256.Sum256(v.raw), diff)
		if v.name == "version-a" || v.name == "version-b" {
			pl := exactCut1608(t, dir, v.name+".tar", v.plain)
			versionRaw = append(versionRaw, rawCut)
			versionRep = append(versionRep, pl, recipeCut)
			if admit {
				versionPolicy = append(versionPolicy, pl, recipeCut)
			} else {
				versionPolicy = append(versionPolicy, rawCut)
			}
		} else {
			sameRaw = append(sameRaw, rawCut)
			sameRep = append(sameRep, recipeCut)
			if admit {
				eligible++
				if !keptPlain {
					samePolicy = append(samePolicy, canonical)
					keptPlain = true
				}
				samePolicy = append(samePolicy, recipeCut)
			} else {
				samePolicy = append(samePolicy, rawCut)
			}
		}
	}
	for _, arm := range []struct {
		name  string
		files []ociCut1608
	}{{"same-raw", sameRaw}, {"same-reference-all", sameRep}, {"same-existing-share-policy", samePolicy}, {"versions-raw", versionRaw}, {"versions-reference-all", versionRep}, {"versions-existing-share-policy", versionPolicy}} {
		n, m, k := price1608(t, arm.files)
		t.Logf("oci1608 cost arm=%s unique_native_chunk_bytes=%d native_plan_wire=%d sum=%d unique_chunks=%d same_eligible=%d", arm.name, n, m, n+m, k, eligible)
		if arm.name == "same-raw" || arm.name == "same-reference-all" || arm.name == "versions-raw" || arm.name == "versions-reference-all" {
			physical1614(t, arm.name, arm.files, itemsDigest1614(sameRaw, versionRaw))
		}
	}
	// Actual accepted gzip recipe control on the same independently verified tar.
	var g bytes.Buffer
	z := gzip.NewWriter(&g)
	z.Write(plain)
	z.Close()
	var gp bytes.Buffer
	r, e := ociAnalyze(bytes.NewReader(g.Bytes()), int64(g.Len()), &gp, 2)
	if e != nil {
		t.Fatal(e)
	}
	if r != nil {
		h := sha256.New()
		if e = r.rebuild(h, bytes.NewReader(gp.Bytes()), 2); e != nil || [32]byte(h.Sum(nil)) != sha256.Sum256(g.Bytes()) {
			t.Fatal("existing gzip native exact", e)
		}
		t.Logf("oci1608 gzip control raw=%d native_recipe=%d exact=true", g.Len(), len(r.encode()))
	} else {
		t.Logf("oci1608 gzip control raw=%d stock recipe held", g.Len())
	}
}

// Digest identities of the actual compressed inputs, separate from the
// representation reference envelope and native tree file commitments.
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

func physical1614(t *testing.T, arm string, files []ociCut1608, inputs map[string][32]byte) {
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
	t.Logf("oci1614 arm=%s native_files=%d unique_chunks=%d baseline_logical=%d baseline_alloc=%d initial_logical=%d initial_alloc=%d settled_logical=%d settled_alloc=%d ingest_ns=%d maintenance_ns=%d exact_reopened=true", arm, len(files), len(seen), baseLogical, baseAllocated, logical-baseLogical, allocated-baseAllocated, finalLogical-baseLogical, finalAllocated-baseAllocated, ingest.Nanoseconds(), maintenance.Nanoseconds())
}
