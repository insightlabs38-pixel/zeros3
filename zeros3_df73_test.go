package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// DF73: compact DELETE payloads (ZJD1) on the compact PUT root codec.

func df73RandomDelete(r *rand.Rand) journalDeleteObjectPayloadV2 {
	p, _ := df69RandomPut(r)
	prev := p.Previous
	if prev == nil {
		var old [32]byte
		old[1] = byte(r.Uint32())
		prev = &journalArchivedVersionPayload{VersionID: p.VersionID, ManifestUUID: p.ManifestUUID,
			ManifestSHA256: hex.EncodeToString(old[:]), Size: p.Size, ETag: p.ETag, ContentType: p.ContentType,
			ArchivedAt: time.Unix(r.Int64N(1<<34)-1<<33, r.Int64N(1e9)).UTC()}
	}
	prev.Reason = historyReasonDeleted
	return journalDeleteObjectPayloadV2{Bucket: p.Bucket, Key: p.Key, Archived: *prev}
}

// df73CheckBinDelete decodes data both ways and checks they agree; a valid
// payload must also re-encode to the same bytes (one encoding per value).
func df73CheckBinDelete(t *testing.T, data []byte) {
	t.Helper()
	ref, refErr := decodeJournalBinDelete(data)
	var p journalDeleteObjectPayloadV2
	var ck string
	in := &strIntern{m: map[string]string{}}
	sum, err := decodeJournalBinDeleteTo(data, &p, in, &ck)
	if fmt.Sprint(refErr) != fmt.Sprint(err) {
		t.Fatalf("error %v, reference %v", err, refErr)
	}
	if err != nil {
		return
	}
	if hex.EncodeToString(sum[:]) != ref.Archived.ManifestSHA256 || ck != nsKey(ref.Bucket, ref.Key) {
		t.Fatal("digest or namespace key differs")
	}
	p.Archived.ManifestSHA256 = ref.Archived.ManifestSHA256
	if p != ref {
		t.Fatalf("payload %+v, want %+v", p, ref)
	}
	if again := encodeJournalBinDelete(ref); !bytes.Equal(again, data) {
		t.Fatalf("decoded payload re-encodes differently:\n%x\n%x", data, again)
	}
}

// Compact DELETE carries exactly what the JSON payload carries.
func TestDF73BinDeleteRoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(73, 1))
	encoded := 0
	for range 5000 {
		p := df73RandomDelete(r)
		data := encodeJournalBinDelete(p)
		if data == nil {
			continue
		}
		encoded++
		got, err := decodeJournalBinDelete(data)
		mustOK(t, err)
		if got != p {
			t.Fatalf("round trip %+v, want %+v", got, p)
		}
		js, _ := json.Marshal(p)
		viaJSON, err := decodeDeleteV2JSON(js, nil)
		mustOK(t, err)
		if viaJSON != got {
			t.Fatalf("compact %+v, JSON %+v", got, viaJSON)
		}
		if len(data) >= len(js) {
			t.Fatalf("compact %d B not smaller than JSON %d B", len(data), len(js))
		}
		df73CheckBinDelete(t, data)
		for range 8 {
			d := bytes.Clone(data)
			switch r.IntN(3) {
			case 0:
				d[r.IntN(len(d))] ^= byte(1 + r.IntN(255))
			case 1:
				d = d[:r.IntN(len(d))]
			default:
				d = append(d, byte(r.Uint32()))
			}
			df73CheckBinDelete(t, d)
		}
	}
	if encoded < 1000 {
		t.Fatalf("encoded %d", encoded)
	}
}

// Shapes the compact root does not hold stay JSON.
func TestDF73BinDeleteFallbacks(t *testing.T) {
	base := df73RandomDelete(rand.New(rand.NewPCG(73, 2)))
	base.Archived.ETag = strings.Repeat("ab", 16)
	if encodeJournalBinDelete(base) == nil {
		t.Fatal("ordinary delete fell back to JSON")
	}
	for name, mut := range map[string]func(*journalDeleteObjectPayloadV2){
		"reason": func(p *journalDeleteObjectPayloadV2) { p.Archived.Reason = historyReasonOverwritten },
		"local": func(p *journalDeleteObjectPayloadV2) {
			p.Archived.ArchivedAt = p.Archived.ArchivedAt.In(time.FixedZone("x", 3600))
		},
		"year": func(p *journalDeleteObjectPayloadV2) {
			p.Archived.ArchivedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		},
		"uuid": func(p *journalDeleteObjectPayloadV2) { p.Archived.ManifestUUID = "legacy-id" },
		"upper": func(p *journalDeleteObjectPayloadV2) {
			p.Archived.ManifestUUID = strings.ToUpper(p.Archived.ManifestUUID)
		},
		"version":   func(p *journalDeleteObjectPayloadV2) { p.Archived.VersionID = "v1" },
		"digest":    func(p *journalDeleteObjectPayloadV2) { p.Archived.ManifestSHA256 = "zz" },
		"size":      func(p *journalDeleteObjectPayloadV2) { p.Archived.Size = -1 },
		"utf8 key":  func(p *journalDeleteObjectPayloadV2) { p.Key = "\xff" },
		"no bucket": func(p *journalDeleteObjectPayloadV2) { p.Bucket = "" },
		"utf8 type": func(p *journalDeleteObjectPayloadV2) { p.Archived.ContentType = "\xfe" },
	} {
		p := base
		mut(&p)
		if b := encodeJournalBinDelete(p); b != nil {
			t.Errorf("%s: encoded %x", name, b)
		}
	}
}

// A pinned payload: the encoding is part of the store format.
func TestDF73BinDeleteGolden(t *testing.T) {
	sum := [32]byte{1, 2, 3}
	p := journalDeleteObjectPayloadV2{Bucket: "b", Key: "dir/k", Archived: journalArchivedVersionPayload{
		VersionID: "01900000-0000-7000-8000-000000000002", ManifestUUID: "01900000-0000-7000-8000-000000000001",
		ManifestSHA256: hex.EncodeToString(sum[:]), Size: 300, ETag: strings.Repeat("0f", 16), ContentType: "text/plain",
		ArchivedAt: time.Unix(1700000000, 5).UTC(), Reason: historyReasonDeleted}}
	// ZJD1 | "b" | "dir/k" | flags MD5+version | UUID | digest | size 300 | version | MD5 | type 3 ("text/plain") | zigzag seconds | nanos
	const want = "5a4a44310162056469722f6b03019000000000700080000000000000010102030000000000000000000000000000000000000000000000000000000000ac02019000000000700080000000000000020f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0380c49fd50c05"
	got := hex.EncodeToString(encodeJournalBinDelete(p))
	if got != want {
		t.Fatalf("golden changed:\n got %s\nwant %s", got, want)
	}
}

func FuzzDF73BinDeleteDecode(f *testing.F) {
	r := rand.New(rand.NewPCG(73, 3))
	for range 8 {
		if data := encodeJournalBinDelete(df73RandomDelete(r)); data != nil {
			f.Add(data)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) { df73CheckBinDelete(t, data) })
}

func df73Frames(t *testing.T, dir string) map[byte][][]byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "journal", "visibility.log"))
	mustOK(t, err)
	out := map[byte][][]byte{}
	_, aerr, err := scanJournalRange(bytes.NewReader(data), 0, int64(len(data)), 0, true, func(r journalRecord) error {
		out[r.recType] = append(out[r.recType], r.payload)
		return nil
	})
	mustOK(t, err)
	mustOK(t, aerr)
	return out
}

// New stores write compact DELETEs behind their fence; replay (full and
// from a checkpoint) reproduces the live namespace and history exactly; the
// DF40 profile (ZEROS3_JOURNAL_COMPACT=put) keeps JSON DELETEs and no fence.
func TestDF73StoreCompactDelete(t *testing.T) {
	for _, profile := range []string{"", "put", "off"} {
		t.Run("profile="+profile, func(t *testing.T) {
			if profile != "" {
				t.Setenv("ZEROS3_JOURNAL_COMPACT", profile)
			}
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			if f := s.formatSnapshot(); slices.Contains(f.Features, journalCompact2Feature) {
				t.Fatal("fence raised before any delete")
			}
			var keys []string
			for i := range 30 {
				keys = append(keys, fmt.Sprintf("d%d/k%02d", i%3, i))
			}
			r := rand.New(rand.NewPCG(73, 4))
			for i := range 500 {
				k := keys[r.IntN(len(keys))]
				if r.IntN(4) == 0 {
					_ = s.DeleteObject("b", k)
					continue
				}
				_, err := s.PutObject("b", k, []byte(fmt.Sprint("v", i)), []string{"text/plain", "", "x/y"}[i%3], nil)
				mustOK(t, err)
				if i == 250 {
					mustOK(t, s.nsConsolidate(true))
				}
			}
			keep := 1
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			mustOK(t, err)
			mustOK(t, s.ApplyHistoryPrune(&res))
			s.mu.Lock()
			live := df69Dump(t, s, keys)
			s.mu.Unlock()
			fenced := slices.Contains(s.formatSnapshot().Features, journalCompact2Feature)
			mustOK(t, s.Close())
			frames := df73Frames(t, dir)
			compact := 0
			for _, p := range frames[recordTypeDeleteObjectRootV2] {
				if bytes.HasPrefix(p, []byte(journalBinDelete)) {
					compact++
				}
			}
			wantCompact := profile == ""
			if len(frames[recordTypeDeleteObjectRootV2]) == 0 || (compact == len(frames[recordTypeDeleteObjectRootV2])) != wantCompact ||
				(compact == 0) == wantCompact || fenced != wantCompact {
				t.Fatalf("profile %q: %d of %d DELETEs compact, fenced %v", profile, compact, len(frames[recordTypeDeleteObjectRootV2]), fenced)
			}
			for _, ckpt := range []bool{false, true} {
				for _, shared := range []bool{false, true} {
					var s *Store
					if shared {
						s, err = OpenStoreShared(dir)
					} else {
						s, err = openStore(dir, false, ckpt)
					}
					mustOK(t, err)
					s.mu.Lock()
					got := df69Dump(t, s, keys)
					s.mu.Unlock()
					mustOK(t, s.Close())
					if got != live {
						t.Fatalf("checkpoint=%v shared=%v: replayed namespace differs\nlive:\n%s\nreplayed:\n%s", ckpt, shared, live, got)
					}
				}
			}
		})
	}
}

// ZJP2/ZJD1 frames without their fence are refused, not applied, and the
// refusal changes nothing on disk.
func TestDF73CompactDeleteRequiresFence(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", []byte("x"), "", nil)
	mustOK(t, err)
	mustOK(t, s.DeleteObject("b", "k"))
	mustOK(t, s.Close())
	path := filepath.Join(dir, "FORMAT.json")
	f, err := readStoreFormat(dir)
	mustOK(t, err)
	f.Features = slices.DeleteFunc(f.Features, func(x string) bool { return x == journalCompact2Feature })
	data, _ := json.MarshalIndent(f, "", "  ")
	mustOK(t, os.WriteFile(path, data, 0o644))
	log := filepath.Join(dir, "journal", "visibility.log")
	before, _ := os.ReadFile(log)
	// Shared readers reread FORMAT.json and must still refuse (DF73 review:
	// the reread used to count as permission by itself, for ZJP1 too).
	if r, err := OpenStoreShared(dir); err == nil {
		r.Close()
		t.Fatal("shared open accepted an unfenced compact frame")
	} else if !strings.Contains(err.Error(), "lacks its required format marker") {
		t.Fatalf("shared open: %v", err)
	}
	for _, ckpt := range []bool{false, true} {
		s, err := openStore(dir, true, ckpt)
		if err == nil {
			s.Close()
			t.Fatalf("checkpoint=%v: unfenced compact DELETE accepted", ckpt)
		}
		if !strings.Contains(err.Error(), "lacks its required format marker") {
			t.Fatalf("checkpoint=%v: %v", ckpt, err)
		}
	}
	after, _ := os.ReadFile(log)
	if !bytes.Equal(before, after) {
		t.Fatal("refused open changed the journal")
	}
}

// A shared open that loaded FORMAT.json before the owner raised the DELETE
// fence adopts the raised format when it meets the compact frame (DF41).
func TestDF73SharedOpenAfterDeleteFence(t *testing.T) {
	dir := t.TempDir()
	w, err := OpenStore(dir)
	mustOK(t, err)
	defer w.Close()
	mustOK(t, w.CreateBucket("b"))
	_, err = w.PutObject("b", "k", []byte("x"), "", nil)
	mustOK(t, err)
	_, err = w.PutObject("b", "keep", []byte("y"), "", nil)
	mustOK(t, err)
	fired := false
	testHook = func(p string) {
		if p == hookOpenAfterFormat && !fired {
			fired = true
			if err := w.DeleteObject("b", "k"); err != nil {
				t.Error(err)
			}
		}
	}
	defer func() { testHook = nil }()
	r, err := OpenStoreShared(dir)
	testHook = nil
	if !fired {
		t.Fatal("hook did not fire")
	}
	mustOK(t, err)
	defer r.Close()
	if e, err := r.objFind("b", "k"); err != nil || e != nil {
		t.Fatalf("deleted key still visible: %v %v", e, err)
	}
	h, err := r.histFind("b", "k")
	mustOK(t, err)
	if len(h) != 1 || h[0].reason != historyReasonDeleted {
		t.Fatalf("history %+v", h)
	}
}

// j1 cursors (DF73): the contract TestFB10JournalCursorAndBenignX14 pins for
// J2, on a v1 journal, across checkpoint adoption, sealing and reopen, with
// several prefix blocks so verified block hashes are reused.
func TestDF73JournalCursorJ1(t *testing.T) {
	splitJournalWriter(t) // DF75: the cursor's rollback refusal on a cut journal; with units the same cut is a pending unit (degraded view)
	oldNS, oldCur := nsHashBlock, journalCursorBlock
	nsHashBlock, journalCursorBlock = 4096, 4096
	t.Cleanup(func() { nsHashBlock, journalCursorBlock = oldNS, oldCur })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	put := func(i int) {
		_, err := s.PutObject("b", fmt.Sprintf("k%03d", i%40), []byte(fmt.Sprint("v", i)), "text/plain", nil)
		mustOK(t, err)
	}
	for i := range 100 {
		put(i)
	}
	before, err := readJournalCursor(dir, nil)
	mustOK(t, err)
	if before.Format != "j1" || before.Block != 4096 || before.Offset < 3*4096 {
		t.Fatalf("cursor %+v", before)
	}
	for i := 100; i < 150; i++ {
		put(i)
		if i%10 == 0 {
			_ = s.DeleteObject("b", fmt.Sprintf("k%03d", i%40))
		}
	}
	mustOK(t, s.nsConsolidate(true))
	mid, err := readJournalCursor(dir, &before)
	mustOK(t, err)
	df40Seal(t, s)
	for i := 150; i < 200; i++ {
		put(i)
	}
	after, err := readJournalCursor(dir, &before)
	mustOK(t, err)
	if _, err := readJournalCursor(dir, &mid); err != nil {
		t.Fatalf("cursor taken before the seal and checkpoint no longer verifies: %v", err)
	}
	if after.Offset <= mid.Offset || mid.Offset <= before.Offset || after.Epoch != before.Epoch ||
		after.Sequence <= before.Sequence || after.Digest == before.Digest || after.StoreID != before.StoreID {
		t.Fatalf("unexpected lineage movement: %+v -> %+v -> %+v", before, mid, after)
	}
	if again, err := readJournalCursor(dir, &after); err != nil || again != after {
		t.Fatalf("tail cursor not reproducible: %+v %v", again, err)
	}
	for name, mut := range map[string]func(*journalCursor){
		"epoch":    func(c *journalCursor) { c.Epoch = strings.Repeat("0", 64) },
		"store":    func(c *journalCursor) { c.StoreID = "01900000-0000-7000-8000-000000000000" },
		"in-frame": func(c *journalCursor) { c.Offset-- },
		"seq":      func(c *journalCursor) { c.Sequence-- },
		"digest":   func(c *journalCursor) { c.Digest = strings.Repeat("0", 64) },
		"block":    func(c *journalCursor) { c.Block = 8192 },
		"badblock": func(c *journalCursor) { c.Block = 0 },
		"j2":       func(c *journalCursor) { c.Format = "" },
		"group":    func(c *journalCursor) { c.Group = 1 },
		"ahead":    func(c *journalCursor) { c.Offset = after.Offset + 10 },
	} {
		for _, c := range []journalCursor{before, mid} {
			forged := c
			mut(&forged)
			if _, err := readJournalCursor(dir, &forged); err == nil {
				t.Errorf("%s: accepted forged cursor %+v", name, forged)
			}
		}
	}
	mustOK(t, s.Close())

	path := filepath.Join(dir, "journal", "visibility.log")
	full, err := os.ReadFile(path)
	mustOK(t, err)
	wm := filepath.Join(dir, "journal", journalWatermarkName)
	mustOK(t, os.Remove(wm))
	// Roll back to exactly mid: the later cursor is ahead, the earlier ones hold.
	mustOK(t, os.WriteFile(path, full[:mid.Offset], 0o600))
	for _, f := range []string{nsGenName, namespaceCheckpointName, namespaceCompactCheckpointName} {
		os.Remove(filepath.Join(dir, "journal", f))
	}
	if _, err := readJournalCursor(dir, &after); err == nil || !strings.Contains(err.Error(), "ahead") {
		t.Fatalf("rollback not detected: %v", err)
	}
	if got, err := readJournalCursor(dir, &mid); err != nil || got != mid {
		t.Fatalf("exact earlier cursor no longer matches its prefix: %+v %v", got, err)
	}
	if _, err := readJournalCursor(dir, &before); err != nil {
		t.Fatalf("earlier cursor: %v", err)
	}
}

// A same-length substitution of an acknowledged frame changes the digest.
func TestDF73JournalCursorJ1Substitution(t *testing.T) {
	splitJournalWriter(t) // DF75: likewise: a substituted prefix contradicts the units first
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "aaaa", []byte("x"), "", nil)
	mustOK(t, err)
	c, err := readJournalCursor(dir, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	path := filepath.Join(dir, "journal", "visibility.log")
	data, err := os.ReadFile(path)
	mustOK(t, err)
	i := bytes.LastIndex(data, []byte("aaaa"))
	if i < 0 {
		t.Fatal("key not found")
	}
	copy(data[i:], "aaab")
	// Re-seal the frame's CRC so the journal itself stays valid.
	for off := int64(0); off < int64(len(data)); {
		n := int64(binary.BigEndian.Uint32(data[off+16 : off+20]))
		end := off + journalHeaderSize + n + 4
		if int64(i) >= off && int64(i) < end {
			binary.BigEndian.PutUint32(data[end-4:end], crc32.Checksum(data[off:end-4], castagnoliTable))
		}
		off = end
	}
	mustOK(t, os.WriteFile(path, data, 0o600))
	mustOK(t, os.Remove(filepath.Join(dir, "journal", journalWatermarkName)))
	for _, f := range []string{nsGenName, namespaceCheckpointName, namespaceCompactCheckpointName} {
		os.Remove(filepath.Join(dir, "journal", f))
	}
	got, err := readJournalCursor(dir, nil)
	mustOK(t, err)
	if got.Offset != c.Offset || got.Digest == c.Digest {
		t.Fatalf("substitution not reflected: %+v vs %+v", got, c)
	}
	if _, err := readJournalCursor(dir, &c); err == nil {
		t.Fatal("substituted prefix accepted the old cursor")
	}
}

// A J2 cursor is refused by a v1 journal and the reverse.
func TestDF73JournalCursorFormatMismatch(t *testing.T) {
	d1 := t.TempDir()
	s, err := OpenStore(d1)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	c1, err := readJournalCursor(d1, nil)
	mustOK(t, err)
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	d2 := t.TempDir()
	s, err = OpenStore(d2)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	c2, err := readJournalCursor(d2, nil)
	mustOK(t, err)
	if c2.Format != "" || c2.Block != 0 {
		t.Fatalf("J2 cursor changed shape: %+v", c2)
	}
	x := c1
	x.StoreID, x.Epoch = c2.StoreID, c2.Epoch
	if _, err := readJournalCursor(d2, &x); err == nil {
		t.Fatal("J2 store accepted a j1 cursor")
	}
	y := c2
	y.StoreID, y.Epoch = c1.StoreID, c1.Epoch
	if _, err := readJournalCursor(d1, &y); err == nil {
		t.Fatal("v1 store accepted a J2 cursor")
	}
}

// Deferred seal verification (DF73): with a checkpoint past the sealed end an
// open reads no sealed byte, yet a damaged segment still refuses it, before
// any change: an unacknowledged torn tail stays in place, and the refusal
// names sealed history. Undamaged, the same store opens and recovers the tail.
func TestDF73DeferredSealVerifyRefusesBeforeChange(t *testing.T) {
	for _, damage := range []string{"segment", "missing", "none"} {
		t.Run(damage, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			mustOK(t, s.CreateBucket("b"))
			for i := range 300 {
				_, err := s.PutObject("b", fmt.Sprintf("k%03d", i%50), []byte(fmt.Sprint(i)), "", nil)
				mustOK(t, err)
				if i%7 == 0 {
					_ = s.DeleteObject("b", fmt.Sprintf("k%03d", (i+3)%50))
				}
			}
			df40Seal(t, s)
			_, err = s.PutObject("b", "after-seal", []byte("x"), "", nil)
			mustOK(t, err)
			mustOK(t, s.nsConsolidate(true))
			s.mu.Lock()
			live := df69Dump(t, s, []string{"k000", "k013", "after-seal"})
			s.mu.Unlock()
			mustOK(t, s.Close())
			segs, _ := filepath.Glob(filepath.Join(dir, "journal", journalHistoryDir, "*.zjh"))
			if len(segs) != 1 {
				t.Fatalf("segments %v", segs)
			}
			switch damage {
			case "segment":
				b, _ := os.ReadFile(segs[0])
				b[len(b)/2] ^= 1
				mustOK(t, os.WriteFile(segs[0], b, 0o600))
			case "missing":
				mustOK(t, os.Remove(segs[0]))
			}
			// A torn final frame: an interrupted append the same boot could recover.
			log := filepath.Join(dir, "journal", "visibility.log")
			f, err := os.OpenFile(log, os.O_WRONLY|os.O_APPEND, 0)
			mustOK(t, err)
			_, err = f.Write([]byte(journalMagic + "\x00\x01\x09\x00"))
			mustOK(t, err)
			mustOK(t, f.Close())
			before, _ := os.ReadFile(log)
			r, err := OpenStore(dir)
			if damage == "none" {
				mustOK(t, err)
				r.mu.Lock()
				got := df69Dump(t, r, []string{"k000", "k013", "after-seal"})
				r.mu.Unlock()
				if got != live || r.journal.recovered == nil {
					t.Fatalf("recovered %v namespace\n%s\nwant\n%s", r.journal.recovered, got, live)
				}
				mustOK(t, r.Close())
				return
			}
			if err == nil {
				r.Close()
				t.Fatal("damaged sealed history accepted")
			}
			if !errors.Is(err, errSealedHistory) {
				t.Fatalf("refusal does not name sealed history: %v", err)
			}
			after, _ := os.ReadFile(log)
			q, _ := filepath.Glob(filepath.Join(dir, "journal", "quarantine", "*"))
			if !bytes.Equal(before, after) || len(q) != 0 {
				t.Fatalf("refused open changed the journal (%d -> %d bytes, quarantine %v)", len(before), len(after), q)
			}
		})
	}
}

// df73CheckBinPut2 decodes a PUT payload both ways (DF69's check) and, when it
// is valid, requires it to re-encode to the same bytes in its generation.
func df73CheckBinPut2(t *testing.T, data []byte) {
	t.Helper()
	df69CheckBinPut(t, data)
	var p journalPutPayloadV2
	sum, err := decodeJournalBinPut(data, &p)
	if err != nil {
		return
	}
	if again := encodeJournalBinPutGen(p, sum, data[3] == '2'); !bytes.Equal(again, data) {
		t.Fatalf("decoded PUT re-encodes differently:\n%x\n%x", data, again)
	}
}

// ZJP2 carries exactly what ZJP1 and JSON carry, smaller, with one encoding
// per value; multipart ETags and table content types take their compact form.
func TestDF73BinPut2RoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(73, 5))
	n, multipart, table := 0, 0, 0
	for range 5000 {
		p, sum := df69RandomPut(r)
		if r.IntN(3) == 0 {
			p.ContentType = manifestContentTypes[r.IntN(len(manifestContentTypes))]
		}
		v1, v2 := encodeJournalBinPutGen(p, sum, false), encodeJournalBinPutGen(p, sum, true)
		if v2 == nil {
			continue
		}
		n++
		var a, b journalPutPayloadV2
		sa, err := decodeJournalBinPut(v2, &b)
		mustOK(t, err)
		want := withHexPrev(p)
		want.ManifestSHA256 = ""
		if sa != sum || df69PutString(b) != df69PutString(want) {
			t.Fatalf("ZJP2 round trip %s, want %s", df69PutString(b), df69PutString(p))
		}
		if v1 != nil {
			_, err := decodeJournalBinPut(v1, &a)
			mustOK(t, err)
			if df69PutString(a) != df69PutString(b) || len(v2) > len(v1) {
				t.Fatalf("ZJP1 %d B %s, ZJP2 %d B %s", len(v1), df69PutString(a), len(v2), df69PutString(b))
			}
		}
		if form, _, _ := manifestETagForm(p.ETag); form == zmf4ETagMultipart {
			multipart++
		}
		if _, ok := manifestContentTypeIndex[p.ContentType]; ok {
			table++
		}
		df73CheckBinPut2(t, v2)
		for range 8 {
			d := bytes.Clone(v2)
			switch r.IntN(3) {
			case 0:
				d[r.IntN(len(d))] ^= byte(1 + r.IntN(255))
			case 1:
				d = d[:r.IntN(len(d))]
			default:
				d = append(d, byte(r.Uint32()))
			}
			df73CheckBinPut2(t, d)
		}
	}
	if n < 1000 || multipart == 0 || table == 0 {
		t.Fatalf("encoded %d, multipart %d, table types %d", n, multipart, table)
	}
}

func withHexPrev(p journalPutPayloadV2) journalPutPayloadV2 {
	if p.Previous != nil {
		c := *p.Previous
		p.Previous = &c
	}
	return p
}

// Text forms where a compact form exists are refused by the v2 decoder.
func TestDF73BinPut2Canonical(t *testing.T) {
	p, sum := df69RandomPut(rand.New(rand.NewPCG(73, 6)))
	p.Previous, p.ETag, p.ContentType = nil, strings.Repeat("ab", 16)+"-7", "text/plain"
	good := encodeJournalBinPutGen(p, sum, true)
	var out journalPutPayloadV2
	if _, err := decodeJournalBinPut(good, &out); err != nil || out.ETag != p.ETag || out.ContentType != p.ContentType {
		t.Fatalf("%v %+v", err, out)
	}
	// Re-spell the multipart ETag and the content type as text.
	key := appendManifestString(appendManifestString([]byte(journalBinPut2), p.Bucket), p.Key)
	root := good[len(key):]
	u := root[1:17]
	hdr := append([]byte{root[0] &^ (journalBinMD5 | journalBinMultipart)}, u...)
	hdr = append(hdr, sum[:]...)
	hdr = binary.AppendUvarint(hdr, uint64(p.Size))
	if root[0]&journalBinVersion != 0 {
		v, _ := nsParseUUID(p.VersionID)
		hdr = append(hdr, v[:]...)
	}
	textETag := append(appendManifestString(append(bytes.Clone(key), hdr...), p.ETag), 3, 0)
	textType := append(append(bytes.Clone(key), good[len(key):len(good)-2]...), 0)
	textType = append(appendManifestString(textType, "text/plain"), 0)
	for name, b := range map[string][]byte{"etag": textETag, "type": textType} {
		if _, err := decodeJournalBinPut(b, &out); err == nil || !strings.Contains(err.Error(), "noncanonical") {
			t.Errorf("%s: %v (%x)", name, err, b)
		}
	}
}

func FuzzDF73BinPut2Decode(f *testing.F) {
	r := rand.New(rand.NewPCG(73, 7))
	for range 8 {
		p, sum := df69RandomPut(r)
		if data := encodeJournalBinPutGen(p, sum, true); data != nil {
			f.Add(data)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) { df73CheckBinPut2(t, data) })
}

// The DF40 fence too: a ZJP1 frame without journalcompact refuses a shared open.
func TestDF73SharedOpenRefusesUnfencedZJP1(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "put")
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", []byte("x"), "", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	f, err := readStoreFormat(dir)
	mustOK(t, err)
	f.Features = slices.DeleteFunc(f.Features, func(x string) bool { return x == journalCompactFeature })
	f.JournalCompact = ""
	data, _ := json.MarshalIndent(f, "", "  ")
	mustOK(t, os.WriteFile(filepath.Join(dir, "FORMAT.json"), data, 0o644))
	if r, err := OpenStoreShared(dir); err == nil {
		r.Close()
		t.Fatal("shared open accepted an unfenced ZJP1 frame")
	}
}

// A sealed J2 group whose frame has a frame version this build does not know
// refuses like an unknown record type (P4 generalized); torn, it still opens.
func TestDF73J2SealedUnknownFrameVersionFailsClosed(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, torn := range []bool{false, true} {
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		pos := *s.journal.group
		mustOK(t, s.Close())
		payload := []byte(`{"bucket":"c"}`)
		fr := make([]byte, journalHeaderSize)
		copy(fr[0:4], journalMagic)
		binary.BigEndian.PutUint16(fr[4:6], journalFrameVersion+1)
		fr[6] = recordTypeCreateBucket
		binary.BigEndian.PutUint64(fr[8:16], pos.sequence+1)
		binary.BigEndian.PutUint32(fr[16:20], uint32(len(payload)))
		fr = append(fr, payload...)
		fr = binary.BigEndian.AppendUint32(fr, crc32.Checksum(fr, castagnoliTable))
		g, _ := journalSealGroup(append(make([]byte, journalGroupBegin), fr...), pos, 1)
		if torn {
			g = g[:len(g)-7]
		}
		p := filepath.Join(dir, "journal", "visibility.log")
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
		mustOK(t, err)
		_, err = f.Write(g)
		mustOK(t, err)
		mustOK(t, f.Close())
		want := pos.end + int64(len(g))
		s2, err := OpenStore(dir)
		fi, _ := os.Stat(p)
		if torn {
			mustOK(t, err)
			mustOK(t, s2.Close())
			continue
		}
		if err == nil {
			s2.Close()
			t.Fatal("sealed group with an unknown frame version was accepted")
		}
		if fi.Size() != want {
			t.Fatalf("refused open changed the journal: %d -> %d", want, fi.Size())
		}
	}
}
