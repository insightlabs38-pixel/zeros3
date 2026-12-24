package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df130Rooted reports whether the pack file at path carries a rooted footer.
func df130Rooted(t *testing.T, path string) bool {
	t.Helper()
	b := fileBytes(t, path)
	return binary.LittleEndian.Uint16(b[len(b)-packFooterSize+4:]) == packFooterRooted
}

func df130Packs(t *testing.T, dir string) (paths []string) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "packs", "*"+packFileSuffix))
	mustOK(t, err)
	return paths
}

func df130Put(t *testing.T, s *Store, key string, body []byte) {
	t.Helper()
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	mustOK(t, err)
	_, err = s.commitIngested("b", key, ing, "x/y", nil, putCondition{})
	mustOK(t, err)
}

func df130Exact(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	for k, want := range bodies {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: %d bytes, want %d (%v)", k, len(got), len(want), err)
		}
	}
	verifyDeepOK(t, s)
}

// TestDF130RootedPack: a new store names raw packs (large uploads and sealed
// segments) by their index. Every byte of the file stays covered: one flipped
// byte anywhere is refused by the full verification, the parity encoder's and
// the remote read index's body proof.
func TestDF130RootedPack(t *testing.T) {
	useProductionLayout(t)
	oldSeal := segMinSealBytes
	segMinSealBytes = 1
	t.Cleanup(func() { segMinSealBytes = oldSeal })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	bodies := map[string][]byte{"big": genRandomBytes(1301, 3<<20), "small": genRandomBytes(1302, 90_000), "tiny": []byte("x")}
	for _, k := range []string{"big", "small", "tiny"} {
		df130Put(t, s, k, bodies[k])
	}
	mustOK(t, s.Close())
	packs := df130Packs(t, dir)
	if len(packs) != 2 {
		t.Fatalf("%d packs, want the upload's and the sealed segment's", len(packs))
	}
	for _, p := range packs {
		if !df130Rooted(t, p) {
			t.Fatalf("%s is not rooted", filepath.Base(p))
		}
		info, entries, err := verifyPackFile(p)
		mustOK(t, err)
		if root, ok := packRootOf(entries); !ok || hex.EncodeToString(root[:]) != info.id || filepath.Base(p) != info.id+packFileSuffix {
			t.Fatalf("id %s is not the root of its index", info.id)
		}
		whole := fileBytes(t, p)
		body := whole[:len(whole)-packFooterSize]
		proof := func(b []byte, step int) bool {
			w := newPackBodyProof(info.id, entries)
			if !w.rooted {
				t.Fatal("the body proof does not see a rooted pack")
			}
			for lo := 0; lo < len(b); lo += step {
				w.Write(b[lo:min(lo+step, len(b))])
			}
			return w.ok()
		}
		if !proof(body, 7919) || !proof(body, 1<<20) || proof(body[:len(body)-1], 1<<20) || proof(append(slices.Clone(body), 0), 1<<20) || proof(body[:0], 1) {
			t.Fatal("the body proof must accept exactly the body")
		}
		if _, err := df130ReadIndex(whole, info.id); err != nil {
			t.Fatal(err)
		}
		last := entries[len(entries)-1]
		index := int(last.off) + int(last.stored)
		bad := filepath.Join(t.TempDir(), filepath.Base(p))
		for _, at := range []int{0, 4, 9, packHeaderSize, packHeaderSize + 9, packHeaderSize + 15, int(entries[0].off), index - 1,
			index, index + 33, len(body) - 1, len(body) + 4, len(body) + 25, len(whole) - 1} {
			b := slices.Clone(whole)
			b[at] ^= 0x10
			mustOK(t, os.WriteFile(bad, b, 0o644))
			if _, _, err := verifyPackFile(bad); err == nil {
				t.Fatalf("a pack with byte %d flipped verifies", at)
			}
			if at < len(body) && proof(b[:len(body)], 4096) {
				t.Fatalf("a body with byte %d flipped is proven", at)
			}
			if _, err := df130ReadIndex(b, info.id); err == nil {
				t.Fatalf("a read index was built from a pack with byte %d flipped", at)
			}
		}
		side := filepath.Join(t.TempDir(), "side")
		if rep, err := makePackParity(p, side); err != nil || rep.PackID != info.id {
			t.Fatalf("parity: %+v %v", rep, err)
		}
		b := slices.Clone(whole)
		b[int(entries[0].off)] ^= 1
		mustOK(t, os.WriteFile(bad, b, 0o644))
		if rep, err := restorePackParity(bad, side, filepath.Join(t.TempDir(), "restored")); err != nil || rep.PackID != info.id || rep.RestoredBlocks != 1 {
			t.Fatalf("parity restore: %+v %v", rep, err)
		}
	}
	s = p1cReopen(t, dir)
	df130Exact(t, s, bodies)
	mustOK(t, s.Close())
}

// TestDF130RootedNeedsRaw: a pack started as rooted that receives an encoded
// record ends as an ordinary, body-named pack, and a rooted footer over an
// index with an encoded record is refused.
func TestDF130RootedNeedsRaw(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	if !s.packRooted() {
		t.Fatal("a new store must record packroot1 at creation")
	}
	b, err := s.newPackBuilderAs(tierHot, nil, 2, true)
	mustOK(t, err)
	raw, text := genRandomBytes(1303, 50_000), bytes.Repeat([]byte("encoded record "), 4000)
	b.Add(sha256.Sum256(raw), raw)
	payload, codec := newPackCompressor().encode(text)
	if codec == packCodecRaw {
		t.Fatal("fixture: the text did not compress")
	}
	b.addEncoded(sha256.Sum256(text), len(text), payload, codec)
	path, entries, err := b.Finish()
	mustOK(t, err)
	if df130Rooted(t, path) {
		t.Fatal("a pack with an encoded record is rooted")
	}
	if info, _, err := verifyPackFile(path); err != nil || info.id != hex.EncodeToString(b.sum[:]) {
		t.Fatalf("fallback body digest: %v", err)
	}
	whole := fileBytes(t, path)
	index := whole[len(whole)-packFooterSize-2*packIndexEntrySize : len(whole)-packFooterSize]

	root := packRoot(func(w io.Writer) { w.Write(index) })
	last := entries[1]
	putPackFooterRooted(whole[len(whole)-packFooterSize:], 2, last.off+uint64(last.stored), root, crc32.Checksum(index, packCRC))
	mustOK(t, os.WriteFile(path, whole, 0o644))
	if _, _, err := verifyPackFile(path); err == nil || !strings.Contains(err.Error(), "not raw") {
		t.Fatalf("rooted footer over an encoded record: %v", err)
	}
}

// TestDF130StagedDamage: whatever byte of a staged pack changes between its
// fsync and its publication, the request fails and leaves no staging file, for
// rooted and body-named packs, on the serial and the pipelined path.
func TestDF130StagedDamage(t *testing.T) {
	useProductionLayout(t)
	for _, format := range []string{"2", ""} {
		for _, size := range []int{300 << 10, 3 << 20} { // below and above the pipeline's size; both use one pack
			t.Run(fmt.Sprintf("format=%s/%d", format, size), func(t *testing.T) {
				t.Setenv("ZEROS3_PACK_FORMAT", format)
				oldSeg := segMaxObjectBytes
				segMaxObjectBytes = 64 << 10
				t.Cleanup(func() { segMaxObjectBytes = oldSeg })
				dir := t.TempDir()
				s, err := OpenStore(dir)
				mustOK(t, err)
				defer s.Close()
				body := genRandomBytes(1304, size)
				for _, at := range []int64{5, 20, 5000, int64(size) / 2, -packFooterSize - 10, -30} {
					hit := false
					withTestHook(t, func(p string) {
						if p != hookPackAfterSync {
							return
						}
						m, _ := filepath.Glob(filepath.Join(dir, "tmp", "pack-*.tmp"))
						if len(m) != 1 {
							t.Errorf("%d staging files", len(m))
							return
						}
						f, err := os.OpenFile(m[0], os.O_RDWR, 0)
						mustOK(t, err)
						defer f.Close()
						off := at
						if off < 0 {
							fi, _ := f.Stat()
							off += fi.Size()
						}
						var b [1]byte
						f.ReadAt(b[:], off)
						b[0] ^= 4
						f.WriteAt(b[:], off)
						hit = true
					})
					_, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size)})
					testHook = nil
					if !hit || err == nil || !strings.Contains(err.Error(), "staged pack failed validation") {
						t.Fatalf("byte %d damaged (%v): %v", at, hit, err)
					}
					p1aTmpEmpty(t, dir)
				}
				if n := len(df130Packs(t, dir)); n != 0 {
					t.Fatalf("%d packs published", n)
				}
			})
		}
	}
}

// TestDF130MigrationAndOldBuild: a store kept at ZEROS3_PACK_FORMAT=2 writes
// only body-named packs, which the DF127 build verifies, and keeps doing so when
// this build serves it without the variable; `repack -pack-format 3` records the
// fence, after which new raw packs are rooted, both kinds read exactly, and the
// DF127 build refuses the store by name without changing it.
func TestDF130MigrationAndOldBuild(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts the packs and loose files of the upload itself
	useProductionLayout(t)
	t.Setenv("ZEROS3_PACK_FORMAT", "2")
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	t.Setenv("ZEROS3_PACK_FORMAT", "")
	s = p1cReopen(t, dir)
	bodies := map[string][]byte{"old": genRandomBytes(1305, 2<<20)}
	df130Put(t, s, "old", bodies["old"])
	mustOK(t, s.Close())
	old := df130Packs(t, dir)
	if len(old) == 0 || slices.ContainsFunc(old, func(p string) bool { return df130Rooted(t, p) }) || slices.Contains(df52Features(t, dir), packRootFeature) {
		t.Fatalf("a store without packroot1 wrote a rooted pack (%d packs)", len(old))
	}
	bin := ""
	if !testing.Short() {
		bin = buildBinaryAt(t, "16e2c0091e15e3f84b175f8d3c3f247f2bf6212c") // DF127 close
		if out, errOut, code := runZeros3CLI(t, bin, "verify", "-store", dir, "-deep"); code != 0 {
			t.Fatalf("the DF127 build cannot verify a store without packroot1: %s %s", out, errOut)
		}
	}
	df52Maintain(t, dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 0, PackFormat: 3})
	if !slices.Contains(df52Features(t, dir), packRootFeature) {
		t.Fatal("-pack-format 3 recorded no fence")
	}
	s = p1cReopen(t, dir)
	bodies["new"] = genRandomBytes(1306, 2<<20)
	df130Put(t, s, "new", bodies["new"])
	df130Exact(t, s, bodies)
	mustOK(t, s.Close())
	rooted := 0
	for _, p := range df130Packs(t, dir) {
		if df130Rooted(t, p) {
			rooted++
		}
	}
	if rooted == 0 || !fileExists(old[0]) {
		t.Fatalf("after the migration: %d rooted packs, old pack kept %v", rooted, fileExists(old[0]))
	}
	if bin == "" {
		return
	}
	before := treeDigest(t, dir)
	for _, args := range [][]string{{"stats", "-store", dir}, {"verify", "-store", dir, "-deep"}, {"gc", "-store", dir, "-apply"}} {
		if out, errOut, code := runZeros3CLI(t, bin, args...); code == 0 || !strings.Contains(out+errOut, packRootFeature) {
			t.Fatalf("DF127 build %v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
	if treeDigest(t, dir) != before {
		t.Fatal("the DF127 build changed a store it refused")
	}
}

// TestDF130LastPack: what a large upload leaves after its full packs is one
// more pack, not a loose file per chunk; only a remainder below
// directPackMediumFlushMin is stored loose.
func TestDF130LastPack(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts the packs and loose files of the upload itself
	useProductionLayout(t)
	old := directPackTarget
	directPackTarget = 8 << 20
	t.Cleanup(func() { directPackTarget = old })
	for _, c := range []struct{ size, packs int }{{10 << 20, 2}, {9 << 20, 2}, {8<<20 - 70_000, 1}} {
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		bodies := map[string][]byte{"o": genRandomBytes(1307, c.size)}
		df130Put(t, s, "o", bodies["o"])
		if p, l := len(df130Packs(t, dir)), len(casLooseChunksNoVerify(dir)); p != c.packs || l != 0 {
			t.Fatalf("%d bytes: %d packs and %d loose chunks, want %d and 0", c.size, p, l, c.packs)
		}
		df130Exact(t, s, bodies)
		mustOK(t, s.Close())
	}
}

// TestDF130ImportCreatesPackedStore: an import that creates its store starts it
// at the segment level, so nothing arrives as a file of its own; a rejected
// bundle leaves that level and no snapshot; an interrupted one converges on
// retry. An existing store is not raised, nor one created for older builds.
func TestDF130ImportCreatesPackedStore(t *testing.T) {
	useProductionLayout(t)
	bodies := map[string][]byte{"rand": genRandomBytes(1308, 2<<20), "text": bytes.Repeat([]byte("import creates a packed store\n"), 60_000)}
	for i := range 40 {
		bodies[fmt.Sprintf("small/%02d", i)] = genRandomBytes(int64(1310+i), 3000)
	}
	src, snap := bundleFixture(t, bodies)
	path, _ := bundleExportT(t, src, snap, true)
	files := func(dir string) (chunks, manifests int) {
		ents, _ := os.ReadDir(filepath.Join(dir, "manifests"))
		return len(casLooseChunksNoVerify(dir)), len(ents)
	}
	level := func(dir string) int { f, _ := readFormatVersion(t, dir); return f.StoreFormatVersion }
	dir := filepath.Join(t.TempDir(), "new")
	bundleImportT(t, dir, path)
	if c, m := files(dir); c != 0 || m != 0 || !levelHasSegments(level(dir)) {
		t.Fatalf("created store: %d loose chunks, %d manifest files, level %d", c, m, level(dir))
	}
	bundleRestoreCheck(t, dir, snap, bodies)
	bundleVerifyOK(t, dir)

	empty := bundleEmptyStore(t)
	bundleImportT(t, empty, path)
	if c, _ := files(empty); c == 0 || level(empty) != storeFormatVersion {
		t.Fatalf("existing store: %d loose chunks, level %d", c, level(empty))
	}
	bundleRestoreCheck(t, empty, snap, bodies)

	whole := fileBytes(t, path)
	cut := filepath.Join(t.TempDir(), "cut.zs3b")
	mustOK(t, os.WriteFile(cut, whole[:len(whole)-90], 0o644))
	dir = filepath.Join(t.TempDir(), "cut")
	if _, err := importBundleFile(dir, cut); err == nil {
		t.Fatal("a truncated bundle was accepted")
	}
	if n := len(bundleSnapshotFiles(t, dir)); n != 0 || !levelHasSegments(level(dir)) {
		t.Fatalf("rejected import: %d snapshots, level %d", n, level(dir))
	}
	bundleImportT(t, dir, path)
	bundleRestoreCheck(t, dir, snap, bodies)

	for _, pt := range []struct {
		point   string
		visible bool
	}{{hookBundleChunk, false}, {hookPackAfterSync, false}, {hookPackAfterRename, false}, {hookBundleChunksDone, false},
		{hookSegAfterWrite, false}, {hookBundleManifestsDone, false}, {hookBundleBeforeSnapshot, false}, {hookBundleSnapshotPublished, true}} {
		t.Run(pt.point, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "crash")
			hit := false
			withTestHook(t, func(p string) {
				if p == pt.point && !hit {
					hit = true
					panic(simulatedCrash{point: p})
				}
			})
			runExpectingSimulatedCrash(t, func() { importBundleFile(dir, path) })
			testHook = nil
			if got := len(bundleSnapshotFiles(t, dir)) == 1; got != pt.visible {
				t.Fatalf("snapshot visible %v, want %v", got, pt.visible)
			}
			bundleVerifyOK(t, dir)
			bundleImportT(t, dir, path)
			bundleRestoreCheck(t, dir, snap, bodies)
			bundleVerifyOK(t, dir)
		})
	}

	t.Setenv("ZEROS3_PACK_FORMAT", "1")
	dir = filepath.Join(t.TempDir(), "v1")
	bundleImportT(t, dir, path)
	if level(dir) != storeFormatVersion {
		t.Fatalf("a store for older builds was raised to level %d", level(dir))
	}
	bundleRestoreCheck(t, dir, snap, bodies)

}

// TestDF130ArrivalsPacked: chunks a native client uploads by themselves share
// one pack (or segment batch) per request instead of a file each; a repeated
// upload stores nothing twice; a damaged frame below one full batch leaves
// nothing behind.
func TestDF130ArrivalsPacked(t *testing.T) {
	g1CDCSpecific(t, "layout")
	useProductionLayout(t)
	for _, c := range []struct{ n, size int }{{30, 100_000}, {12, 20_000}} { // a pack; a segment batch
		var chunks [][]byte
		for i := range c.n {
			chunks = append(chunks, genRandomBytes(int64(1400+i), c.size))
		}
		n := bulkTestUploadServer(t, nil)
		bad := bulkTestFrame(chunks...)
		bad[len(bad)-1] ^= 1
		if st, _ := rawBulkPost(t, n.cfg, zeros3BulkUploadPath, bad); st == 200 {
			t.Fatal("a damaged frame was accepted")
		}
		for i, d := range chunks {
			if n.has(bulkTestDesc(d)) {
				t.Fatalf("chunk %d of a damaged frame is stored", i)
			}
		}
		root := n.srv.store.root
		p1aTmpEmpty(t, root)
		census := func() (packs, loose int) { return len(df130Packs(t, root)), len(casLooseChunksNoVerify(root)) }
		var before int
		for round := range 2 {
			mustOK(t, uploadBulkFrame(t.Context(), n.cfg, bulkTestFrame(chunks...)))
			packs, loose := census()
			if want := map[bool]int{true: 1, false: 0}[c.n*c.size >= 1<<20]; loose != 0 || packs != want {
				t.Fatalf("round %d: %d packs and %d loose chunks, want %d and 0", round, packs, loose, want)
			}
			records := 0
			for _, p := range n.srv.store.packSnap().packs {
				records += p.records
			}
			if round == 1 && records != before {
				t.Fatalf("a repeated upload stored %d more records", records-before)
			}
			before = records
		}
		for _, d := range chunks {
			if got, err := n.srv.store.casRead(sha256.Sum256(d)); err != nil || !bytes.Equal(got, d) {
				t.Fatal("an acknowledged chunk does not read back", err)
			}
		}
	}
}

// TestDF130KnownChunkRehashed: a digest taken from an earlier read is trusted
// only while its record is present; bytes that must be stored after all are
// hashed again, so a wrong claim fails the request on either ingest path.
func TestDF130KnownChunkRehashed(t *testing.T) {
	useProductionLayout(t)
	for _, size := range []int{900 << 10, 3 << 20} {
		s, err := OpenStore(t.TempDir())
		mustOK(t, err)
		body := genRandomBytes(1500, size)
		for _, honest := range []bool{true, false} {
			known := func(off, n int64) ([32]byte, bool) {
				sum := sha256.Sum256(body[off : off+n])
				if !honest {
					sum[7] ^= 1
				}
				return sum, true
			}
			_, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(size), known: known})
			if honest != (err == nil) {
				t.Fatalf("size %d, honest %v: %v", size, honest, err)
			}
		}
		verifyDeepOK(t, s)
		mustOK(t, s.Close())
	}
}

// df130ReadIndex proves a pack by its id and builds its read index, as an offload does.
func df130ReadIndex(pack []byte, id string) ([]byte, error) {
	proof, entries, err := newPackStreamProof(bytes.NewReader(pack), int64(len(pack)), id)
	if err != nil {
		return nil, err
	}
	if proof.Write(pack); !proof.ok() {
		return nil, fmt.Errorf("pack %s does not hash to its id", id)
	}
	return buildRemoteReadIndex(bytes.NewReader(pack), id, entries, 0)
}
