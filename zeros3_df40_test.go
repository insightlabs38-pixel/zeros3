package main

// DF40: sealed journal history. These tests drive the production seal,
// open, read, verify, salvage and unseal paths and compare the logical
// journal and the namespace against an independent oracle: the exact raw
// journal bytes captured before sealing, and a replay of them.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
	// The oracle declares the compact-payload feature (it reads what the
	// journal says) but never checkpoints, seals or writes compactly itself.
	format, _ := json.MarshalIndent(storeFormat{StoreFormatVersion: storeFormatVersion, CDCFormatVersion: cdcFormatVersion,
		HashAlgorithm: "sha256", StoreID: newUUIDv7(), Features: []string{journalCompactFeature}}, "", "  ")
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
			if name == "block-resealed" {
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
			if bytes.HasPrefix(r.payload, []byte(journalBinPut)) {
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
	dir := df40CompatStore(t, true, false)
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "")
	t.Setenv("ZEROS3_JOURNAL_SEAL", "")
	s, err := OpenStore(dir)
	mustOK(t, err)
	df40Churn(t, s, rand.New(rand.NewPCG(1, 2)), 50)
	if rep := df40Seal(t, s); rep.Reason != "not sealable" {
		t.Fatalf("sealed a store without the marker: %+v", rep)
	}
	if c, _ := df40PutPayloads(t, df40Raw(t, s)); c != 0 || len(s.formatSnapshot().Features) != 0 {
		t.Fatal("DF40 upgraded a marker-free store implicitly")
	}
	mustOK(t, s.Close())
	if out, errOut, code := runZeros3CLI(t, df39, "verify", "-store", dir); code != 0 {
		t.Fatalf("DF39 refused a marker-free store DF40 wrote: %q %q", out, errOut)
	}
}
