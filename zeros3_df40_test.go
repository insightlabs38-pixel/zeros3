package main

// DF40: sealed journal history. These tests drive the production seal,
// open, read, verify, salvage and unseal paths and compare the logical
// journal and the namespace against an independent oracle: the exact raw
// journal bytes captured before sealing, and a replay of them.

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df40Oracle replays raw journal bytes independently of the store and
// returns the visible roots (bucket/key -> manifest sha) and history counts.
func df40Oracle(t *testing.T, raw []byte) (roots map[string]string, hist map[string]int, frames int) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "journal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "journal", "visibility.log"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	// The oracle declares the compact-payload features (it reads what the
	// journal says; DF73 added the second compact generation) but never
	// checkpoints, seals or writes compactly itself.
	format, _ := json.MarshalIndent(storeFormat{StoreFormatVersion: storeFormatVersion, CDCFormatVersion: cdcFormatVersion,
		HashAlgorithm: "sha256", StoreID: newUUIDv7(), Features: []string{journalCompactFeature, journalCompact2Feature}}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "FORMAT.json"), format, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	t.Setenv("ZEROS3_JOURNAL_SEAL", "off")
	s, err := openStore(dir, true, false)
	if err != nil {
		t.Fatalf("oracle open: %v", err)
	}
	defer s.Close()
	return df40Namespace(t, s), df40History(t, s), int(s.journal.nextSeq - 1)
}

func df40Namespace(t *testing.T, s *Store) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, b := range s.bucketNames() {
		after := ""
		for {
			pg, err := s.ListObjectsV2(b, "", "", after, 1000)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range pg.contents {
				e, err := s.lookupObject(b, c.key)
				if err != nil {
					t.Fatal(err)
				}
				out[b+"/"+c.key] = fmt.Sprintf("%s %x %d %s %s %d", e.manifestUUID, e.manifestSHA256, e.size, e.etag, e.contentType, e.seq)
			}
			if !pg.truncated {
				break
			}
			after = pg.lastConsumedKey
		}
	}
	return out
}

func df40History(t *testing.T, s *Store) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, b := range s.bucketNames() {
		for k := range df40Keys {
			h, _, err := s.ListVersions(b, k)
			if err == nil && len(h) > 0 {
				out[b+"/"+k] = len(h)
			}
		}
	}
	return out
}

var df40Keys = map[string]bool{}

// df40Churn applies n seeded mutations: puts, overwrites, deletes, copies.
func df40Churn(t *testing.T, s *Store, r *rand.Rand, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		k := fmt.Sprintf("pkg%02d/ünï/%04d.json", r.IntN(16), r.IntN(200))
		df40Keys[k] = true
		switch x := r.IntN(10); {
		case x < 7:
			body := []byte(fmt.Sprintf(`{"k":%q,"i":%d,"pad":%q}`, k, i, strings.Repeat("x", r.IntN(300))))
			if _, err := s.PutObject("b", k, body, "application/json", map[string]string{"i": fmt.Sprint(i)}); err != nil {
				t.Fatal(err)
			}
		case x < 9:
			if err := s.DeleteObject("b", k); err != nil && !errors.Is(err, errNoSuchKey) {
				t.Fatal(err)
			}
		default:
			if _, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: k, DstBucket: "b", DstKey: k + ".copy"}); err == nil {
				df40Keys[k+".copy"] = true
			} else if !errors.Is(err, errNoSuchKey) {
				t.Fatal(err)
			}
		}
	}
}

func df40Raw(t *testing.T, s *Store) []byte {
	t.Helper()
	end := s.journal.writeOffset
	b := make([]byte, end)
	if _, err := s.journal.log.ReadAt(b, 0); err != nil && err != io.EOF {
		t.Fatal(err)
	}
	return b
}

func df40Contents(t *testing.T, s *Store) map[string][32]byte {
	t.Helper()
	out := map[string][32]byte{}
	for k := range df40Namespace(t, s) {
		b, key, _ := strings.Cut(k, "/")
		_, data, err := s.GetObject(b, key)
		if err != nil {
			t.Fatalf("get %s: %v", k, err)
		}
		out[k] = sha256.Sum256(data)
	}
	return out
}

func df40Seal(t *testing.T, s *Store) SealReport {
	t.Helper()
	rep, err := s.maintainJournalSeal(1)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	return rep
}

func TestDF40SealRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if f := s.formatSnapshot(); slices.Contains(f.Features, journalSealFeature) || f.JournalSeal != journalSealAuto {
		t.Fatalf("a new store should be seal-eligible without the fence: %+v", f)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(40, 1))
	df40Churn(t, s, r, 600)
	before := df40Raw(t, s)
	rep := df40Seal(t, s)
	if rep.SealedEnd != int64(len(before)) || rep.NewSegments != 1 || !rep.Punched {
		t.Fatalf("seal report %+v, journal %d bytes", rep, len(before))
	}
	if !slices.Contains(s.formatSnapshot().Features, journalSealFeature) {
		t.Fatal("sealed without recording the journalseal feature")
	}
	if rep.LogAllocAfter >= rep.LogAllocBefore/2 {
		t.Fatalf("raw prefix not retired: %+v", rep)
	}
	if got := df40Raw(t, s); !bytes.Equal(got, before) {
		t.Fatal("the logical journal changed when sealed")
	}
	// The raw prefix is gone: a raw read sees a hole.
	z := make([]byte, 4096)
	if _, err := s.journal.f.ReadAt(z, 0); err != nil || !bytes.Equal(z, make([]byte, 4096)) {
		t.Fatalf("raw prefix still readable after the punch: %v", err)
	}
	df40Churn(t, s, r, 300)
	mid := df40Raw(t, s)
	rep2 := df40Seal(t, s)
	if rep2.SealedBefore != rep.SealedEnd || rep2.SealedEnd != int64(len(mid)) || rep2.Segments != 2 || rep2.NewSegments != 1 {
		t.Fatalf("incremental seal %+v", rep2)
	}
	df40Churn(t, s, r, 200) // an unsealed active tail
	all := df40Raw(t, s)
	if !bytes.HasPrefix(all, mid) {
		t.Fatal("logical journal prefix changed")
	}
	if err := s.nsConsolidate(true); err != nil { // B3: a checkpoint past the sealed end
		t.Fatal(err)
	}
	df40Churn(t, s, r, 20)
	all = df40Raw(t, s)
	ns, contents := df40Namespace(t, s), df40Contents(t, s)
	hist := df40History(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	oracleNS, oracleHist, frames := df40Oracle(t, all)
	if !maps.Equal(ns, oracleNS) || !maps.Equal(hist, oracleHist) || frames < 500 {
		for k, v := range ns {
			if oracleNS[k] != v {
				t.Logf("ns %s: store %q oracle %q", k, v, oracleNS[k])
			}
		}
		t.Fatalf("store and oracle disagree before reopen (%d frames; %d/%d roots, %d/%d histories)", frames, len(ns), len(oracleNS), len(hist), len(oracleHist))
	}
	for _, mode := range []string{"", "off"} {
		t.Run("checkpoint"+mode, func(t *testing.T) {
			t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", mode)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if s.journal.log.sealedEnd() != int64(len(mid)) {
				t.Fatalf("sealed end %d", s.journal.log.sealedEnd())
			}
			if !maps.Equal(df40Namespace(t, s), ns) || !maps.Equal(df40History(t, s), hist) || !maps.Equal(df40Contents(t, s), contents) {
				t.Fatal("reopened namespace differs")
			}
			if got := df40Raw(t, s); !bytes.Equal(got, all) {
				t.Fatal("reopened logical journal differs")
			}
			v, err := s.Verify(true)
			if err != nil || !v.OK() {
				t.Fatalf("deep verify: %v %+v", err, v.Issues)
			}
			if v.JournalFramesChecked != frames {
				t.Fatalf("deep verify checked %d frames, want %d", v.JournalFramesChecked, frames)
			}
		})
	}
	rep3, err := inspectJournal(dir)
	if err != nil || rep3.SealedStatus != "ok" || rep3.Damage != nil || rep3.SealedEnd != int64(len(mid)) ||
		rep3.ValidEnd != int64(len(all)) || rep3.SHA256 != fmt.Sprintf("%x", sha256.Sum256(all)) {
		t.Fatalf("inspect: %v %+v", err, rep3)
	}
	// Unseal is the rollback: a dense journal and no feature, same bytes.
	u, err := unsealJournalStore(dir)
	if err != nil || u.SealedEnd != int64(len(mid)) {
		t.Fatalf("unseal: %v %+v", err, u)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
	if err != nil || !bytes.Equal(raw, all) {
		t.Fatalf("unsealed journal differs: %v", err)
	}
	f, err := readStoreFormat(dir)
	if err != nil || f.sealEligible() {
		t.Fatalf("feature kept: %v %v", err, f.Features)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !maps.Equal(df40Contents(t, s), contents) || s.journal.log.sealedEnd() != 0 {
		t.Fatal("unsealed store differs")
	}
}

// df40SealedStore returns a closed store with two sealed segments and an
// active tail, and its logical journal.
func df40SealedStore(t *testing.T) (string, []byte) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(40, 2))
	df40Churn(t, s, r, 300)
	df40Seal(t, s)
	df40Churn(t, s, r, 300)
	df40Seal(t, s)
	df40Churn(t, s, r, 50)
	if err := s.nsConsolidate(true); err != nil { // a checkpoint over all of it
		t.Fatal(err)
	}
	all := df40Raw(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	return dir, all
}

func df40SegPaths(t *testing.T, dir string) []string {
	t.Helper()
	p, _ := filepath.Glob(filepath.Join(dir, "journal", journalHistoryDir, "seg-*.zjh"))
	slices.Sort(p)
	if len(p) != 2 {
		t.Fatalf("want 2 segments, have %v", p)
	}
	return p
}

func df40WantRefusal(t *testing.T, dir, what string) {
	t.Helper()
	for _, mode := range []string{"", "off"} {
		t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", mode)
		s, err := OpenStore(dir)
		if err == nil {
			s.Close()
			t.Fatalf("%s: open accepted damaged sealed history (checkpoint %q)", what, mode)
		}
		if !errors.Is(err, errSealedHistory) || !errors.Is(err, errJournalRefused) {
			t.Fatalf("%s: unexpected refusal %v", what, err)
		}
	}
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
	if s, err := OpenStoreShared(dir); err == nil {
		s.Close()
		t.Fatalf("%s: shared open accepted damaged sealed history", what)
	}
	rep, err := inspectJournal(dir)
	if err != nil || rep.SealedStatus != "refused" || !strings.HasPrefix(rep.Verdict, "refused") {
		t.Fatalf("%s: inspect: %v %+v", what, err, rep)
	}
	if _, err := salvageJournal(dir, 0, true); err == nil {
		t.Fatalf("%s: salvage cut through unverifiable sealed history", what)
	}
}

func TestDF40SealDamageRefuses(t *testing.T) {
	mutate := map[string]func(t *testing.T, dir string){
		"segment-bitflip": func(t *testing.T, dir string) {
			p := df40SegPaths(t, dir)[0]
			b, _ := os.ReadFile(p)
			b[sealSegHeaderSize+10] ^= 1
			os.WriteFile(p, b, 0o644)
		},
		"segment-missing": func(t *testing.T, dir string) { os.Remove(df40SegPaths(t, dir)[1]) },
		"segment-truncated": func(t *testing.T, dir string) {
			p := df40SegPaths(t, dir)[1]
			fi, _ := os.Stat(p)
			os.Truncate(p, fi.Size()-1)
		},
		"segments-swapped": func(t *testing.T, dir string) {
			p := df40SegPaths(t, dir)
			a, _ := os.ReadFile(p[0])
			b, _ := os.ReadFile(p[1])
			os.WriteFile(p[0], b, 0o644)
			os.WriteFile(p[1], a, 0o644)
		},
		"descriptor-missing": func(t *testing.T, dir string) {
			os.Remove(filepath.Join(dir, "journal", journalSealDesc))
		},
		"descriptor-bitflip": func(t *testing.T, dir string) {
			p := filepath.Join(dir, "journal", journalSealDesc)
			b, _ := os.ReadFile(p)
			b[40] ^= 0x80
			os.WriteFile(p, b, 0o644)
		},
		"descriptor-foreign": func(t *testing.T, dir string) {
			// Resealed with a valid digest but another store's tag.
			p := filepath.Join(dir, "journal", journalSealDesc)
			b, _ := os.ReadFile(p)
			d, err := decodeSealDesc(b)
			if err != nil {
				t.Fatal(err)
			}
			d.Store = storeTag("another store")
			os.WriteFile(p, d.encode(), 0o644)
		},
		"descriptor-wrong-digest": func(t *testing.T, dir string) {
			p := filepath.Join(dir, "journal", journalSealDesc)
			b, _ := os.ReadFile(p)
			d, _ := decodeSealDesc(b)
			d.Segs[0].SHA[0] ^= 1
			os.WriteFile(p, d.encode(), 0o644)
		},
		"descriptor-overstates-end": func(t *testing.T, dir string) {
			// A false descriptor claiming more history than the journal holds.
			p := filepath.Join(dir, "journal", journalSealDesc)
			b, _ := os.ReadFile(p)
			d, _ := decodeSealDesc(b)
			fi, _ := os.Stat(filepath.Join(dir, "journal", "visibility.log"))
			d.Segs[len(d.Segs)-1].End = fi.Size() + 100
			d.End = fi.Size() + 100
			d.Blocks = d.Blocks[:d.End/d.HashBlock]
			os.WriteFile(p, d.encode(), 0o644)
		},
		"index-resealed": func(t *testing.T, dir string) {
			// A malformed index whose outer digests are recomputed so they pass.
			p := df40SegPaths(t, dir)[0]
			b, _ := os.ReadFile(p)
			n := int(binary.BigEndian.Uint32(b[56:60]))
			at := len(b) - 32 - n*sealIndexEntrySize
			binary.BigEndian.PutUint32(b[at+8:], binary.BigEndian.Uint32(b[at+8:])+1)
			sum := sha256.Sum256(b[:len(b)-32])
			copy(b[len(b)-32:], sum[:])
			os.WriteFile(p, b, 0o644)
			dp := filepath.Join(dir, "journal", journalSealDesc)
			db, _ := os.ReadFile(dp)
			d, _ := decodeSealDesc(db)
			d.Segs[0].SHA = sha256.Sum256(b)
			os.WriteFile(dp, d.encode(), 0o644)
		},
		"block-crc-stale": func(t *testing.T, dir string) {
			// A seal-codec fault model: block 0 re-encoded with one frame
			// changed and that frame's own CRC recomputed (frame checks
			// pass), segment and descriptor digests recomputed, the index
			// CRC left as sealed. Only the block CRC (and checkpoint block
			// hashes) can refuse it.
			p := df40SegPaths(t, dir)[0]
			b, _ := os.ReadFile(p)
			n := int(binary.BigEndian.Uint32(b[56:60]))
			ix := len(b) - 32 - n*sealIndexEntrySize
			var blocks [][]byte
			for i := 0; i < n; i++ {
				e := b[ix+i*sealIndexEntrySize:]
				off, clen := binary.BigEndian.Uint64(e[12:20]), binary.BigEndian.Uint32(e[20:24])
				blocks = append(blocks, b[off:off+uint64(clen)])
			}
			plain, err := io.ReadAll(flate.NewReader(bytes.NewReader(blocks[0])))
			mustOK(t, err)
			for off := 0; off+journalHeaderSize < len(plain); {
				plen := int(binary.BigEndian.Uint32(plain[off+16:]))
				if plain[off+6] == recordTypePutObjectRootV2 {
					plain[off+journalHeaderSize+plen-1] ^= 0x01 // last payload byte
					crc := crc32.Checksum(plain[off:off+journalHeaderSize+plen], castagnoliTable)
					binary.BigEndian.PutUint32(plain[off+journalHeaderSize+plen:], crc)
					break
				}
				off += journalHeaderSize + plen + 4
			}
			var c bytes.Buffer
			fw, _ := flate.NewWriter(&c, 6)
			fw.Write(plain)
			fw.Close()
			blocks[0] = c.Bytes()
			out := append([]byte(nil), b[:sealSegHeaderSize]...)
			index := append([]byte(nil), b[ix:len(b)-32]...)
			for i, blk := range blocks {
				binary.BigEndian.PutUint64(index[i*sealIndexEntrySize+12:], uint64(len(out)))
				binary.BigEndian.PutUint32(index[i*sealIndexEntrySize+20:], uint32(len(blk)))
				out = append(out, blk...)
			}
			out = append(out, index...)
			sum := sha256.Sum256(out)
			out = append(out, sum[:]...)
			os.WriteFile(p, out, 0o644)
			dp := filepath.Join(dir, "journal", journalSealDesc)
			db, _ := os.ReadFile(dp)
			d, _ := decodeSealDesc(db)
			d.Segs[0].SHA, d.Segs[0].Size = sha256.Sum256(out), int64(len(out))
			os.WriteFile(dp, d.encode(), 0o644)
		},
		"block-resealed": func(t *testing.T, dir string) {
			// Valid DEFLATE of different bytes, every digest recomputed: the
			// block CRC and the checkpoint block hashes still refuse it.
			p := df40SegPaths(t, dir)[0]
			b, _ := os.ReadFile(p)
			b[sealSegHeaderSize+40] ^= 0x10
			sum := sha256.Sum256(b[:len(b)-32])
			copy(b[len(b)-32:], sum[:])
			os.WriteFile(p, b, 0o644)
			dp := filepath.Join(dir, "journal", journalSealDesc)
			db, _ := os.ReadFile(dp)
			d, _ := decodeSealDesc(db)
			d.Segs[0].SHA = sha256.Sum256(b)
			os.WriteFile(dp, d.encode(), 0o644)
		},
	}
	for _, name := range slices.Sorted(maps.Keys(mutate)) {
		t.Run(name, func(t *testing.T) {
			dir, _ := df40SealedStore(t)
			mutate[name](t, dir)
			if name == "block-resealed" || name == "block-crc-stale" {
				// Structure and digests verify; the block itself is caught when
				// read: a full replay or deep verify refuses, never a silent
				// skip. The checkpoint open does not read it.
				t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
				if s, err := OpenStore(dir); err == nil {
					s.Close()
					t.Fatal("full replay accepted a block that fails its CRC")
				} else if !errors.Is(err, errSealedHistory) {
					t.Fatalf("unexpected: %v", err)
				}
				t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				if v, err := s.Verify(true); err == nil && v.OK() {
					t.Fatal("deep verify accepted a block that fails its CRC")
				}
				return
			}
			df40WantRefusal(t, dir, name)
		})
	}
}

// df40PutPayloads returns the type-9 payloads of a journal stream.
func df40PutPayloads(t *testing.T, raw []byte) (compact, js int) {
	t.Helper()
	_, applyErr, err := scanJournalRange(bytes.NewReader(raw), 0, int64(len(raw)), 0, true, func(r journalRecord) error {
		if r.recType == recordTypePutObjectRootV2 {
			if journalIsBinPut(r.payload) {
				compact++
			} else {
				js++
			}
		}
		return nil
	})
	if err != nil || applyErr != nil {
		t.Fatal(err, applyErr)
	}
	return compact, js
}

// TestDF40CompactFrames: a new v1 store writes compact PUT payloads into v1
// frames once its journalcompact fence is durable; replay is exact against the
// oracle; a journal holding them without the fence refuses; the off switch
// keeps JSON.
func TestDF40CompactFrames(t *testing.T) {
	// DF73: new stores write the second compact generation; this test pins the
	// DF40 profile (ZJP1 behind journalcompact), which DF40-DF72 builds open.
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "put")
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	if f := s.formatSnapshot(); slices.Contains(f.Features, journalCompactFeature) || f.JournalCompact != journalSealAuto {
		t.Fatalf("fence or marker wrong before the first PUT: %+v", f)
	}
	r := rand.New(rand.NewPCG(40, 1))
	df40Churn(t, s, r, 300)
	if !slices.Contains(s.formatSnapshot().Features, journalCompactFeature) {
		t.Fatal("compact frames written without the fence")
	}
	raw := df40Raw(t, s)
	compact, js := df40PutPayloads(t, raw)
	if compact < 150 || js != 0 {
		t.Fatalf("compact=%d json=%d", compact, js)
	}
	want, hist := df40Namespace(t, s), df40History(t, s)
	mustOK(t, s.Close())
	oRoots, oHist, _ := df40Oracle(t, raw)
	if !maps.Equal(oRoots, want) || !maps.Equal(oHist, hist) {
		t.Fatal("oracle replay of compact frames differs from the live namespace")
	}
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	s, err = OpenStore(dir)
	mustOK(t, err)
	if !maps.Equal(df40Namespace(t, s), want) || !maps.Equal(df40History(t, s), hist) {
		t.Fatal("full replay of compact frames differs")
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("deep verify: %+v", v)
	}
	mustOK(t, s.Close())

	// Tamper: the fence withdrawn while compact frames remain.
	fp := filepath.Join(dir, "FORMAT.json")
	fb, err := os.ReadFile(fp)
	mustOK(t, err)
	mustOK(t, os.WriteFile(fp, bytes.Replace(fb, []byte(`"`+journalCompactFeature+`"`), []byte(`"journalseal"`), 1), 0o644))
	if s, err := OpenStore(dir); err == nil {
		s.Close()
		t.Fatal("opened compact frames without their fence")
	} else if !strings.Contains(err.Error(), "compact PUT lacks") {
		t.Fatalf("unexpected refusal: %v", err)
	}
	mustOK(t, os.WriteFile(fp, fb, 0o644))

	// The off switch: JSON payloads and no marker.
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "off")
	off := t.TempDir()
	s, err = OpenStore(off)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	df40Churn(t, s, r, 50)
	if f := s.formatSnapshot(); f.JournalCompact != "" || slices.Contains(f.Features, journalCompactFeature) {
		t.Fatalf("off switch left compact eligibility: %+v", f)
	}
	if c, _ := df40PutPayloads(t, df40Raw(t, s)); c != 0 {
		t.Fatal("off switch wrote compact payloads")
	}
	mustOK(t, s.Close())
}

// df40CompatStore builds a store with the current engine: compact/seal as the
// switches say, with churn when puts, sealed when seal.
func df40CompatStore(t *testing.T, puts, seal bool) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	if puts {
		df40Churn(t, s, rand.New(rand.NewPCG(39, 40)), 200)
	}
	if seal {
		if rep := df40Seal(t, s); !rep.Punched {
			t.Fatalf("seal did not retire the prefix: %+v", rep)
		}
	}
	mustOK(t, s.Close())
	return dir
}

// TestDF40Compat is the old/new binary matrix: DF39 (a87a40f) and a build that
// predates FORMAT features (dfbb) against DF40 stores, and DF40 against stores
// without the DF40 markers. Old builds refuse fenced stores without changing a
// byte; unfenced stores stay readable by them.
func TestDF40Compat(t *testing.T) {
	if testing.Short() {
		t.Skip("builds historical binaries")
	}
	t.Setenv("ZEROS3_PACK_FORMAT", "1")        // DF52: the cells test DF40's fences; pack format 2 is DF52's (TestDF52OldBuildRefuses)
	t.Setenv("ZEROS3_MANIFEST_BINARY", "zmf2") // DF71: likewise ZMF4 is DF71's (TestDF71FencesAndOlderBuilds)
	t.Setenv("ZEROS3_PUBLICATION", "split")    // DF75: likewise units (txnpub) are not DF40's
	df39 := buildBinaryAt(t, "a87a40f288f58495b4ec8049522ff31cd2fb4d43")
	prefeature := buildOldBinary(t)
	type cell struct {
		name        string
		compact     bool
		puts, seal  bool
		df39Opens   bool
		df39Message string
	}
	for _, c := range []cell{
		{"fresh-no-puts", true, false, false, true, ""},
		{"compact", true, true, false, false, journalCompactFeature},
		{"compact-sealed", true, true, true, false, journalCompactFeature},
		{"json-sealed", false, true, true, false, journalSealFeature},
		{"off", false, true, false, true, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !c.compact {
				t.Setenv("ZEROS3_JOURNAL_COMPACT", "off")
			}
			dir := df40CompatStore(t, c.puts, c.seal)
			before := treeDigest(t, dir)
			for _, args := range [][]string{{"stats", "-store", dir}, {"verify", "-store", dir}, {"gc", "-store", dir, "-apply"}} {
				out, errOut, code := runZeros3CLI(t, df39, args...)
				if c.df39Opens != (code == 0) || !c.df39Opens && !strings.Contains(out+errOut, c.df39Message) {
					t.Fatalf("DF39 %v: code=%d out=%q err=%q", args, code, out, errOut)
				}
				if !c.df39Opens && treeDigest(t, dir) != before {
					t.Fatal("DF39 changed a store it refused")
				}
			}
			if c.puts && (c.compact || c.seal) {
				for _, args := range [][]string{{"stats", "-store", dir}, {"verify", "-store", dir}} {
					if out, errOut, code := runZeros3CLI(t, prefeature, args...); code == 0 {
						t.Fatalf("pre-feature build %v accepted a fenced store: %q %q", args, out, errOut)
					}
				}
				if treeDigest(t, dir) != before {
					t.Fatal("the pre-feature build changed a store it refused")
				}
			}
			// The current engine reads every cell, deep.
			s, err := OpenStore(dir)
			mustOK(t, err)
			v, err := s.Verify(true)
			mustOK(t, err)
			if !v.OK() {
				t.Fatalf("deep verify: %+v", v)
			}
			mustOK(t, s.Close())
		})
	}
	// A store without the DF40 markers (as every earlier build creates them)
	// is written by DF40 in the old shape and stays readable by DF39.
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "off")
	t.Setenv("ZEROS3_JOURNAL_SEAL", "off")
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off")
	dir := df40CompatStore(t, true, false)
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "")
	t.Setenv("ZEROS3_JOURNAL_SEAL", "")
	t.Setenv("ZEROS3_MANIFEST_BINARY", "")
	s, err := OpenStore(dir)
	mustOK(t, err)
	df40Churn(t, s, rand.New(rand.NewPCG(1, 2)), 50)
	if rep := df40Seal(t, s); rep.Reason != "not sealable" {
		t.Fatalf("sealed a store without the marker: %+v", rep)
	}
	// No feature is raised, but "recgroup" when the retire-everything lane's hook published (grouped) records:
	// that one describes the authority record layout, not the journal shape (DF39 reads it).
	feats := slices.DeleteFunc(slices.Clone(s.formatSnapshot().Features), func(f string) bool { return f == agFeature && authCommitHook != nil })
	if c, _ := df40PutPayloads(t, df40Raw(t, s)); c != 0 || len(feats) != 0 {
		t.Fatalf("DF40 upgraded a marker-free store implicitly: features %v", s.formatSnapshot().Features)
	}
	mustOK(t, s.Close())
	if out, errOut, code := runZeros3CLI(t, df39, "verify", "-store", dir); code != 0 {
		t.Fatalf("DF39 refused a marker-free store DF40 wrote: %q %q", out, errOut)
	}
}

// df40Snapshot is everything a cut must preserve: the namespace, history
// counts, object contents and the exact logical journal bytes.
type df40Snapshot struct {
	ns      map[string]string
	hist    map[string]int
	content map[string][32]byte
	journal [32]byte
}

func df40Take(t *testing.T, s *Store) df40Snapshot {
	t.Helper()
	return df40Snapshot{df40Namespace(t, s), df40History(t, s), df40Contents(t, s), sha256.Sum256(df40Raw(t, s))}
}

func df40Same(t *testing.T, what string, a, b df40Snapshot) {
	t.Helper()
	if !maps.Equal(a.ns, b.ns) || !maps.Equal(a.hist, b.hist) || !maps.Equal(a.content, b.content) || a.journal != b.journal {
		t.Fatalf("%s: namespace %v history %v contents %v journal %v", what,
			maps.Equal(a.ns, b.ns), maps.Equal(a.hist, b.hist), maps.Equal(a.content, b.content), a.journal == b.journal)
	}
}

// df40CheckStore opens dir (with and without the checkpoint), compares it with
// want, deep-verifies and inspects it.
func df40CheckStore(t *testing.T, what, dir string, want df40Snapshot) {
	t.Helper()
	for _, ckpt := range []string{"", "off"} {
		t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", ckpt)
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatalf("%s: open (checkpoint %q): %v", what, ckpt, err)
		}
		df40Same(t, what, df40Take(t, s), want)
		v, err := s.Verify(true)
		mustOK(t, err)
		if !v.OK() {
			t.Fatalf("%s: deep verify: %+v", what, v)
		}
		mustOK(t, s.Close())
	}
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "")
	rep, err := inspectJournal(dir)
	mustOK(t, err)
	if rep.SealedStatus == "refused" {
		t.Fatalf("%s: inspect refused: %s", what, rep.SealedProblem)
	}
}

// TestDF40SealKill: a process SIGKILLed at every seal and unseal boundary (a
// first seal, an incremental seal, a rollback) leaves a store that opens to
// the same namespace, history, contents and logical journal bytes, deep
// verifies, and converges when the interrupted command is run again.
func TestDF40SealKill(t *testing.T) {
	if cut := os.Getenv("ZEROS3_DF40_KILL"); cut != "" {
		testHook = func(point string) {
			if point == cut {
				os.WriteFile(os.Getenv("ZEROS3_DF40_STORE")+".reached", []byte(cut), 0o644)
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		var err error
		if os.Getenv("ZEROS3_DF40_OP") == "unseal" {
			_, err = unsealJournalStore(os.Getenv("ZEROS3_DF40_STORE"))
		} else {
			_, err = sealJournalStore(os.Getenv("ZEROS3_DF40_STORE"), false, 1)
		}
		t.Fatalf("missed the requested cut: %v", err)
	}
	type cutCase struct{ op, stage, hook string }
	var cases []cutCase
	for _, stage := range []string{"first", "incremental"} {
		for _, h := range []string{hookSealSegmentStaged, hookSealBeforeDescriptor, hookSealDescriptorPublished, hookSealBeforePunch} {
			cases = append(cases, cutCase{"seal", stage, h})
		}
	}
	cases = append(cases, cutCase{"unseal", "sealed", hookUnsealDenseInstalled}, cutCase{"unseal", "sealed", hookUnsealDescriptorMoved})
	for _, c := range cases {
		t.Run(c.op+"-"+c.stage+"-"+c.hook, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			r := rand.New(rand.NewPCG(7, uint64(len(c.hook))))
			df40Churn(t, s, r, 400)
			if c.stage != "first" {
				df40Seal(t, s)
				df40Churn(t, s, r, 200)
				mustOK(t, s.nsConsolidate(true))
				df40Churn(t, s, r, 30)
			}
			want := df40Take(t, s)
			mustOK(t, s.Close())
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF40SealKill$")
			child.Env = append(os.Environ(), "ZEROS3_DF40_KILL="+c.hook, "ZEROS3_DF40_STORE="+dir, "ZEROS3_DF40_OP="+c.op)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", c.hook, err, out)
			}
			if b, _ := os.ReadFile(dir + ".reached"); string(b) != c.hook {
				t.Fatalf("readiness marker %q", b)
			}
			df40CheckStore(t, "after the cut", dir, want)
			if c.op == "unseal" {
				rep, err := unsealJournalStore(dir)
				mustOK(t, err)
				df40CheckStore(t, "unseal rerun", dir, want)
				f, err := readStoreFormat(dir)
				mustOK(t, err)
				if f.sealEligible() {
					t.Fatalf("still seal-eligible after the rerun: %+v %+v", f, rep)
				}
				if _, err := os.Stat(filepath.Join(dir, "journal", journalSealDesc)); !os.IsNotExist(err) {
					t.Fatal("descriptor left after the rollback")
				}
				return
			}
			rep, err := sealJournalStore(dir, false, 1)
			mustOK(t, err)
			if rep.Seal.Punched == false || rep.Seal.SealedEnd == 0 {
				t.Fatalf("rerun did not converge: %+v", rep.Seal)
			}
			df40CheckStore(t, "seal rerun", dir, want)
			// No staging debris survives the converged seal.
			ents, _ := os.ReadDir(filepath.Join(dir, "journal", journalHistoryDir))
			for _, e := range ents {
				if !strings.HasSuffix(e.Name(), ".zjh") {
					t.Fatalf("debris %s", e.Name())
				}
			}
		})
	}
}

// TestDF40ReopenReadsLittle (B3): with the checkpoint at the sealed end, an
// open reads one sealed block (the descriptor's last-frame binding) instead of
// re-hashing the sealed prefix; every segment file is still digested. A full
// replay reads every block.
func TestDF40ReopenReadsLittle(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	r := rand.New(rand.NewPCG(3, 3))
	for i := 0; i < 5000; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("k%05d", r.IntN(4000)), []byte(fmt.Sprint(i)), "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.nsConsolidate(true))
	rep := df40Seal(t, s)
	if rep.SealedEnd != s.ns.gen.meta.Offset || !rep.Punched {
		t.Fatalf("seal did not stop at the checkpoint: %+v (checkpoint %d)", rep, s.ns.gen.meta.Offset)
	}
	want := df40Take(t, s)
	blocks := 0
	for _, seg := range s.journal.log.st.Load().segs {
		idx, err := seg.index(s.journal.log.st.Load().desc.Store)
		mustOK(t, err)
		blocks += len(idx)
	}
	if blocks < 3 {
		t.Fatalf("fixture too small: %d blocks", blocks)
	}
	mustOK(t, s.Close())
	before := sealBlocksInflated.Load()
	s, err = OpenStore(dir)
	mustOK(t, err)
	if n := sealBlocksInflated.Load() - before; n > 1 {
		t.Fatalf("checkpoint open inflated %d of %d sealed blocks", n, blocks)
	}
	df40Same(t, "checkpoint open", df40Take(t, s), want)
	mustOK(t, s.Close())
	t.Setenv("ZEROS3_NAMESPACE_CHECKPOINT", "off")
	before = sealBlocksInflated.Load()
	s, err = OpenStore(dir)
	mustOK(t, err)
	if n := sealBlocksInflated.Load() - before; n < int64(blocks) {
		t.Fatalf("full replay inflated only %d of %d blocks", n, blocks)
	}
	mustOK(t, s.Close())
}

// TestDF40SealConcurrent: seals run while writers append, readers read current
// objects, version lists and the logical journal, and a shared opener holds
// the reader lease (the punch is deferred, then completed once it closes).
// Every acknowledged write survives and the logical journal never changes
// under a reader.
func TestDF40SealConcurrent(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < 300; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("w0/%03d", i), []byte(fmt.Sprint(i)), "text/plain", nil)
		mustOK(t, err)
	}
	shared, err := OpenStoreShared(dir)
	mustOK(t, err)
	prefix := df40Raw(t, s)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	acked := make([]map[string]string, 3)
	for w := range 3 {
		acked[w] = map[string]string{}
		wg.Go(func() {
			for i := 0; i < 250; i++ {
				k, body := fmt.Sprintf("w%d/%03d", w+1, i%60), fmt.Sprintf("%d-%d", w, i)
				if _, err := s.PutObject("b", k, []byte(body), "text/plain", nil); err != nil {
					t.Error(err)
					return
				}
				acked[w][k] = body
			}
		})
	}
	readErr := make(chan error, 4)
	var readers sync.WaitGroup
	readers.Go(func() {
		buf := make([]byte, len(prefix))
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := s.journal.log.ReadAt(buf, 0); err != nil || !bytes.Equal(buf, prefix) {
				readErr <- fmt.Errorf("logical prefix changed under a reader: %v", err)
				return
			}
			if _, _, err := s.ListVersions("b", "w0/007"); err != nil {
				readErr <- err
				return
			}
			if _, body, err := s.GetObject("b", "w0/123"); err != nil || string(body) != "123" {
				readErr <- fmt.Errorf("get: %q %v", body, err)
				return
			}
		}
	})
	deferred := 0
	var seals []SealReport
	for range 8 {
		rep, err := s.maintainJournalSeal(1)
		mustOK(t, err)
		if rep.PunchDeferred != "" {
			deferred++
		}
		seals = append(seals, rep)
	}
	wg.Wait()
	close(stop)
	readers.Wait()
	select {
	case err := <-readErr:
		t.Fatal(err)
	default:
	}
	if deferred == 0 {
		t.Fatalf("the shared opener's lease never deferred a punch: %+v", seals)
	}
	// The shared opener still reads its view through the raw file.
	if _, body, err := shared.GetObject("b", "w0/123"); err != nil || string(body) != "123" {
		t.Fatalf("shared opener: %q %v", body, err)
	}
	mustOK(t, shared.Close())
	rep, err := s.maintainJournalSeal(1)
	mustOK(t, err)
	if !rep.Punched {
		t.Fatalf("punch not completed after the shared opener closed: %+v", rep)
	}
	want := df40Take(t, s)
	for w, a := range acked {
		for k, body := range a {
			if _, got, err := s.GetObject("b", k); err != nil || string(got) != body {
				t.Fatalf("writer %d %s = %q %v want %q", w, k, got, err, body)
			}
		}
	}
	mustOK(t, s.Close())
	df40CheckStore(t, "after concurrent seals", dir, want)
}

// TestDF40ManagedBackupSealed: a DF38 managed backup of a sealed store captures
// the descriptor and segments; reader and local restores open to the same
// logical journal, namespace and contents and deep-verify; sealing the source
// again after the capture does not disturb the backup.
func TestDF40ManagedBackupSealed(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df40", 4, 0)
	s, err := OpenStore(dir)
	mustOK(t, err)
	for i := 0; i < 400; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("small/%03d", i%150), []byte(fmt.Sprint(i)), "text/plain", nil)
		mustOK(t, err)
	}
	if rep := df40Seal(t, s); !rep.Punched || rep.SealedEnd == 0 {
		t.Fatalf("seal: %+v", rep)
	}
	want := df40Take(t, s)
	mustOK(t, s.Close())
	art := filepath.Join(t.TempDir(), "backup")
	df38Backup(t, dir, art)
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	for i := 0; i < 100; i++ {
		_, err := s.PutObject("b", fmt.Sprintf("later/%03d", i), []byte("x"), "text/plain", nil)
		mustOK(t, err)
	}
	df40Seal(t, s)
	mustOK(t, s.Close())
	for _, mode := range []string{remoteRoleReader, "local"} {
		dest := filepath.Join(t.TempDir(), mode)
		df38Restore(t, art, dest, mode)
		if _, err := os.Stat(filepath.Join(dest, "journal", journalSealDesc)); err != nil {
			t.Fatalf("%s restore lacks the descriptor: %v", mode, err)
		}
		df38Read(t, dest, bodies)
		var rs *Store
		if mode == remoteRoleReader {
			rs, err = OpenStoreShared(dest)
		} else {
			rs, err = OpenStore(dest)
		}
		mustOK(t, err)
		df40Same(t, mode+" restore", df40Take(t, rs), want)
		v, err := rs.Verify(true)
		mustOK(t, err)
		if !v.OK() {
			t.Fatalf("%s restore deep verify: %+v", mode, v)
		}
		mustOK(t, rs.Close())
	}
}

// TestDF40SealWriteFault: a seal whose writes fail for real (RLIMIT_FSIZE in a
// child process: EFBIG on the segment, then on the descriptor) returns an error
// and leaves the store as it was; the next seal converges.
func TestDF40SealWriteFault(t *testing.T) {
	if limit := os.Getenv("ZEROS3_DF40_FSIZE"); limit != "" {
		signal.Ignore(syscall.SIGXFSZ)
		n, _ := strconv.ParseUint(limit, 10, 64)
		mustOK(t, syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: n, Max: n}))
		_, err := sealJournalStore(os.Getenv("ZEROS3_DF40_STORE"), false, 1)
		if err == nil {
			t.Fatal("seal succeeded under the file-size limit")
		}
		t.Logf("FAULT %v", err)
		return
	}
	build := func(t *testing.T) (string, df40Snapshot) {
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		df40Churn(t, s, rand.New(rand.NewPCG(5, 5)), 1500)
		want := df40Take(t, s)
		mustOK(t, s.Close())
		return dir, want
	}
	// A dry run sizes the segment so the second limit fails halfway through it.
	dry, _ := build(t)
	dr, err := sealJournalStore(dry, false, 1)
	mustOK(t, err)
	seg := dr.Seal.NewStored
	for _, limit := range []int64{8 << 10, seg / 2} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			dir, want := build(t)
			child := exec.Command(os.Args[0], "-test.run=^TestDF40SealWriteFault$", "-test.v")
			child.Env = append(os.Environ(), fmt.Sprintf("ZEROS3_DF40_FSIZE=%d", limit), "ZEROS3_DF40_STORE="+dir)
			out, err := child.CombinedOutput()
			if err != nil || !bytes.Contains(out, []byte("FAULT")) {
				t.Fatalf("child: %v\n%s", err, out)
			}
			t.Logf("%s", bytes.TrimSpace(out[bytes.Index(out, []byte("FAULT")):][:min(200, len(out)-bytes.Index(out, []byte("FAULT")))]))
			df40CheckStore(t, "after the fault", dir, want)
			if _, err := os.Stat(filepath.Join(dir, "journal", journalSealDesc)); !os.IsNotExist(err) {
				t.Fatal("a failed first seal published a descriptor")
			}
			rep, err := sealJournalStore(dir, false, 1)
			mustOK(t, err)
			if !rep.Seal.Punched {
				t.Fatalf("no convergence: %+v", rep.Seal)
			}
			df40CheckStore(t, "after the retry", dir, want)
		})
	}
}

// TestDF40PrefeatureBinaryManifests (Phase C evidence): a build that predates
// FORMAT features, given a store whose journal is JSON but whose manifests are
// binary, fails stats and refuses gc ("refusing to delete anything"); every
// object still reads exactly afterwards. (That build converts format 1 segment
// files into packs when it opens a store, content-preserving; it never lists DF61
// format 2 segments, which it would delete as bad headers under the ".seg" name.)
func TestDF40PrefeatureBinaryManifests(t *testing.T) {
	g1CDCSpecific(t, "storelevel") // DF40: asserts the manifestbin refusal; body records raise the format level above the old build
	if testing.Short() {
		t.Skip("builds a historical binary")
	}
	prefeature := buildOldBinary(t)
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "off")
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	s.writeBinaryManifests = true
	bodies := map[string][]byte{}
	for i := 0; i < 40; i++ {
		k := fmt.Sprintf("k%02d", i%25)
		bodies[k] = []byte(strings.Repeat(k, 2000+i))
		_, err := s.PutObject("b", k, bodies[k], "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	if _, errOut, code := runZeros3CLI(t, prefeature, "stats", "-store", dir); code == 0 || !strings.Contains(errOut, "manifest") {
		t.Fatalf("pre-feature stats: code=%d %q", code, errOut)
	}
	if _, errOut, code := runZeros3CLI(t, prefeature, "gc", "-store", dir, "-apply"); code == 0 || !strings.Contains(errOut, "refusing to delete anything") {
		t.Fatalf("pre-feature gc: code=%d %q", code, errOut)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for k, b := range bodies {
		if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s after the old build: %v", k, err)
		}
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("deep verify after the old build: %+v", v)
	}
}

// df40LegacyForms makes the stores a test creates use JSON journal payloads and JSON manifests, the forms before
// DF40. It is for tests whose claim concerns another fence or reads those records with an independent JSON
// reader; why states which. Stores created with the DF40 defaults are covered by the TestDF40 tests.
func df40LegacyForms(t *testing.T, why string) {
	t.Helper()
	if why == "" {
		t.Fatal("df40LegacyForms needs a reason")
	}
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "off")
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off")
	t.Setenv("ZEROS3_PACK_FORMAT", "1")     // DF52: pack format 2 (packhdr2) is likewise a form older builds refuse
	t.Setenv("ZEROS3_PUBLICATION", "split") // DF75: and publication units (txnpub) on new stores
}
