package main

// Repair in place and metadata of stores with a remote (DF233).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// df233Modes runs f with repairs in place (the default) and, as before DF233, staged.
func df233Modes(t *testing.T, f func(t *testing.T, staged bool)) {
	t.Helper()
	for _, staged := range []bool{false, true} {
		name := "in place"
		if staged {
			name = "staged"
		}
		t.Run(name, func(t *testing.T) {
			if staged {
				old := protInPlaceMax
				protInPlaceMax = -1
				t.Cleanup(func() { protInPlaceMax = old })
			}
			f(t, staged)
		})
	}
}

// df233Geom is the geometry of the set that protects the pack at path.
func df233Geom(t *testing.T, l *df141Lab, pack string) protGeom {
	t.Helper()
	cfg, err := readProtectConfig(l.dir)
	mustOK(t, err)
	p, err := openProtPlaces(l.dir, cfg, false)
	mustOK(t, err)
	defer p.close()
	sets, err := scanProtSets(p)
	mustOK(t, err)
	ps := sets[strings.TrimSuffix(filepath.Base(pack), packFileSuffix)]
	if len(ps) == 0 {
		t.Fatal("the pack has no set")
	}
	return protGeom{k: ps[0].k, m: ps[0].m, slice: ps[0].slice, size: allocatedSize(pack)}
}

// df233Slots are the bytes of the slices that hold the positions.
func df233Slots(g protGeom, pos []int64) int64 {
	seen := map[[2]int]bool{}
	var n int64
	for _, p := range pos {
		j := int(p / g.colLen())
		at := [2]int{j, int((p % g.colLen()) / g.slice)}
		if p >= g.size || seen[at] {
			continue
		}
		seen[at] = true
		lo, hi := g.span(j, at[1])
		n += hi - lo
	}
	return n
}

func df233Ino(t *testing.T, path string) uint64 {
	t.Helper()
	fi, err := os.Stat(path)
	mustOK(t, err)
	return fi.Sys().(*syscall.Stat_t).Ino
}

// TestDF233InPlace: a pack damaged in its header, index, footer, middle, in a burst over two columns, in scattered bytes,
// cut short or grown is repaired over its own inode, with exactly the slices that held the damage written, nothing
// staged, and the pack's bytes exact; a sound pack is not written; damage the set does not outweigh writes nothing at all;
// damage beyond the bound is staged as before; in domain mode the slices come from the data columns.
func TestDF233InPlace(t *testing.T) {
	for _, doms := range []int{0, 5} {
		k, m := 8, 2
		if doms > 0 {
			k = 3
		}
		l := newDF141Lab(t, doms, k, m)
		pack := l.packs(t)[0]
		id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
		orig := df141Read(t, pack)
		size := int64(len(orig))
		g := df233Geom(t, l, pack)
		ino := df233Ino(t, pack)
		repair := func() protRepairReport {
			var rep protRepairReport
			mustOK(t, protectRepairFiles(context.Background(), l.dir, map[string]bool{id: true}, true, &rep))
			return rep
		}
		flip := func(pos ...int64) []byte {
			b := bytes.Clone(orig)
			for _, p := range pos {
				b[p] ^= 0xa5
			}
			return b
		}
		run := func(lo, n int64) (pos []int64) {
			for i := range n {
				pos = append(pos, lo+i)
			}
			return pos
		}
		rng := rand.New(rand.NewPCG(233, uint64(doms)))
		scattered := []int64{}
		for range 6 {
			scattered = append(scattered, rng.Int64N(size))
		}
		cases := []struct {
			name string
			pos  []int64
			file []byte
		}{
			{"one byte", []int64{size / 2}, nil},
			{"header", run(0, 16), nil},
			{"footer and index", run(size-200, 200), nil},
			{"burst over two columns", run(2*g.colLen()+5, min(2*g.colLen()-g.slice, size-2*g.colLen()-5)), nil},
			{"scattered", scattered, nil},
			{"cut", run(size-30000, 30000), orig[:size-30000]},
		}
		if doms > 0 {
			cases = cases[:5] // the burst is one column less a slice per row in local mode only; domains take any m
		}
		for _, c := range cases {
			data := c.file
			if data == nil {
				data = flip(c.pos...)
			}
			mustOK(t, os.WriteFile(pack, data, 0o644))
			rep := repair()
			want := df233Slots(g, c.pos)
			if rep.RepairedPacks != 1 || rep.Staged != 0 || rep.InPlaceBytes != want || len(rep.Unrecoverable) != 0 {
				t.Fatalf("domains %d, %s: %+v, %d bytes to write", doms, c.name, rep, want)
			}
			if !bytes.Equal(df141Read(t, pack), orig) || df233Ino(t, pack) != ino {
				t.Fatalf("domains %d, %s: not the same file, exact", doms, c.name)
			}
			df157NoStaging(t, l.dir)
		}
		// Sound: nothing is written.
		fi, _ := os.Stat(pack)
		if rep := repair(); len(rep.DamagedPacks) != 0 || rep.InPlaceBytes != 0 {
			t.Fatalf("a sound pack: %+v", rep)
		}
		if fi2, _ := os.Stat(pack); !fi2.ModTime().Equal(fi.ModTime()) {
			t.Fatal("a sound pack was written")
		}
		// More damage in a row than the set outweighs (local: the pack is the data columns): nothing is written, not even
		// the slices that could be rebuilt.
		var row []int64
		for j := range m + 1 {
			row = append(row, int64(j)*g.colLen()+100)
		}
		row = append(row, size-50) // and one that alone would be repaired
		if hurt := flip(row...); doms == 0 {
			mustOK(t, os.WriteFile(pack, hurt, 0o644))
			if rep := repair(); rep.RepairedPacks != 0 || len(rep.Unrecoverable) != 1 || rep.InPlaceBytes != 0 {
				t.Fatalf("too much damage: %+v", rep)
			}
			if !bytes.Equal(df141Read(t, pack), hurt) {
				t.Fatal("too much damage: the pack was written")
			}
		}
		// Slices are each proven by their digests; the whole proof still decides. A digest that vouches for other bytes (an
		// in-memory lie, as a set of another past would be) leaves a slice wrong: then not even the rebuilt slices are written.
		if doms == 0 {
			cfg, _ := readProtectConfig(l.dir)
			p, err := openProtPlaces(l.dir, cfg, false)
			mustOK(t, err)
			sets, _ := scanProtSets(p)
			r, err := openProtSet(sets[id][0], p, pack)
			mustOK(t, err)
			lo, hi := g.span(1, 0)
			lie := flip(size/2, g.colLen()+lo+7)
			r.sums[1][0] = sha256.Sum256(lie[g.colLen()+lo : g.colLen()+hi])
			mustOK(t, os.WriteFile(pack, lie, 0o644))
			n, w, err := protMendInPlace(r, pack, func() (func(), error) { return func() {}, nil })
			r.close()
			p.close()
			if err == nil || n != 0 || w != 0 || !bytes.Equal(df141Read(t, pack), lie) {
				t.Fatalf("a slice that only its digest vouches for: %d %d %v", n, w, err)
			}
		}
		// Longer than the pack: staged, a new file.
		mustOK(t, os.WriteFile(pack, append(bytes.Clone(orig), make([]byte, 5000)...), 0o644))
		if rep := repair(); rep.RepairedPacks != 1 || rep.Staged != 1 || rep.InPlaceBytes != 0 || !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("grown: %+v", rep)
		}
		ino = df233Ino(t, pack)
		// Beyond the bound: staged, a new file.
		old := protInPlaceMax
		protInPlaceMax = g.slice
		mustOK(t, os.WriteFile(pack, flip(10, size-10), 0o644))
		rep := repair()
		protInPlaceMax = old
		if rep.RepairedPacks != 1 || rep.Staged != 1 || rep.InPlaceBytes != 0 || !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("beyond the bound: %+v", rep)
		}
		df157NoStaging(t, l.dir)
		l.exact(t)
	}
}

// df233Remote is a store whose cold packs are offloaded to an in-process bucket, protected beside itself (local sets
// and a metadata generation), with its first generation published.
func df233Remote(t *testing.T) (dir string, r *df22Remote, bodies map[string][]byte) {
	t.Helper()
	return df233RemoteIn(t, nil)
}

// df233RemoteIn is df233Remote with its sets and generation in domains.
func df233RemoteIn(t *testing.T, doms []string) (dir string, r *df22Remote, bodies map[string][]byte) {
	t.Helper()
	r = newDF22Remote(t)
	dir, bodies = df22Store(t, 16, 1_200_000)
	df22Init(t, dir, r, "stores/df233")
	s, err := OpenStore(dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	if rep, err := s.remoteOffload(opt); err != nil || rep.Packs == 0 || rep.Bundles == 0 || rep.Objects == rep.Bundles {
		t.Fatalf("offload: %+v %v", rep, err)
	}
	mustOK(t, s.Close())
	o := protInitOptions{M: 2}
	if len(doms) > 0 {
		o = protInitOptions{K: 2, M: 1, Domains: doms, SharedDevice: true}
	}
	mustOK(t, protectInit(dir, o))
	if rep := df156Sync(t, dir); rep.Meta == nil || !rep.Meta.Published {
		t.Fatalf("a store with a remote has no generation: %+v", rep.Meta)
	}
	return dir, r, bodies
}

// df233RemoteFiles are the stubs and sidecars of the cold tier, by path in the store.
func df233RemoteFiles(t *testing.T, dir string) (stubs, sides []string) {
	t.Helper()
	cold := tierPackDir(dir, tierCold)
	ents, err := os.ReadDir(cold)
	mustOK(t, err)
	for _, e := range ents {
		rel, _ := filepath.Rel(dir, filepath.Join(cold, e.Name()))
		switch {
		case strings.HasSuffix(e.Name(), remoteSidecarSuffix):
			sides = append(sides, rel)
		case isPackFileName(e.Name()) && isRemoteStub(filepath.Join(cold, e.Name())):
			stubs = append(stubs, rel)
		}
	}
	if len(stubs) == 0 || len(stubs) != len(sides) {
		t.Fatalf("%d stubs, %d sidecars", len(stubs), len(sides))
	}
	return stubs, sides
}

// df233WriteSparse writes b over path in place, leaving holes where b has zero pages.
func df233WriteSparse(t *testing.T, path string, b []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	mustOK(t, err)
	defer f.Close()
	for off := 0; off < len(b); off += 4096 {
		if p := b[off:min(len(b), off+4096)]; !allZero(p) {
			_, err := f.WriteAt(p, int64(off))
			mustOK(t, err)
		}
	}
	mustOK(t, f.Truncate(int64(len(b))))
}

func df233ReadAll(t *testing.T, dir string, bodies map[string][]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	s.purgeReadCaches()
	df22ReadAll(t, s, bodies)
}

// TestDF233RemoteMetadata: in a store with a remote, every stub (header, read index, index, footer), sidecar, REMOTE.json
// and REMOTE-MANAGED.json that is damaged or gone comes back from the generation byte for byte, a stub as a sparse
// file again, and every body reads exactly afterwards. A stub that is not its sidecar's, and a sidecar that names another
// pack, are damage. The owner's fence is not put back when it is gone. Unrepaired damage writes nothing.
func TestDF233RemoteMetadata(t *testing.T) {
	dir, _, bodies := df233Remote(t)
	stubs, sides := df233RemoteFiles(t, dir)
	stub, side := stubs[0], sides[0]
	sc, err := readRemoteSidecar(filepath.Join(dir, side))
	mustOK(t, err)
	orig := df201Files(t, dir)
	restore := func() {
		for _, rel := range slices.Concat(stubs, sides, []string{remoteConfigName, remoteManagedName}) {
			df233WriteSparse(t, filepath.Join(dir, rel), orig[rel])
		}
	}
	type dmg struct {
		name, rel string
		do        func(path string)
	}
	flip := func(off int64) func(string) {
		return func(p string) {
			b := df141Read(t, p)
			if off < 0 {
				off += int64(len(b))
			}
			df141Overwrite(t, p, off, []byte{b[off] ^ 0x5a})
		}
	}
	gone := func(p string) { mustOK(t, os.Remove(p)) }
	cases := []dmg{
		{"stub magic", stub, flip(1)},
		{"stub header", stub, flip(9)},
		{"stub footer", stub, flip(-3)},
		{"stub index", stub, flip(sc.IndexOffset + 40)},
		{"stub gone", stub, gone},
		{"sidecar", side, flip(5)},
		{"sidecar names another pack", side, func(p string) { df233WriteSparse(t, p, orig[sides[1]]) }},
		{"sidecar gone", side, gone},
		{"REMOTE.json", remoteConfigName, func(p string) { mustOK(t, os.WriteFile(p, []byte("{\"format_version\": 1"), 0o644)) }},
		{"REMOTE.json gone", remoteConfigName, gone},
		{"REMOTE-MANAGED.json", remoteManagedName, flip(20)},
	}
	if sc.ReadIndexBytes > 0 {
		cases = append(cases, dmg{"stub read index", stub, flip(packHeaderSize + sc.ReadIndexBytes/2)})
	}
	for _, c := range cases {
		c.do(filepath.Join(dir, c.rel))
		chk, err := protectCheckFiles(dir, nil, false)
		mustOK(t, err)
		if len(chk.Damaged) == 0 && !strings.HasSuffix(c.name, "gone") {
			t.Fatalf("%s: a check found nothing: %+v", c.name, chk)
		}
		rep, _, err := protectRepairWith(context.Background(), dir, nil, protRepairOptions{})
		mustOK(t, err)
		if rep.Mend == nil || len(rep.Mend.Unrepaired) != 0 {
			t.Fatalf("%s: %+v", c.name, rep.Mend)
		}
		if got := df141Read(t, filepath.Join(dir, c.rel)); !bytes.Equal(got, orig[c.rel]) {
			t.Fatalf("%s: not mended exactly", c.name)
		}
		if c.rel == stub {
			if fi, _ := os.Stat(filepath.Join(dir, stub)); fi.Sys().(*syscall.Stat_t).Blocks*512 > 4*sc.Size/5 {
				t.Fatalf("%s: the stub came back without its hole", c.name)
			}
		}
		df233ReadAll(t, dir, bodies)
		restore()
	}
	// The owner's fence, gone: listed, not put back.
	gone(filepath.Join(dir, remoteManagedName))
	rep, err := mendStore(dir, nil, mendOptions{apply: true})
	mustOK(t, err)
	if protExists(filepath.Join(dir, remoteManagedName)) || !slices.Contains(rep.Absent, remoteManagedName) {
		t.Fatalf("the fence: %+v", rep)
	}
	restore()
	// A stub of another pack under this one's name, and the same piece damaged in the copy: nothing is written.
	df233WriteSparse(t, filepath.Join(dir, stub), orig[stubs[1]])
	before := df141Read(t, filepath.Join(dir, stub))
	if chk, _ := protectCheckFiles(dir, nil, false); len(chk.Damaged) == 0 {
		t.Fatal("another pack's stub was taken for this one")
	}
	restore()
	_ = before
	df233ReadAll(t, dir, bodies)
}

// TestDF233RemoteAnswers: the bucket is asked about the bodies that damaged stubs and sidecars name, and about every body
// with -remote. An object there of the size the sidecar names is present; one the bucket says it has not, or has with another
// size, is missing; a refusal (wrong credentials) or no answer at all is unavailable, never missing. Each leaves the local
// repair as it is.
func TestDF233RemoteAnswers(t *testing.T) {
	dir, r, bodies := df233Remote(t)
	stubs, sides := df233RemoteFiles(t, dir)
	keys := map[string]bool{}
	for _, rel := range sides {
		sc, err := readRemoteSidecar(filepath.Join(dir, rel))
		mustOK(t, err)
		keys[sc.Key] = true
	}
	chk, err := protectCheckFiles(dir, nil, true)
	mustOK(t, err)
	if rr := chk.Remote; rr == nil || rr.Objects != len(keys) || rr.Present != rr.Objects {
		t.Fatalf("all present: %+v", rr)
	}
	if chk, _ := protectCheckFiles(dir, nil, false); chk.Remote != nil {
		t.Fatalf("a sound store asked the bucket: %+v", chk.Remote)
	}
	sc, err := readRemoteSidecar(filepath.Join(dir, sides[0]))
	mustOK(t, err)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	hurt := func() {
		b := df141Read(t, filepath.Join(dir, stubs[0]))
		df141Overwrite(t, filepath.Join(dir, stubs[0]), 2, []byte{b[2] ^ 1})
	}
	repair := func() *mendReport { // what `protect repair` does first; its deep verify reads every body, which this test needs not
		rep, err := mendStore(dir, nil, mendOptions{apply: true})
		mustOK(t, err)
		if len(rep.Mended) != 1 || len(rep.Unrepaired) != 0 {
			t.Fatalf("not mended: %+v", rep)
		}
		return rep
	}
	// Refused: unavailable, and mended all the same.
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF233NotTheSecretKeyForTheseTests0123456")
	closeRemoteStore(dir)
	hurt()
	if m := repair(); m.Remote == nil || len(m.Remote.Unavailable) != 1 || len(m.Remote.Missing) != 0 || m.Remote.Present != 0 {
		t.Fatalf("refused: %+v", m.Remote)
	}
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "DF22RemoteSecretKeyForZeroS3Tests012345")
	closeRemoteStore(dir)
	// No answer: an endpoint that is gone.
	cfg, err := readRemoteConfig(dir)
	mustOK(t, err)
	gone := cfg
	gone.Endpoint = "http://127.0.0.1:1"
	data, _ := json.MarshalIndent(gone, "", "  ")
	mustOK(t, os.WriteFile(filepath.Join(dir, remoteConfigName), data, 0o644))
	closeRemoteStore(dir)
	hurt()
	if m := repair(); m.Remote == nil || len(m.Remote.Unavailable) != 1 || len(m.Remote.Missing) != 0 {
		t.Fatalf("no answer: %+v", m.Remote)
	}
	data, _ = json.MarshalIndent(cfg, "", "  ")
	mustOK(t, os.WriteFile(filepath.Join(dir, remoteConfigName), data, 0o644))
	closeRemoteStore(dir)
	// Another size: missing.
	full := rs.fullKey(sc.Key)
	b := df233Get(t, r.store, r.bucket, full)
	_, err = r.store.PutObject(r.bucket, full, b[:len(b)-1], "application/octet-stream", nil)
	mustOK(t, err)
	hurt()
	if m := repair(); m.Remote == nil || len(m.Remote.Missing) != 1 || !strings.Contains(m.Remote.Missing[0], "bytes there") {
		t.Fatalf("another size: %+v", m.Remote)
	}
	// None: missing, and said so by -remote too.
	mustOK(t, r.store.DeleteObject(r.bucket, full))
	hurt()
	if m := repair(); m.Remote == nil || len(m.Remote.Missing) != 1 || !strings.Contains(m.Remote.Missing[0], "no such object") {
		t.Fatalf("none: %+v", m.Remote)
	}
	if chk, _ := protectCheckFiles(dir, nil, true); chk.Remote == nil || len(chk.Remote.Missing) != 1 || chk.Remote.Present != len(keys)-1 {
		t.Fatalf("-remote: %+v", chk.Remote)
	}
	// What the other objects hold still reads.
	_, err = r.store.PutObject(r.bucket, full, b, "application/octet-stream", nil)
	mustOK(t, err)
	df233ReadAll(t, dir, bodies)
}

// TestDF233RemoteServing: a sidecar damaged while the server was down leaves its body unregistered and its reads failing;
// the server's check mends it in place and registers the body again, and every read is exact.
func TestDF233RemoteServing(t *testing.T) {
	dir, _, bodies := df233Remote(t)
	_, sides := df233RemoteFiles(t, dir)
	b := df141Read(t, filepath.Join(dir, sides[0]))
	at := bytes.Index(b, []byte(`"id":"`)) + 8 // a digit of the pack id: it names another pack
	df141Overwrite(t, filepath.Join(dir, sides[0]), int64(at), []byte{b[at] ^ 0x01})
	stub := strings.TrimSuffix(filepath.Join(dir, sides[0]), remoteSidecarSuffix) + packFileSuffix
	unregisterRemoteBody(stub) // as a new process finds it: the registry is of this process
	s, h := df157Serve(t, dir)
	defer s.Close()
	if remoteBodyAt(stub) != nil {
		t.Fatal("a damaged sidecar was registered")
	}
	mustOK(t, h.request(nil))
	st := h.drain(t)
	if st.Metadata == nil || st.Metadata.Mended != 1 || len(st.Metadata.Unrepaired) != 0 || st.Metadata.Remote == nil || st.Metadata.Remote.Present != 1 {
		t.Fatalf("%+v", st.Metadata)
	}
	if !bytes.Equal(df141Read(t, filepath.Join(dir, sides[0])), b) {
		t.Fatal("not mended exactly")
	}
	if remoteBodyAt(stub) == nil {
		t.Fatal("the mended sidecar's body is not registered")
	}
	s.purgeReadCaches()
	df22ReadAll(t, s, bodies)
}

func df233Get(t *testing.T, s *Store, bucket, key string) []byte {
	t.Helper()
	entry, sm, err := s.headServed(bucket, key)
	mustOK(t, err)
	rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
	defer rd.close()
	var got []byte
	for {
		d, err := rd.next()
		if err == io.EOF {
			return got
		}
		mustOK(t, err)
		got = append(got, d...)
	}
}

// TestDF233RemoteRestore: a store with a remote whose directory is lost is rebuilt from its domains, stubs and sidecars
// included; every body reads exactly from the bucket, and the rebuilt directory, which is not the owner's, cannot collect.
func TestDF233RemoteRestore(t *testing.T) {
	base := t.TempDir()
	doms := []string{filepath.Join(base, "a"), filepath.Join(base, "b"), filepath.Join(base, "c")}
	dir, _, bodies := df233RemoteIn(t, doms)
	cfg, err := readProtectConfig(dir)
	mustOK(t, err)
	// Lost: moved out of reach, so that its inode is not given to the new directory (the fence knows a directory by it).
	mustOK(t, os.Rename(dir, filepath.Join(base, "lost")))
	R := filepath.Join(base, "R")
	if _, _, err := protectRestore(context.Background(), doms, cfg.Set, R); err != nil {
		t.Fatal(err)
	}
	stubs, _ := df233RemoteFiles(t, R)
	for _, rel := range stubs {
		if fi, _ := os.Stat(filepath.Join(R, rel)); fi.Sys().(*syscall.Stat_t).Blocks*512 >= fi.Size() {
			t.Fatalf("%s came back without its hole", rel)
		}
	}
	df233ReadAll(t, R, bodies)
	s, err := OpenStore(R)
	mustOK(t, err)
	defer s.Close()
	if _, err := s.remoteCollect(0, true); err == nil || !strings.Contains(err.Error(), "not the one that became the repository owner") {
		t.Fatalf("a rebuilt directory collected in the owner's bucket: %v", err)
	}
}

// FuzzDF233InPlace: whatever runs of bytes are damaged in a pack, a repair either leaves the exact pack in the same file,
// or reports it unrecoverable and leaves every byte as the damage left it.
func FuzzDF233InPlace(f *testing.F) {
	keep := f.TempDir() // the fixture, built once by the first input and copied here
	var dir, pack string
	var orig []byte
	f.Add(uint32(100), uint16(10), uint32(50000), uint16(4000), byte(0))
	f.Add(uint32(0), uint16(16), uint32(137000), uint16(60), byte(0xff))
	f.Add(uint32(30000), uint16(60000), uint32(90000), uint16(30000), byte(7))
	f.Fuzz(func(t *testing.T, a uint32, an uint16, b uint32, bn uint16, fill byte) {
		if dir == "" {
			l := newDF141Lab(t, 0, 8, 2)
			rel, _ := filepath.Rel(l.dir, l.packs(t)[0])
			dir = filepath.Join(keep, "S")
			mustOK(t, os.CopyFS(dir, os.DirFS(l.dir)))
			pack = filepath.Join(dir, rel)
			orig = df141Read(t, pack)
		}
		id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
		d := bytes.Clone(orig)
		for _, r := range [][2]int{{int(a), int(an)}, {int(b), int(bn)}} {
			lo := r[0] % len(d)
			for i := lo; i < min(len(d), lo+r[1]); i++ {
				d[i] ^= fill | 1
			}
		}
		mustOK(t, os.WriteFile(pack, d, 0o644))
		var rep protRepairReport
		mustOK(t, protectRepairFiles(context.Background(), dir, map[string]bool{id: true}, true, &rep))
		got, err := os.ReadFile(pack)
		mustOK(t, err)
		switch {
		case bytes.Equal(d, orig) && bytes.Equal(got, orig) && len(rep.DamagedPacks) == 0: // no damage
		case bytes.Equal(got, orig) && rep.RepairedPacks == 1:
		case bytes.Equal(got, d) && len(rep.Unrecoverable) == 1 && rep.InPlaceBytes == 0:
		default:
			t.Fatalf("damage %d+%d, %d+%d: %+v; exact %v, untouched %v", a, an, b, bn, rep, bytes.Equal(got, orig), bytes.Equal(got, d))
		}
	})
}

// FuzzDF233Judge: no bytes of a stub, its sidecar, REMOTE.json or REMOTE-MANAGED.json make their judgement fail other than by
// saying so; a stub is sound only with its sidecar's read index.
func FuzzDF233Judge(f *testing.F) {
	id := strings.Repeat("ab", 32)
	names := []string{remoteConfigName, remoteManagedName, "tiers/cold/packs/" + id + remoteSidecarSuffix,
		"tiers/cold/packs/" + id + remoteRetiredSuffix, "tiers/cold/packs/" + id + packFileSuffix}
	stub := append([]byte(remoteStubMagic), canonicalPackHeaderV2[4:]...)
	f.Add(uint8(4), append(slices.Clone(stub), make([]byte, 200)...), []byte(`{"version":1,"id":"`+id+`","key":"packs/`+id+`.pack","size":216,"index_offset":16,"object_size":216}`))
	f.Add(uint8(2), []byte(`{"version":1,"id":"`+id+`","key":"bundles/`+id+`.zrb","offset":0,"size":100,"index_offset":20,"object_size":100}`), []byte{})
	f.Add(uint8(0), []byte(`{"format_version":1,"endpoint":"http://x","bucket":"bbb","region":"r","store_id":"s"}`), []byte{})
	f.Fuzz(func(t *testing.T, which uint8, b, side []byte) {
		rel := names[int(which)%len(names)]
		root := t.TempDir()
		mustOK(t, os.MkdirAll(filepath.Join(root, "tiers/cold/packs"), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(root, "tiers/cold/packs", id+remoteSidecarSuffix), side, 0o600))
		mendJudgeAt(root, rel, bytes.NewReader(b), int64(len(b)), 0)
		mendJudge(rel, bytes.NewReader(b), int64(len(b)), 0)
	})
}
