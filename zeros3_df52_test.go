package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df52PackV2 reports whether the pack file at path is pack format 2; test
// harnesses that build their own packState use it to describe a pack exactly
// as the engine's open does.
func df52PackV2(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false
	}
	id, err := readPackIndexIdentity(f, st.Size())
	return err == nil && id.v2
}

// df52Packs lists the published pack files of every tier.
func df52Packs(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for tr := tierHot; tr < numTiers; tr++ {
		got, err := filepath.Glob(filepath.Join(tierPackDir(dir, tr), "*"+packFileSuffix))
		mustOK(t, err)
		out = append(out, got...)
	}
	slices.Sort(out)
	return out
}

// df52Fill writes n small compressible objects and returns them by key.
func df52Fill(t *testing.T, s *Store, n int, seed int) map[string][]byte {
	t.Helper()
	if err := s.HeadBucket("b"); err != nil {
		mustOK(t, s.CreateBucket("b"))
	}
	bodies := map[string][]byte{}
	for i := range n {
		body := []byte(fmt.Sprintf(`{"id":%d,"seed":%d,"name":"object-%05d","tags":["alpha","beta","gamma"],"pad":"%s"}`,
			i, seed, i, strings.Repeat(string(rune('a'+i%26)), 200+i%300)))
		key := fmt.Sprintf("k/%d/%05d", seed, i)
		_, err := s.PutObject("b", key, body, "application/json", nil)
		mustOK(t, err)
		bodies[key] = body
	}
	return bodies
}

func df52Exact(t *testing.T, s *Store, bodies map[string][]byte) {
	t.Helper()
	for k, want := range bodies {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: read differs (%v)", k, err)
		}
	}
}

func df52Maintain(t *testing.T, dir string, opt repackOptions) RepackResult {
	t.Helper()
	if opt.TargetBytes == 0 {
		opt.TargetBytes, opt.MaxLivePercent, opt.Compress, opt.Recompress = 1<<20, 100, true, true
	}
	res, err := repackStore(dir, opt)
	mustOK(t, err)
	return res
}

func df52Features(t *testing.T, dir string) []string {
	t.Helper()
	f, _ := readFormatVersion(t, dir)
	return f.Features
}

// df52ScanRecords is an index-independent recovery oracle for a format 2 pack:
// it walks the record headers from the pack header to the index offset the
// footer declares, decodes every payload under its codec (dictionaries from
// records recovered earlier in the same walk) and derives each record's full
// digest from its logical bytes, checking the 8-byte anchor in its header. It
// never reads an index entry.
func df52ScanRecords(path string) ([]packEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < packHeaderSize+packFooterSize || !bytes.Equal(b[:packHeaderSize], canonicalPackHeaderV2[:]) {
		return nil, errors.New("not a format 2 pack")
	}
	ft := b[len(b)-packFooterSize:]
	if crc32.Checksum(ft[:60], packCRC) != binary.LittleEndian.Uint32(ft[60:]) {
		return nil, errors.New("footer checksum")
	}
	end := int64(binary.LittleEndian.Uint64(ft[16:24]))
	if end < packHeaderSize || end > int64(len(b))-packFooterSize {
		return nil, errors.New("index offset")
	}
	var out []packEntry
	dicts := map[[32]byte]packDictValue{}
	var preset packDictValue
	for off := int64(packHeaderSize); off < end; {
		if off+packRecordHeaderSizeV2 > end {
			return out, errors.New("truncated record header")
		}
		h := b[off : off+packRecordHeaderSizeV2]
		e := packEntry{v2: true, off: uint64(off + packRecordHeaderSizeV2), logical: getU24(h[8:11]), stored: getU24(h[11:14]), codec: h[14]}
		if h[15] != 0 {
			return out, fmt.Errorf("record at %d: nonzero reserved byte", off)
		}
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return out, fmt.Errorf("record at %d: %w", off, err)
		}
		if int64(e.off)+int64(e.stored) > end {
			return out, fmt.Errorf("record at %d runs past the record area", off)
		}
		payload := b[e.off : e.off+uint64(e.stored)]
		var logical []byte
		var value packDictValue
		switch e.codec {
		case packCodecRaw, packCodecDict, packCodecPresetDict:
			logical = payload
			value = packDictValue{data: payload}
		case packCodecNativeDict: // either copy: the LZRC stream, or "ZSND" + the stream
			for _, mg := range []int{0, len(nativeDictCopyMagic)} {
				if mg > 0 && !bytes.HasPrefix(payload, []byte(nativeDictCopyMagic)) {
					continue
				}
				m := new(lzrcModel)
				m.reset()
				win := make([]byte, int(e.logical)-mg)
				if lzrcDecode(win, 0, payload[mg:], m) != nil {
					continue
				}
				full := append([]byte(nativeDictCopyMagic[:mg]), win...)
				if sum := sha256.Sum256(full); bytes.Equal(sum[:8], h[:8]) {
					logical, value = full, packDictValue{data: win, model: m, wins: newDictWins(win)}
					break
				}
			}
		default:
			dst := make([]byte, e.logical)
			got, derr := decodePackPayloadD(e.codec, payload, e.logical, [32]byte{}, dst, func(sum [32]byte) (packDictValue, error) {
				if sum == ([32]byte{}) {
					return preset, nil
				}
				d, ok := dicts[sum]
				if !ok {
					return packDictValue{}, errors.New("dictionary not recovered yet")
				}
				return d, nil
			}, false)
			switch {
			case derr == nil:
				logical = got
			case errors.Is(derr, errChunkCorrupt) && strings.Contains(derr.Error(), " is corrupt ("):
				logical = dst // decoded under the codec; only the (unknown) digest comparison failed
			default:
				return out, fmt.Errorf("record at %d: %w", off, derr)
			}
		}
		e.sha = sha256.Sum256(logical)
		if logical == nil || !bytes.Equal(e.sha[:8], h[:8]) {
			return out, fmt.Errorf("record at %d: digest anchor disagrees with the content", off)
		}
		if isPackDict(e.codec) {
			dicts[e.sha] = value
			if e.codec == packCodecPresetDict && preset.data == nil {
				preset = value
			}
		}
		out = append(out, e)
		off = int64(e.off) + int64(e.stored)
	}
	return out, nil
}

// TestDF52NewStoreWritesFormat2: a new store records packhdr2 at creation,
// maintenance writes format 2 packs (16-byte record headers) without moving
// the store's format, every read is exact and verify -deep passes; the index
// entry, footer and body identity keep the format 1 layout.
func TestDF52NewStoreWritesFormat2(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	if !slices.Contains(s.formatSnapshot().Features, packHeaderV2Feature) {
		t.Fatal("a new store must record packhdr2 at creation")
	}
	bodies := df52Fill(t, s, 300, 1)
	mustOK(t, s.Close())
	before := df52Features(t, dir)
	df52Maintain(t, dir, repackOptions{})
	if after := df52Features(t, dir); !slices.Equal(before, after) {
		t.Fatalf("maintenance moved the features: %v -> %v", before, after)
	}
	packs := df52Packs(t, dir)
	v2 := 0
	for _, p := range packs {
		if !df52PackV2(p) {
			continue
		}
		v2++
		_, entries, err := verifyPackFile(p)
		mustOK(t, err)
		next := uint64(packHeaderSize)
		for _, e := range entries {
			if !e.v2 || e.off != next+packRecordHeaderSizeV2 {
				t.Fatalf("%s: record at %d is not a 16-byte-header record", filepath.Base(p), e.off)
			}
			next = e.off + uint64(e.stored)
		}
		got, err := df52ScanRecords(p)
		mustOK(t, err)
		if len(got) != len(entries) {
			t.Fatalf("scan recovered %d of %d records", len(got), len(entries))
		}
		for i := range got {
			if got[i] != entries[i] {
				t.Fatalf("scan record %d = %+v, index %+v", i, got[i], entries[i])
			}
		}
	}
	if v2 == 0 {
		t.Fatalf("maintenance wrote no format 2 pack (%d packs)", len(packs))
	}
	s = b4OpenMaint(t, dir)
	defer s.Close()
	df52Exact(t, s, bodies)
	verifyDeepOK(t, s)
}

// TestDF52MigrationMixedPacks: a format 1 store (ZEROS3_PACK_FORMAT=1) keeps
// format 1 under maintenance and no feature; `repack -pack-format 2` records the
// fence first, then rewrites format 1 packs. A partial migration leaves format
// 1 and format 2 packs side by side; reads, verify -deep, reopen (canonical
// and locator-generation open) and a later full migration stay exact.
func TestDF52MigrationMixedPacks(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts and rewrites CDC packs
	dir := t.TempDir()
	t.Setenv("ZEROS3_PACK_FORMAT", "1")
	s := b4OpenMaint(t, dir)
	bodies := df52Fill(t, s, 200, 2)
	mustOK(t, s.Close())
	df52Maintain(t, dir, repackOptions{TargetBytes: 32 << 10, MaxLivePercent: 100, Compress: true, Recompress: true})
	if slices.Contains(df52Features(t, dir), packHeaderV2Feature) {
		t.Fatal("format 1 store raised packhdr2 in maintenance")
	}
	for _, p := range df52Packs(t, dir) {
		if df52PackV2(p) {
			t.Fatal("format 1 store wrote a format 2 pack")
		}
	}
	if _, err := repackStore(dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, PackFormat: 2}); err == nil {
		t.Fatal("-pack-format 2 was accepted with ZEROS3_PACK_FORMAT=1")
	}
	t.Setenv("ZEROS3_PACK_FORMAT", "")
	v1Before := len(df52Packs(t, dir))
	if v1Before < 3 {
		t.Fatalf("fixture: %d packs", v1Before)
	}
	// Partial: one source pack per pass.
	df52Maintain(t, dir, repackOptions{TargetBytes: 32 << 10, MaxLivePercent: 0, MaxSourcePacks: 1, PackFormat: 2})
	if !slices.Contains(df52Features(t, dir), packHeaderV2Feature) {
		t.Fatal("migration did not record packhdr2")
	}
	var v1, v2 int
	for _, p := range df52Packs(t, dir) {
		if df52PackV2(p) {
			v2++
		} else {
			v1++
		}
	}
	if v1 == 0 || v2 == 0 {
		t.Fatalf("want a mixed store, got %d format 1 and %d format 2 packs", v1, v2)
	}
	for _, lane := range []string{"canonical", "generation"} {
		var s *Store
		var err error
		if lane == "generation" {
			f, _ := readFormatVersion(t, dir)
			_, err = buildLocatorGeneration(dir, f)
			mustOK(t, err)
			s, err = openStoreWithFeatures(dir, true, true, false, true, false, storeResearch{})
		} else {
			s, err = OpenStore(dir)
		}
		mustOK(t, err)
		df52Exact(t, s, bodies)
		verifyDeepOK(t, s)
		mustOK(t, s.Close())
	}
	res := df52Maintain(t, dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 0, PackFormat: 2})
	if res.DryRun {
		t.Fatal("dry run")
	}
	for _, p := range df52Packs(t, dir) {
		if !df52PackV2(p) {
			t.Fatalf("pack %s still format 1 after the full migration", filepath.Base(p))
		}
	}
	s = b4OpenMaint(t, dir)
	defer s.Close()
	df52Exact(t, s, bodies)
	verifyDeepOK(t, s)
}

// TestDF52HeaderAndIndexDamage: every byte of a format 2 record header is
// bound to its index entry (a flip is detected by the read and by verify), a
// payload flip is a content hash mismatch, an index flip fails the index CRC at
// open, and a pack resealed with a valid footer, index CRC and body digest but
// one wrong anchor or length still fails verification.
func TestDF52HeaderAndIndexDamage(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	body := b4Body(52, 6000)
	b, err := s.newPackBuilder(tierHot, nil, 2)
	mustOK(t, err)
	other := b4Body(53, 3000)
	b.Add(sha256.Sum256(body), body)
	b.Add(sha256.Sum256(other), other)
	staged, entries, err := b.Finish()
	mustOK(t, err)
	if !entries[0].v2 {
		t.Fatal("builder of a new store did not write format 2")
	}
	pristine, err := os.ReadFile(staged)
	mustOK(t, err)
	os.Remove(staged)
	mustOK(t, s.Close())
	check := func(name string, mutate func([]byte) []byte, wantErr string) {
		t.Helper()
		p := filepath.Join(t.TempDir(), "x.pack")
		mustOK(t, os.WriteFile(p, mutate(slices.Clone(pristine)), 0o644))
		_, _, err := verifyPackFile(p)
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("%s: verify = %v, want %q", name, err, wantErr)
		}
	}
	reseal := func(b []byte) []byte { // valid index CRC, body digest and footer over b's records and index
		ft := b[len(b)-packFooterSize:]
		count := binary.LittleEndian.Uint64(ft[8:16])
		idx := binary.LittleEndian.Uint64(ft[16:24])
		index := b[idx : idx+count*packIndexEntrySize]
		body := sha256.Sum256(b[:idx+count*packIndexEntrySize])
		putPackFooterV(ft, count, idx, body, crc32.Checksum(index, packCRC), true)
		return b
	}
	hdr := int(entries[1].off) - packRecordHeaderSizeV2
	for i := range packRecordHeaderSizeV2 {
		check(fmt.Sprint("header byte ", i), func(b []byte) []byte { b[hdr+i] ^= 0x40; return reseal(b) }, "header disagrees")
	}
	check("payload", func(b []byte) []byte { b[entries[0].off+10] ^= 1; return reseal(b) }, "corrupt")
	check("index CRC", func(b []byte) []byte { b[entries[1].off+uint64(entries[1].stored)+5] ^= 1; return b }, "index checksum")
	check("unsealed payload", func(b []byte) []byte { b[entries[0].off+10] ^= 1; return b }, "")
	// A resealed index that names the other record's digest for record 0 (wrong mapping).
	check("wrong mapping", func(b []byte) []byte {
		idx := int(entries[1].off) + int(entries[1].stored)
		copy(b[idx:idx+32], entries[1].sha[:])
		return reseal(b)
	}, "")
	// Format 1 readers' structural rule: header and footer versions must agree.
	p := filepath.Join(t.TempDir(), "mixed.pack")
	mixed := slices.Clone(pristine)
	binary.LittleEndian.PutUint16(mixed[4:6], packFormatVersion)
	mustOK(t, os.WriteFile(p, mixed, 0o644))
	if _, _, err := statPackFile(p); err == nil || !strings.Contains(err.Error(), "footer version") {
		t.Fatalf("header/footer version mismatch accepted: %v", err)
	}
	// The scan oracle refuses a damaged anchor without consulting the index.
	q := filepath.Join(t.TempDir(), "anchor.pack")
	bad := slices.Clone(pristine)
	bad[hdr] ^= 1
	mustOK(t, os.WriteFile(q, bad, 0o644))
	if _, err := df52ScanRecords(q); err == nil || !strings.Contains(err.Error(), "anchor") {
		t.Fatalf("scan accepted a damaged anchor: %v", err)
	}
}

// FuzzDF52PackLayout: arbitrary bytes in a format 2 pack (resealed so the
// footer, index CRC and body digest are valid) never panic the layout parser
// or verifier, and every record verifyPackFile accepts decodes to the content
// its index digest names.
func FuzzDF52PackLayout(f *testing.F) {
	dir := f.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	if err != nil {
		f.Fatal(err)
	}
	comp := newPackCompressor()
	b, err := s.newPackBuilder(tierHot, comp, 3)
	if err != nil {
		f.Fatal(err)
	}
	for i, n := range []int{1, 700, 5000} {
		d := bytes.Repeat([]byte{byte('a' + i)}, n)
		b.Add(sha256.Sum256(d), d)
	}
	staged, _, err := b.Finish()
	if err != nil {
		f.Fatal(err)
	}
	seed, _ := os.ReadFile(staged)
	s.Close()
	f.Add(seed, uint16(20), byte(1), true)
	f.Add(seed, uint16(4), byte(2), true)
	f.Add(seed, uint16(30), byte(0x80), false)
	f.Fuzz(func(t *testing.T, base []byte, at uint16, x byte, reseal bool) {
		b := slices.Clone(base)
		if len(b) < packHeaderSize+packFooterSize {
			return
		}
		b[int(at)%len(b)] ^= x
		if reseal {
			ft := b[len(b)-packFooterSize:]
			count := binary.LittleEndian.Uint64(ft[8:16])
			idx := binary.LittleEndian.Uint64(ft[16:24])
			if count < 1<<16 && idx <= uint64(len(b)) && idx+count*packIndexEntrySize == uint64(len(b))-packFooterSize {
				index := b[idx : idx+count*packIndexEntrySize]
				body := sha256.Sum256(b[:idx+count*packIndexEntrySize])
				putPackFooterV(ft, count, idx, body, crc32.Checksum(index, packCRC), binary.LittleEndian.Uint16(b[4:6]) == packFormatV2)
			}
		}
		p := filepath.Join(t.TempDir(), "f.pack")
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		_, entries, err := verifyPackFile(p)
		if err != nil {
			return
		}
		pf, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer pf.Close()
		for _, e := range entries {
			data, err := decodePackPayloadD(e.codec, b[e.off:e.off+uint64(e.stored)], e.logical, e.sha, nil, fileDictFunc(pf, entries), true)
			if err != nil || sha256.Sum256(data) != e.sha || !packRecordHeaderOK(b[int64(e.off)-e.recHdr():], e) {
				t.Fatalf("verified pack holds a record that does not verify: %+v (%v)", e, err)
			}
		}
	})
}

// TestDF52OldBuildRefuses: the DF51 build (pack format 1 only) refuses a format
// 2 store by naming packhdr2 and leaves it byte-identical, for read-only and
// mutating commands alike; it reads a store kept at format 1 (ZEROS3_PACK_FORMAT=1)
// exactly, until `repack -pack-format 2` migrates that store, after which it
// refuses it too. This build reads both stores exactly.
func TestDF52OldBuildRefuses(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the DF51 binary")
	}
	old := buildBinaryAt(t, "e4958a4f35ee7c9386f7c76e807488dd503b74d1") // DF51 close
	refuses := func(dir string) {
		t.Helper()
		before := treeDigest(t, dir)
		for _, args := range [][]string{{"stats", "-store", dir}, {"verify", "-store", dir, "-deep"}, {"gc", "-store", dir, "-apply"}, {"repack", "-store", dir, "-apply"}} {
			out, errOut, code := runZeros3CLI(t, old, args...)
			if code == 0 || !strings.Contains(out+errOut, packHeaderV2Feature) {
				t.Fatalf("DF51 binary %v: code=%d out=%q err=%q", args, code, out, errOut)
			}
		}
		if treeDigest(t, dir) != before {
			t.Fatal("the DF51 binary changed a store it refused")
		}
	}
	reads := func(dir string, bodies map[string][]byte) {
		t.Helper()
		s, err := OpenStore(dir)
		mustOK(t, err)
		df52Exact(t, s, bodies)
		verifyDeepOK(t, s)
		mustOK(t, s.Close())
	}
	// A new store: format 2 packs after maintenance.
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	bodies := df52Fill(t, s, 120, 3)
	mustOK(t, s.Close())
	df52Maintain(t, dir, repackOptions{})
	refuses(dir)
	reads(dir, bodies)

	// A format 1 store: the old build verifies it deeply, then refuses it once migrated.
	t.Setenv("ZEROS3_PACK_FORMAT", "1")
	t.Setenv("ZEROS3_MANIFEST_BINARY", "zmf2") // DF71: the DF51 build reads ZMF2, not ZMF4
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "put")  // DF73: likewise ZJP1 frames, not the journalcompact2 generation
	t.Setenv("ZEROS3_PUBLICATION", "split")    // DF75: and the split writer (no txnpub fence)
	legacy := t.TempDir()
	s = b4OpenMaint(t, legacy)
	lb := df52Fill(t, s, 120, 4)
	mustOK(t, s.Close())
	df52Maintain(t, legacy, repackOptions{})
	if out, errOut, code := runZeros3CLI(t, old, "verify", "-store", legacy, "-deep"); code != 0 {
		t.Fatalf("DF51 binary cannot verify a format 1 store: %s %s", out, errOut)
	}
	t.Setenv("ZEROS3_PACK_FORMAT", "")
	df52Maintain(t, legacy, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 0, PackFormat: 2})
	for _, p := range df52Packs(t, legacy) {
		if !df52PackV2(p) {
			t.Fatalf("%s is still format 1", filepath.Base(p))
		}
	}
	refuses(legacy)
	reads(legacy, lb)
}

// TestDF52MigrationCrashMatrix: real SIGKILL of `repack -pack-format 2` at the
// format fence, while a format 2 pack is written and fsynced, at validation,
// before and after publication and around source retirement. After every cut
// the store opens, every acknowledged object reads exactly (independent oracle:
// the bodies written before the migration), verify -deep passes, the fence is
// present iff the cut came after it, and a rerun completes the migration.
func TestDF52MigrationCrashMatrix(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts and rewrites CDC packs
	if testing.Short() {
		t.Skip("subprocess crash matrix")
	}
	t.Setenv("ZEROS3_PACK_FORMAT", "1")
	base := t.TempDir()
	s := b4OpenMaint(t, base)
	bodies := df52Fill(t, s, 160, 5)
	mustOK(t, s.Close())
	df52Maintain(t, base, repackOptions{TargetBytes: 16 << 10, MaxLivePercent: 100, Compress: true, Recompress: true})
	t.Setenv("ZEROS3_PACK_FORMAT", "")
	if n := len(df52Packs(t, base)); n < 4 {
		t.Fatalf("fixture: %d format 1 packs", n)
	}
	points := []struct {
		point string
		occ   []int
	}{
		{hookPackFormatFence, []int{1}},
		{hookPackRecordWritten, []int{1, 7}},
		{hookPackBeforeSync, []int{1, 2}},
		{hookPackAfterSync, []int{1}},
		{hookPackValidated, []int{1, 2}},
		{hookPackBeforePublish, []int{1}},
		{hookPackAfterRename, []int{1}},
		{hookPackPublished, []int{2}},
		{hookBeforePackDelete, []int{1, 3}},
		{hookPackDeleted, []int{1}},
		{hookRepackDone, []int{1}},
	}
	cuts := 0
	for _, p := range points {
		for _, occ := range p.occ {
			dir := filepath.Join(t.TempDir(), "store")
			mustOK(t, os.CopyFS(dir, os.DirFS(base)))
			killed := runKilled(t, "df52migrate", dir, p.point, occ)
			if !killed {
				t.Fatalf("%s#%d was never reached", p.point, occ)
			}
			cuts++
			if !slices.Contains(df52Features(t, dir), packHeaderV2Feature) {
				t.Fatalf("%s#%d: killed after the fence, but packhdr2 is missing", p.point, occ)
			}
			s, err := OpenStore(dir)
			mustOK(t, err)
			df52Exact(t, s, bodies)
			verifyDeepOK(t, s)
			mustOK(t, s.Close())
			df52Maintain(t, dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 0, Compress: true, PackFormat: 2})
			for _, pk := range df52Packs(t, dir) {
				if !df52PackV2(pk) {
					t.Fatalf("%s#%d: rerun left format 1 pack %s", p.point, occ, filepath.Base(pk))
				}
			}
			s, err = OpenStore(dir)
			mustOK(t, err)
			df52Exact(t, s, bodies)
			verifyDeepOK(t, s)
			mustOK(t, s.Close())
		}
	}
	t.Logf("%d SIGKILL cuts", cuts)
}

// TestDF52RemoteStubKeepsFormat: offloading a format 2 pack keeps its format
// in the stub's header (the stub magic replaces only the pack magic), so the
// stub opens without remote requests and reads through the remote body are
// exact; recall restores the byte-identical format 2 pack.
func TestDF52RemoteStubKeepsFormat(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1_200_000)
	// Sealed segments and medium-object packs stay format 1 (written before
	// maintenance); a repack rewrites them as format 2.
	df52Maintain(t, dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true})
	before := map[string][]byte{}
	for _, p := range df52Packs(t, dir) {
		if !df52PackV2(p) {
			t.Fatalf("%s: maintenance of a new store left format 1", filepath.Base(p))
		}
		b, err := os.ReadFile(p)
		mustOK(t, err)
		before[filepath.Base(p)] = b
	}
	df22Init(t, dir, r, "stores/df52")
	s, err := OpenStore(dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatalf("nothing offloaded: %+v", rep)
	}
	mustOK(t, s.Close())
	stubs := 0
	for _, p := range df52Packs(t, dir) {
		b, err := os.ReadFile(p)
		mustOK(t, err)
		if string(b[:4]) != remoteStubMagic {
			continue
		}
		stubs++
		if h, err := stubPackHeader(b); err != nil || h != canonicalPackHeaderV2 {
			t.Fatalf("%s: stub header %x does not stand for a format 2 pack (%v)", filepath.Base(p), b[:packHeaderSize], err)
		}
	}
	if stubs == 0 {
		t.Fatal("no stub written")
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	df22ReadAll(t, s, bodies)
	verifyDeepOK(t, s)
	_, err = s.remoteRecall(nil, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	df22ReadAll(t, s, bodies)
	mustOK(t, s.Close())
	for _, p := range df52Packs(t, dir) {
		b, err := os.ReadFile(p)
		mustOK(t, err)
		if want, ok := before[filepath.Base(p)]; ok && !bytes.Equal(b, want) {
			t.Fatalf("%s: recalled pack differs from the original", filepath.Base(p))
		}
	}
	// A stub naming an unknown pack format is refused, never read as format 1.
	bad := append([]byte(remoteStubMagic), canonicalPackHeaderV2[4:]...)
	bad[4] = 3
	if _, err := stubPackHeader(bad); err == nil {
		t.Fatal("a stub of an unknown pack format was accepted")
	}
}

// TestDF52LocatorRunKeepsFormat: a locator run's pack entry records the pack
// format (byte 2) and rejects any other value there, so a run-loaded locator
// reads format 2 records at their 16-byte headers.
func TestDF52LocatorRunKeepsFormat(t *testing.T) {
	for _, v2 := range []bool{false, true} {
		p := locRunPack{info: packInfo{id: strings.Repeat("ab", 32), tier: tierCold, size: 4096, records: 3, stored: 100, logical: 200, v2: v2}, indexCRC: 7, rows: 3}
		buf := make([]byte, locRunPackEntry)
		mustOK(t, putLocRunPack(buf, &p))
		got, err := getLocRunPack(buf)
		mustOK(t, err)
		if got.info.v2 != v2 || got.info.recHdr() != packRecHdr(v2) {
			t.Fatalf("v2=%v: run entry decoded as v2=%v", v2, got.info.v2)
		}
		buf[2] = 2
		if _, err := getLocRunPack(buf); err == nil {
			t.Fatal("run entry with an unknown format byte accepted")
		}
	}
}
