package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df148Small shrinks the map's bounds beside df140Small's, so that small volumes reach split nodes, patches of both
// kinds, partial folds and rests of extents.
func df148Small(t *testing.T, nodeRows, patchDiv, shrinkDiv int) {
	t.Helper()
	a, b, c := volNodeRows, volPatchDiv, volShrinkDiv
	volNodeRows, volPatchDiv, volShrinkDiv = nodeRows, patchDiv, shrinkDiv
	t.Cleanup(func() { volNodeRows, volPatchDiv, volShrinkDiv = a, b, c })
}

func df148Rand(rng *rand.Rand, n int) []byte {
	p := make([]byte, n)
	for i := range p {
		p[i] = byte(rng.Uint32())
	}
	return p
}

// TestDF148ExtentsDifferential: every generation of a random history equals the byte oracle through the engine's
// reader and the independent one, for all forms a map can take, and deletion plus gc leave exactly what is named.
func TestDF148ExtentsDifferential(t *testing.T) {
	for i, c := range []struct {
		geo                           VolumeGeometry
		rows, nodeRows, patch, shrink int
		stage                         int64
	}{
		{VolumeGeometry{4096, 16}, 30, 12, 2, 4, 32 << 20},
		{VolumeGeometry{4096, 16}, 0, 20, 4, 2, 64 << 10},
		{VolumeGeometry{8192, 32}, 60, 40, 3, 1, 512 << 10},
		{VolumeGeometry{4096, 64}, 16, 256, 4, 0, 32 << 20},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			df140Small(t, c.rows, c.stage, 1<<16)
			df148Small(t, c.nodeRows, c.patch, c.shrink)
			dir := t.TempDir()
			s := OpenStoreT(t, dir)
			rng := rand.New(rand.NewPCG(148, uint64(i)))
			bs := int64(c.geo.Block)
			size := bs * 900
			r, err := s.VolumeCreate(size, c.geo)
			mustOK(t, err)
			w, err := s.VolumeOpenWriter(r.Volume, 0)
			mustOK(t, err)
			m := df140Model{make([]byte, size), make([]byte, size/bs), bs}
			want := map[uint64]df140Model{}
			var st VolumeCommitStats
			forms, parts, at := 0, 0, int64(0)
			for step := range 50 {
				write := func(p []byte, off int64) {
					_, err := w.WriteAt(p, off)
					mustOK(t, err)
					m.write(p, off)
				}
				if n := bs * 40; int64(len(m.data)) >= n {
					switch rng.IntN(5) {
					case 3: // all blocks of a map node
						span := bs * int64(c.geo.Fanout)
						if at := rng.Int64N(int64(len(m.data))/span+1) * span; at+span <= int64(len(m.data)) {
							mustOK(t, w.Discard(at, span))
							m.clear(at, span, 0)
						}
					case 0: // a long write
						at = rng.Int64N(int64(len(m.data))-n+1) / bs * bs
						write(df148Rand(rng, int(n)), at)
					case 1: // the last one again, with one byte changed
						if at+n <= int64(len(m.data)) {
							p := bytes.Clone(m.data[at : at+n])
							p[rng.IntN(len(p))] ^= 0x55
							write(p, at)
						}
					case 2: // most blocks of it, one at a time
						for b := range int64(40) {
							if at+n <= int64(len(m.data)) && b%8 != 5 {
								write(df148Rand(rng, int(bs)), at+b*bs)
								if b%4 == 0 {
									h, err := w.Commit()
									mustOK(t, err)
									st.Restored += w.LastCommit().Restored
									want[h.Gen] = m.clone()
								}
							}
						}
					}
				}
				for range rng.IntN(10) {
					df140Step(t, w, &m, rng, bs*1400)
				}
				h, err := w.Commit()
				mustOK(t, err)
				l := w.LastCommit()
				st.Unchanged, st.Restored = st.Unchanged+l.Unchanged, st.Restored+l.Restored
				want[h.Gen] = m.clone()
				df140Check(t, s, r.Volume, h.Gen, m, rng)
				ref := df140Read(t, s, r.Volume, h.Gen, map[[32]byte]int{}, nil)
				forms, parts = forms|ref.v2, parts+ref.parts
				if step%9 == 8 {
					mustOK(t, w.Close())
					mustOK(t, s.Close())
					s = OpenStoreT(t, dir)
					w, err = s.VolumeOpenWriter(r.Volume, h.Gen)
					mustOK(t, err)
				}
			}
			t.Logf("node forms %04b, %d blocks in larger chunks, %d unchanged, %d stored again", forms, parts, st.Unchanged, st.Restored)
			if forms&1 == 0 || parts == 0 || st.Unchanged == 0 || (st.Restored > 0) != (c.shrink > 0) || i < 2 && forms != 15 {
				t.Fatal("the fixture misses a path")
			}
			head := w.Head().Gen
			mustOK(t, w.Close())
			for g := range want {
				if g != head && rng.IntN(3) > 0 {
					mustOK(t, s.VolumeDeleteGeneration(r.Volume, g))
					delete(want, g)
				}
			}
			if _, kept := want[1]; !kept { // the empty volume, unless the loop has deleted it
				if err := s.VolumeDeleteGeneration(r.Volume, 1); err != nil && !errors.Is(err, errNoSuchVolume) {
					t.Fatal(err)
				}
			}
			mustOK(t, s.Close())
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			_, err = repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99, Compress: true, Recompress: true})
			mustOK(t, err)
			s = OpenStoreT(t, dir)
			for g, x := range want {
				df140Check(t, s, r.Volume, g, x, rng)
			}
			if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}
}

// df148V1 stores a volume as the first format has it (version 1 root, ZVN1 nodes of 16 blocks and children, one ZVR1
// run) with an encoder of its own: the tree maps data's nonzero blocks, the run writes over and discards some.
func df148V1(t *testing.T, s *Store, vol string, data []byte, over map[int][]byte) []byte {
	t.Helper()
	le := binary.LittleEndian
	put := func(b []byte) [32]byte {
		sum := sha256.Sum256(b)
		var st VolumeCommitStats
		k := s.newVolSink(int64(len(b)), &st)
		mustOK(t, k.put(sum, b, true))
		mustOK(t, k.flush())
		return sum
	}
	type child struct {
		sum      [32]byte
		n, d, z  int
		occupied bool
	}
	level := []child{}
	for lo := 0; lo < len(data); lo += 16 * 4096 {
		b := append([]byte("ZVN1\x00\x0c\x04\x00"), 0, 0, 0, 0)
		c := child{}
		for i := range 16 {
			x := data[lo+i*4096:][:4096]
			if i%5 == 4 && volIsZero(x) { // some zeros are explicit
				b[10+i/8] |= 1 << (i % 8)
				c.z++
			} else if !volIsZero(x) {
				b[8+i/8] |= 1 << (i % 8)
				sum := put(x)
				b = append(b, sum[:]...)
				c.d++
			}
		}
		if c.d+c.z > 0 {
			c.sum, c.n, c.occupied = put(b), len(b), true
		}
		level = append(level, c)
	}
	depth := 0
	for len(level) > 1 {
		depth++
		up := []child{}
		for lo := 0; lo < len(level); lo += 16 {
			b := append([]byte{'Z', 'V', 'N', '1', byte(depth), 12, 4, 0}, 0, 0)
			p := child{}
			for i, c := range level[lo:min(lo+16, len(level))] {
				if c.occupied {
					b[8+i/8] |= 1 << (i % 8)
					b = append(b, c.sum[:]...)
					b = le.AppendUint32(b, uint32(c.n))
					b = append(b, le.AppendUint64(nil, uint64(c.d))[:6]...)
					b = append(b, le.AppendUint64(nil, uint64(c.z))[:6]...)
					p.d, p.z = p.d+c.d, p.z+c.z
				}
			}
			p.sum, p.n, p.occupied = put(b), len(b), true
			up = append(up, p)
		}
		level = up
	}
	run := le.AppendUint32([]byte("ZVR1\x0c\x04\x00\x00"), uint32(len(over)))
	at := 0
	for b := range len(data) / 4096 {
		x, ok := over[b]
		if !ok {
			continue
		}
		run = binary.AppendUvarint(run, uint64(b-at))
		if x == nil {
			run = binary.AppendUvarint(run, 0)
		} else {
			run = binary.AppendUvarint(run, 2)
			sum := put(x)
			run = append(run, sum[:]...)
		}
		at = b + 1
	}
	rsum, top := put(run), level[0]
	r := append([]byte("ZS3VROOT"), 1, 0, 12, 4, 0, 0, 0, 0)
	id, _ := hex.DecodeString(strings.ReplaceAll(vol, "-", ""))
	r = append(r, id...)
	r = le.AppendUint64(r, 1)
	r = le.AppendUint64(r, uint64(len(data)))
	r = le.AppendUint64(r, uint64(time.Now().UnixNano()))
	r = append(r, make([]byte, 8+32+16+8+32)...)
	r = append(r, top.sum[:]...)
	r = append(le.AppendUint32(r, uint32(top.n)), byte(depth))
	r = le.AppendUint64(r, uint64(top.d))
	r = le.AppendUint64(r, uint64(top.z))
	r = le.AppendUint32(r, 1)
	r = append(r, rsum[:]...)
	r = append(le.AppendUint32(r, uint32(len(run))), 0xff)
	r = le.AppendUint32(r, uint32(len(over)))
	r = le.AppendUint32(r, crc32.Checksum(r, crc32.MakeTable(crc32.Castagnoli)))
	mustOK(t, s.ensureFeature("volumes"))
	mustOK(t, os.MkdirAll(filepath.Join(s.root, "volumes", vol), 0o755))
	mustOK(t, os.WriteFile(filepath.Join(s.root, "volumes", vol, "0000000000000001.zvr"), r, 0o644))
	return r
}

// TestDF148ReadsFirstFormat: volumes of the first format stay readable, exportable and forkable as they are; the first
// commit on one raises the feature and may patch its nodes, and the old generation stays exact beside the new ones.
func TestDF148ReadsFirstFormat(t *testing.T) {
	df140Small(t, 0, 32<<20, 1<<16) // every commit folds, so it edits the old nodes
	df148Small(t, 16, 2, 4)
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	rng := rand.New(rand.NewPCG(148, 50))
	const vol = "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"
	data := make([]byte, 700*4096/(16*4096)*(16*4096))
	for lo := 0; lo+90000 < len(data); lo += 200000 {
		copy(data[lo/4096*4096:], df148Rand(rng, 90000))
	}
	over := map[int][]byte{3: df148Rand(rng, 4096), 4: nil, 5: df148Rand(rng, 4096), 333: df148Rand(rng, 4096)}
	raw := df148V1(t, s, vol, data, over)
	for b, x := range over {
		clear(data[b*4096 : (b+1)*4096])
		copy(data[b*4096:], x)
	}
	want := map[uint64][]byte{1: bytes.Clone(data)}
	df140Exact(t, s, vol, want)
	hasExt := func(s *Store) bool { return slices.Contains(s.formatSnapshot().Features, volExtFeature) }
	f, err := s.VolumeFork(vol, 1)
	mustOK(t, err)
	df140Exact(t, s, f.Volume, want)
	var bundle bytes.Buffer
	_, err = s.VolumeBundleExport(vol, 1, 0, &bundle)
	mustOK(t, err)
	d := OpenStoreT(t, t.TempDir())
	_, err = d.VolumeBundleImport(bytes.NewReader(bundle.Bytes()), false)
	mustOK(t, err)
	df140Exact(t, d, vol, want)
	if b, err := os.ReadFile(d.volPath(vol, 1)); err != nil || !bytes.Equal(b, raw) || hasExt(s) || hasExt(d) || f.ver != 1 {
		t.Fatalf("an old generation was rewritten (%v), or needs the new feature: %v %v", err, hasExt(s), hasExt(d))
	}
	w, err := s.VolumeOpenWriter(vol, 1)
	mustOK(t, err)
	forms := 0
	for i := range 12 {
		n := 4096 * (1 + i%4*7)
		p := df148Rand(rng, n)
		off := rng.IntN(len(data) - n)
		_, err := w.WriteAt(p, int64(off))
		mustOK(t, err)
		copy(data[off:], p)
		if i == 1 { // early, alone in its commit: a patch that takes a child away
			_, err := w.Commit()
			mustOK(t, err)
			want[w.Head().Gen] = bytes.Clone(data)
			mustOK(t, w.Discard(16*4096, 16*4096))
			clear(data[16*4096 : 32*4096])
		}
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = bytes.Clone(data)
		forms |= df140Read(t, s, vol, h.Gen, map[[32]byte]int{}, nil).v2
	}
	mustOK(t, w.Close())
	if !hasExt(s) || forms&12 != 12 {
		t.Fatalf("feature %v, forms %04b: no old node was patched", hasExt(s), forms)
	}
	df140Exact(t, s, vol, want)
	for g := uint64(2); g < 15; g++ { // a replica that holds only the old generation takes the new ones
		var b bytes.Buffer
		_, err := s.VolumeBundleExport(vol, g, g-1, &b)
		mustOK(t, err)
		_, err = d.VolumeBundleImport(&b, false)
		mustOK(t, err)
	}
	df140Exact(t, d, vol, want)
	for _, gens := range [][]uint64{{14}, {5, 14}} { // a patched map alone, and over a base many patches older
		x, base := OpenStoreT(t, t.TempDir()), uint64(0)
		for _, g := range gens {
			var b bytes.Buffer
			_, err := s.VolumeBundleExport(vol, g, base, &b)
			mustOK(t, err)
			_, err = x.VolumeBundleImport(&b, false)
			mustOK(t, err)
			df140Exact(t, x, vol, map[uint64][]byte{g: want[g]})
			base = g
		}
		if res, err := x.Verify(true); err != nil || !res.OK() {
			t.Fatalf("verify: %v %+v", err, res)
		}
	}
	for _, x := range []*Store{s, d} {
		if res, err := x.Verify(true); err != nil || !res.OK() {
			t.Fatalf("verify: %v %+v", err, res)
		}
	}
	// The engine before this format refuses the store by its feature. DF148_OLD_ENGINE names its binary.
	if old := os.Getenv("DF148_OLD_ENGINE"); old != "" {
		t.Run("written by it", func(t *testing.T) { df148OldEngine(t, old) })
		mustOK(t, s.Close())
		if out, err := exec.Command(old, "verify", "-store", dir).CombinedOutput(); err == nil || !strings.Contains(string(out), volExtFeature) {
			t.Fatalf("the old engine did not refuse: %v\n%s", err, out)
		}
	}
}

// df148OldEngine: a volume that the binary old, the engine before this format, wrote by its own command line reads,
// takes commits, and keeps every old generation.
func df148OldEngine(t *testing.T, old string) {
	dir, img := t.TempDir(), filepath.Join(t.TempDir(), "img")
	rng := rand.New(rand.NewPCG(148, 51))
	data := make([]byte, 24<<20)
	for i := range 40 {
		copy(data[i*600000:], df148Rand(rng, 1+rng.IntN(300000)))
	}
	mustOK(t, os.WriteFile(img, data, 0o644))
	run := func(in []byte, args ...string) []byte {
		t.Helper()
		c := exec.Command(old, append([]string{"volume", args[0], "-store", dir}, args[1:]...)...)
		c.Stdin = bytes.NewReader(in)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	run(nil, "import", img)
	s := OpenStoreT(t, dir)
	vols, err := s.Volumes()
	mustOK(t, err)
	mustOK(t, s.Close())
	want := map[uint64][]byte{1: bytes.Clone(data)}
	for g := uint64(2); g < 6; g++ {
		p, off := df148Rand(rng, 1+rng.IntN(200000)), rng.IntN(len(data)-200000)
		run(p, "write", "-offset", fmt.Sprint(off), vols[0])
		copy(data[off:], p)
		want[g] = bytes.Clone(data)
	}
	s = OpenStoreT(t, dir)
	w, err := s.VolumeOpenWriter(vols[0], 5)
	mustOK(t, err)
	for range 6 {
		for range 300 {
			off := rng.IntN(len(data)-4096) &^ 4095
			p := df148Rand(rng, 4096)
			_, err := w.WriteAt(p, int64(off))
			mustOK(t, err)
			copy(data[off:], p)
		}
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = bytes.Clone(data)
	}
	mustOK(t, w.Close())
	df140Exact(t, s, vols[0], want)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// TestDF148WriteOverDamage: blocks whose stored bytes are damaged can still be written over, although a long write
// compares with them and a fold stores the rest of their extent again.
func TestDF148WriteOverDamage(t *testing.T) {
	df140Small(t, 0, 32<<20, 1<<16)
	s := newTestStore(t)
	rng := rand.New(rand.NewPCG(148, 90))
	img := df148Rand(rng, 40*4096)
	r, err := s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{4096, 64})
	mustOK(t, err)
	s.sealSegments()
	for _, d := range df140Read(t, s, r.Volume, 1, map[[32]byte]int{}, nil).sums {
		if _, err := s.casRead(d.sum); err == nil {
			df140Damage(t, s, d.sum)
		}
	}
	s.purgeReadCaches()
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	defer w.Close()
	for _, blocks := range [][2]int{{1, 39}, {0, 1}, {39, 40}} { // the last two leave no old block mapped
		p := df148Rand(rng, (blocks[1]-blocks[0])*4096)
		copy(img[blocks[0]*4096:], p)
		_, err := w.WriteAt(p, int64(blocks[0])*4096)
		mustOK(t, err)
		_, err = w.Commit()
		mustOK(t, err)
	}
	df140Exact(t, s, r.Volume, map[uint64][]byte{4: img})
}

// TestDF148GraphAndDamage: marks over split and patched maps stay deltas and count exactly what an independent walk
// counts; a patch keeps its base's bytes but not what it replaced there; a lost base closes deletion, is reported as
// itself, and comes back from a peer.
func TestDF148GraphAndDamage(t *testing.T) {
	df140Small(t, 24, 256<<10, 60)
	df148Small(t, 10, 2, 4)
	df49Verify(t)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	rng := rand.New(rand.NewPCG(148, 60))
	const size = 1200 * 4096
	r, err := s.VolumeCreate(size, VolumeGeometry{4096, 16})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	m := df140Model{make([]byte, size), make([]byte, size/4096), 4096}
	want := map[uint64][]byte{}
	df49Mark(t, s, true)
	for i := range 40 {
		if i%4 == 0 {
			p := df148Rand(rng, 4096*80)
			off := rng.Int64N(int64(len(m.data)-len(p)+1)) &^ 4095
			_, err := w.WriteAt(p, off)
			mustOK(t, err)
			m.write(p, off)
		}
		for range 8 {
			p := df148Rand(rng, 4096)
			off := rng.Int64N(int64(len(m.data)-len(p)+1)) &^ 4095
			_, err := w.WriteAt(p, off)
			mustOK(t, err)
			m.write(p, off)
		}
		h, err := w.Commit()
		mustOK(t, err)
		want[h.Gen] = bytes.Clone(m.data)
		if g := h.Gen - 3; i > 5 && i%3 > 0 {
			if err := s.VolumeDeleteGeneration(r.Volume, g); err == nil {
				delete(want, g)
			}
		}
		rr, rep := df49Mark(t, s, i%11 != 10)
		if want := map[bool]string{true: "delta", false: "audit"}[i%11 != 10]; rep.GraphMark != want || !rr.OK() {
			t.Fatalf("mark %d: %q, want %q; %+v", i, rep.GraphMark, want, rr.Issues)
		}
		df140GraphCheck(t, s, rr, nil)
	}
	if _, err := s.VolumeRootAt(r.Volume, 1); err == nil {
		want[1] = make([]byte, size)
	}
	mustOK(t, w.Close())
	head := w.Head()

	// With a small budget an idle mark reads few nodes, and all of them come round.
	defer func(n int) { volAuditNodes = n }(volAuditNodes)
	volAuditNodes = 4
	nodes, reads, most := len(s.graph.vnodes), 0, 0
	turn := 8
	for turn*volAuditNodes < nodes {
		turn *= 2
	}
	for range turn {
		_, rep := df49Mark(t, s, true)
		if rep.GraphMark != "delta" {
			t.Fatalf("idle mark: %q", rep.GraphMark)
		}
		reads, most = reads+rep.GraphVolumeReads, max(most, rep.GraphVolumeReads)
	}
	if gens := len(want); turn == 8 || reads < nodes || most > 30 {
		t.Fatalf("%d nodes, %d generations: %d marks read %d, at most %d", nodes, gens, turn, reads, most)
	}

	// The first patched node on the head's paths, and its base.
	var patch, base volRef
	var find func(ref volRef)
	find = func(ref volRef) {
		n, err := s.volNode(ref, head.geo)
		mustOK(t, err)
		if n.base.n > 0 {
			patch, base = ref, n.base
		}
		for _, k := range n.kids {
			find(k.ref)
		}
	}
	find(head.tree)
	if base.n == 0 {
		t.Fatal("the fixture's head has no patched node")
	}
	mustOK(t, s.Close())
	peerDir := filepath.Join(t.TempDir(), "peer")
	mustOK(t, exec.Command("cp", "-a", dir, peerDir).Run())
	s = OpenStoreT(t, dir)
	s.sealSegments()
	df140Damage(t, s, base.sum)
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	res, err := s.Verify(false)
	if err != nil || res.OK() || !slices.ContainsFunc(res.Issues, func(i VerifyIssue) bool {
		return strings.Contains(i.Detail, hex.EncodeToString(patch.sum[:])) && strings.Contains(i.Detail, hex.EncodeToString(base.sum[:]))
	}) {
		t.Fatalf("verify with a damaged base: %v %+v", err, res.Issues)
	}
	for _, i := range res.Issues {
		if i.Subject == "chunk "+hex.EncodeToString(patch.sum[:]) {
			t.Fatalf("the patch, which is whole, is called damaged: %+v", i)
		}
	}
	rd, err := s.VolumeOpenReader(r.Volume, 0)
	if err == nil {
		_, err = rd.ReadAt(make([]byte, size), 0)
		rd.Close()
	}
	if err == nil {
		t.Fatal("content under a damaged base was read")
	}
	mustOK(t, s.Close())
	if _, err := gcCollect(dir, true); err == nil {
		t.Fatal("gc ran over a damaged base")
	}
	s = OpenStoreT(t, dir)
	st, err := s.repairFromPeer(repairConfig{Peer: df120Peer(t, peerDir, nil)})
	if err != nil || !st.PostRepairOK || st.Repaired == 0 {
		t.Fatalf("repair: %v %+v", err, st)
	}
	df140Exact(t, s, r.Volume, want)
	mustOK(t, s.Close())

	// A node damaged while the graph counts it is found within one turn, also in the slices only a longer turn has.
	s = b4OpenMaint(t, dir)
	if _, rep := df49Mark(t, s, true); !strings.HasPrefix(rep.GraphMark, "rebuild") {
		t.Fatalf("first mark: %q", rep.GraphMark)
	}
	for turn = 8; turn*volAuditNodes < len(s.graph.vnodes); turn *= 2 {
	}
	var victim [32]byte
	for sum := range s.graph.vnodes {
		if binary.BigEndian.Uint32(sum[:])%uint32(turn) >= 8 {
			victim = sum
		}
	}
	s.sealSegments()
	df140Damage(t, s, victim)
	for i := 0; ; i++ {
		if _, rep := df49Mark(t, s, true); rep.GraphMark != "delta" {
			break
		}
		if i > turn {
			t.Fatalf("%d marks did not read a damaged node", i)
		}
	}
}

// TestDF148ImportObject: a volume made from an object has its bytes, shares its chunks where the store holds them,
// diverges without touching the object, and keeps what it maps when the object is gone.
func TestDF148ImportObject(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(148, 70))
	img := make([]byte, 9<<20+777)
	copy(img, df148Rand(rng, 3<<20))
	copy(img[7<<20:], df148Rand(rng, 2<<20))
	_, err := s.PutObject("b", "disk", img, "", nil)
	mustOK(t, err)
	e, err := s.lookupObject("b", "disk")
	mustOK(t, err)
	man, err := s.readVerifiedManifest(e.manifestUUID, e.manifestSHA256)
	mustOK(t, err)
	present := 0
	for _, c := range man.Chunks {
		sum, _ := hexDigest(c.SHA256)
		if _, err := s.casStat(sum); err == nil {
			present++
		}
	}
	for _, g := range []VolumeGeometry{{}, {16384, 32}} {
		r, err := s.VolumeImportObject("b", "disk", g)
		mustOK(t, err)
		df140Exact(t, s, r.Volume, map[uint64][]byte{1: img})
		ref := df140Read(t, s, r.Volume, 1, map[[32]byte]int{}, nil)
		own, holes := map[[32]byte]int{}, 0
		for _, d := range ref.sums {
			own[d.sum] = d.n
		}
		for _, c := range man.Chunks {
			sum, _ := hexDigest(c.SHA256)
			delete(own, sum)
		}
		for _, k := range ref.state {
			if k == 1 {
				holes++
			}
		}
		stored := 0
		for _, n := range own {
			stored += n
		}
		t.Logf("block %d: %d of %d object chunks present; %d bytes stored again, %d zero blocks", ref.block, present, len(man.Chunks), stored, holes)
		if present == len(man.Chunks) && (stored > len(img)/4 || int64(holes)*ref.block < 3<<20) {
			t.Fatal("the volume does not share the object's chunks")
		}
	}
	if _, err := s.VolumeImportObject("b", "none", VolumeGeometry{}); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("a missing object: %v", err)
	}
	vols, err := s.Volumes()
	mustOK(t, err)
	if len(vols) != 2 {
		t.Fatalf("volumes %v", vols)
	}
	w, err := s.VolumeOpenWriter(vols[0], 0)
	mustOK(t, err)
	next := bytes.Clone(img)
	p := df148Rand(rng, 700001)
	copy(next[1234567:], p)
	_, err = w.WriteAt(p, 1234567)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	if _, got, err := s.GetObject("b", "disk"); err != nil || !bytes.Equal(got, img) {
		t.Fatalf("the object changed: %v", err)
	}
	mustOK(t, s.DeleteObject("b", "disk"))
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s = OpenStoreT(t, dir)
	df140Exact(t, s, vols[0], map[uint64][]byte{1: img, 2: next})
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}
}

// TestDF148Compact: compaction stores sparse extents again as a generation with the same bytes, frees the old ones
// once their generations are gone, and leaves chunks alone that something else keeps.
func TestDF148Compact(t *testing.T) {
	df148Small(t, 256, 4, 0) // leave the rests of extents to the compaction
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	rng := rand.New(rand.NewPCG(148, 80))
	img := df148Rand(rng, 8<<20+100)
	r, err := s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{})
	mustOK(t, err)
	w, err := s.VolumeOpenWriter(r.Volume, 0)
	mustOK(t, err)
	for b := range len(img) / 4096 { // three of four blocks, one at a time in no order
		if b = b * 1021 % (len(img) / 4096); b%4 != 1 {
			p := df148Rand(rng, 4096)
			copy(img[b*4096:], p)
			_, err := w.WriteAt(p, int64(b)*4096)
			mustOK(t, err)
		}
	}
	h, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	used := func() (n int64) {
		t.Helper()
		_, err := s.VolumeRetain(r.Volume, 1)
		mustOK(t, err)
		mustOK(t, s.Close())
		_, err = gcCollect(dir, true)
		mustOK(t, err)
		_, err = repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99})
		mustOK(t, err)
		for _, size := range df140Files(t, dir) {
			n += size
		}
		s = OpenStoreT(t, dir)
		return n
	}
	f, err := s.VolumeFork(r.Volume, h.Gen)
	mustOK(t, err)
	if res, err := s.VolumeCompact(r.Volume, 50); err != nil || res.Extents != 0 || res.InUse == 0 || res.Root.Gen != h.Gen {
		t.Fatalf("compaction beside a fork: %+v %v", res, err)
	}
	mustOK(t, s.VolumeDelete(f.Volume))
	before := used()
	res, err := s.VolumeCompact(r.Volume, 50)
	if err != nil || res.Extents == 0 || res.InUse != 0 || res.Root.Gen != h.Gen+1 || res.Root.ParentGen != h.Gen {
		t.Fatalf("compaction: %+v %v", res, err)
	}
	df140Exact(t, s, r.Volume, map[uint64][]byte{h.Gen: img, res.Root.Gen: img})
	after := used()
	t.Logf("%d of %d bytes left; %+v", after, before, res)
	if saved := before - after; saved < (res.Bytes-res.Stored)*9/10 || after > int64(len(img))*108/100 {
		t.Fatalf("%d bytes before, %d after: %+v", before, after, res)
	}
	df140Exact(t, s, r.Volume, map[uint64][]byte{res.Root.Gen: img})
	if again, err := s.VolumeCompact(r.Volume, 50); err != nil || again.Extents != 0 || again.Root.Gen != res.Root.Gen {
		t.Fatalf("a second compaction: %+v %v", again, err)
	}
	if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
		t.Fatalf("verify: %v %+v", err, res)
	}
}
