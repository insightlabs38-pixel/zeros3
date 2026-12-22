package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ---- DF35: small-record pack context ------------------------------------------

// df35Text is n text-like records (JSON documents of 300..2300 bytes) sharing a
// vocabulary and a field layout, like a package tree's small files.
func df35Text(seed uint64, n int) [][]byte {
	r := rand.New(rand.NewPCG(seed, 35))
	words := make([]string, 300)
	for i := range words {
		b := make([]byte, 3+r.IntN(9))
		for j := range b {
			b[j] = byte('a' + r.IntN(26))
		}
		words[i] = string(b)
	}
	out := make([][]byte, n)
	for i := range out {
		var sb strings.Builder
		fmt.Fprintf(&sb, "{\n  \"name\": \"%s-%d\",\n  \"version\": \"%d.%d.%d\",\n  \"description\": \"", words[r.IntN(len(words))], i, r.IntN(9), r.IntN(30), r.IntN(99))
		target := 300 + r.IntN(2000)
		for sb.Len() < target {
			sb.WriteString(words[r.IntN(len(words))])
			if r.IntN(6) == 0 {
				fmt.Fprintf(&sb, "\",\n  \"%s\": \"", words[r.IntN(40)])
			} else {
				sb.WriteByte(' ')
			}
		}
		sb.WriteString("\"\n}\n")
		out[i] = []byte(sb.String())
	}
	return out
}

func df35Batch(recs [][]byte) ([]compactCandidate, func([32]byte) ([]byte, error)) {
	m := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, d := range recs {
		sum := sha256.Sum256(d)
		if _, dup := m[sum]; dup {
			continue
		}
		m[sum] = d
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(d))})
	}
	return batch, func(sum [32]byte) ([]byte, error) {
		if d, ok := m[sum]; ok {
			return d, nil
		}
		return nil, os.ErrNotExist
	}
}

func df35Codecs(entries []packEntry) (presets, contexts int) {
	for _, e := range entries {
		switch e.codec {
		case packCodecPreset:
			presets++
		case packCodecPresetDict:
			contexts++
		}
	}
	return
}

func TestDF35SmallContextStagesPaidContext(t *testing.T) {
	l := newAuthLab(t)
	recs := df35Text(1, 400)
	batch, read := df35Batch(recs)
	skip := func(_ compactCandidate, err error) error { return err }
	staged, entries, err := l.s.stagePack(tierHot, batch, read, skip, newPackCompressor())
	mustOK(t, err)
	presets, contexts := df35Codecs(entries)
	if contexts != 2 || presets < len(batch)/2 || entries[0].codec != packCodecPresetDict || entries[len(entries)-1].codec != packCodecPresetDict {
		t.Fatalf("small text records did not get a paid context: %d members, %d contexts of %d", presets, contexts, len(entries))
	}
	var plain, coded int64
	for _, e := range entries[1 : len(entries)-1] {
		plain += int64(e.logical)
		coded += int64(e.stored)
	}
	coded += int64(entries[0].stored + entries[len(entries)-1].stored)
	// The same batch with independent records only.
	ref := newPackCompressor()
	ref.noAutoPreset = true
	refStaged, refEntries, err := l.s.stagePack(tierHot, batch, read, skip, ref)
	mustOK(t, err)
	os.Remove(refStaged)
	var indep int64
	for _, e := range refEntries {
		indep += int64(e.stored)
	}
	if p, c := df35Codecs(refEntries); p+c != 0 || coded >= indep {
		t.Fatalf("context did not pay: %d stored with it, %d without (%d logical)", coded, indep, plain)
	}
	t.Logf("%d records, %d logical: independent %d, with context %d (%.1f%%)", len(batch), plain, indep, coded, 100*float64(coded-indep)/float64(indep))
	_, err = l.s.publishPack(tierHot, staged, entries)
	mustOK(t, err)
	if !slices.Contains(l.s.formatSnapshot().Features, packPresetFeature) {
		t.Fatal("context pack published without its format feature")
	}
	check := func(stage string) {
		for _, d := range recs {
			got, err := l.s.casRead(sha256.Sum256(d))
			if err != nil || !bytes.Equal(got, d) {
				t.Fatalf("%s: member read differs: %v", stage, err)
			}
		}
		if _, err := l.s.casStat(entries[0].sha); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: the context became a logical chunk: %v", stage, err)
		}
	}
	check("published")
	l.close()
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	l.open()
	check("reopened")
}

func TestDF35SmallContextRefusesUnpaid(t *testing.T) {
	noPackRefs(t) // DF137: these records would share a reference; the test is about what small records do without one
	l := newAuthLab(t)
	skip := func(_ compactCandidate, err error) error { return err }
	var random [][]byte
	for i := range 300 {
		random = append(random, genRandomBytes(int64(3500+i), 200+i*12))
	}
	// Records a context would pay for, but too few of them to try one.
	prefix := genRandomBytes(3502, 8192)
	var few [][]byte
	for i := range smallContextMinRecords - 1 {
		pos := (i * 97) % (len(prefix) - 2100)
		few = append(few, append(bytes.Clone(prefix[pos:pos+2048]), byte(i), 35))
	}
	// Text a context would pay for, in records above the preset bound.
	text := df35Text(3, 2000)
	var large [][]byte
	for len(text) > 0 {
		var r []byte
		for len(r) <= packPresetMaxRecord && len(text) > 0 {
			r, text = append(r, text[0]...), text[1:]
		}
		if len(r) > packPresetMaxRecord {
			large = append(large, r)
		}
	}
	for name, recs := range map[string][][]byte{"incompressible": random, "below the record floor": few, "large records": large} {
		batch, read := df35Batch(recs)
		if chooseSmallRecordContext(batch, read, newPackCompressor()) != nil {
			t.Fatalf("%s: a context was selected", name)
		}
		staged, entries, err := l.s.stagePack(tierHot, batch, read, skip, newPackCompressor())
		mustOK(t, err)
		os.Remove(staged)
		if p, c := df35Codecs(entries); p+c != 0 || len(entries) != len(batch) {
			t.Fatalf("%s: unpaid context staged (%d members, %d contexts)", name, p, c)
		}
	}
}

// A context priced on its sample whose members then all fail to read (and are
// skipped) must not leave a member-less preset pack: publication refuses that layout.
func TestDF35SmallContextFallsBackWithoutMembers(t *testing.T) {
	l := newAuthLab(t)
	prefix := genRandomBytes(3510, 8192)
	var recs [][]byte
	for i := range 160 {
		pos := (i * 97) % (len(prefix) - 2100)
		recs = append(recs, append(bytes.Clone(prefix[pos:pos+2048]), byte(i), byte(i>>8), 35))
	}
	bigText := bytes.Repeat([]byte("large record outside the context "), 600)
	recs = append(recs, bigText)
	batch, read := df35Batch(recs)
	small := 0
	for _, c := range batch {
		if c.size <= packPresetMaxRecord {
			small++
		}
	}
	calls := 0
	failing := func(sum [32]byte) ([]byte, error) {
		calls++
		d, err := read(sum)
		if calls > small && len(d) <= packPresetMaxRecord { // every sampling read succeeds
			return nil, errors.New("injected unreadable member")
		}
		return d, err
	}
	var skipped int
	skip := func(compactCandidate, error) error { skipped++; return nil }
	comp := newPackCompressor()
	if d := chooseSmallRecordContext(batch, read, comp); d == nil {
		t.Fatal("fixture context did not pay")
	}
	staged, entries, err := l.s.stagePack(tierHot, batch, failing, skip, comp)
	mustOK(t, err)
	if p, c := df35Codecs(entries); p+c != 0 || len(entries) != 1 || entries[0].sha != sha256.Sum256(bigText) || skipped == 0 {
		t.Fatalf("member-less context was not dropped: %d members, %d contexts, %d entries, %d skipped", p, c, len(entries), skipped)
	}
	if comp.noAutoPreset || comp.prefix != nil {
		t.Fatal("fallback leaked its setting into the compressor")
	}
	_, err = l.s.publishPack(tierHot, staged, entries)
	mustOK(t, err)
}

// df35ReadManifest reads one version's bytes through its manifest.
func df35ReadManifest(t *testing.T, s *Store, id string, sum [32]byte) []byte {
	t.Helper()
	m, _, err := s.readManifestSHA(id, sum)
	mustOK(t, err)
	var out []byte
	if m.TotalLength == 0 {
		return out
	}
	// The production reader: an authoritative body serves the version when one replaced its chunks.
	rd := s.openObjectReader(m, byteRange{0, m.TotalLength - 1})
	defer rd.close()
	for {
		d, err := rd.next()
		if err == io.EOF {
			return out
		}
		mustOK(t, err)
		out = append(out, d...)
	}
}

// The ordinary maintenance passes (gc, repack -recompress, compact) of a small
// object store with history give it pack contexts; a fresh process verifies the
// store deeply and reads every current and historical version exactly.
func TestDF35SmallContextStoreLifecycle(t *testing.T) {
	noPackRefs(t) // DF137: these records would share a reference; the test is about what small records do without one
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	recs := df35Text(4, 700)
	want := map[string][]byte{}
	history := map[[32]byte]bool{}
	for i, d := range recs {
		key := fmt.Sprintf("pkg%02d/lib/file%04d.json", i/40, i)
		_, err := s.PutObject("b", key, d, "application/json", map[string]string{"x-amz-meta-n": fmt.Sprint(i)})
		mustOK(t, err)
		want[key] = d
	}
	for i := 0; i < 700; i += 7 {
		key := fmt.Sprintf("pkg%02d/lib/file%04d.json", i/40, i)
		history[sha256.Sum256(want[key])] = true
		next := append(bytes.Clone(want[key]), []byte(" overwritten")...)
		_, err := s.PutObject("b", key, next, "application/json", nil)
		mustOK(t, err)
		want[key] = next
	}
	for i := 3; i < 700; i += 50 {
		key := fmt.Sprintf("pkg%02d/lib/file%04d.json", i/40, i)
		history[sha256.Sum256(want[key])] = true
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	_, err = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, err)
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	_, err = gcCollect(dir, true)
	mustOK(t, err)

	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	presets := 0
	paths, _ := filepath.Glob(filepath.Join(dir, "packs", "*"+packFileSuffix))
	for _, p := range paths {
		f, err := os.Open(p)
		mustOK(t, err)
		st, _ := f.Stat()
		entries, _, err := readPackLayout(f, st.Size())
		f.Close()
		mustOK(t, err)
		n, _ := df35Codecs(entries)
		presets += n
	}
	if presets == 0 {
		t.Fatal("maintenance gave no small record a pack context")
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if !slices.Contains(s.formatSnapshot().Features, packPresetFeature) {
		t.Fatal("feature missing")
	}
	v, err := s.Verify(true)
	if err != nil || !v.OK() {
		t.Fatalf("deep verify: %v %+v", err, v.Issues)
	}
	for key, d := range want {
		_, got, err := s.GetObject("b", key)
		if err != nil || !bytes.Equal(got, d) {
			t.Fatalf("%s: current version differs: %v", key, err)
		}
	}
	found := 0
	for i := range 700 {
		key := fmt.Sprintf("pkg%02d/lib/file%04d.json", i/40, i)
		hist, _, err := s.ListVersions("b", key)
		if err != nil {
			continue
		}
		for _, h := range hist {
			got := df35ReadManifest(t, s, h.manifestUUID, h.manifestSHA256)
			if !history[sha256.Sum256(got)] {
				t.Fatalf("%s: historical version %s differs", key, h.versionID)
			}
			found++
		}
	}
	if found != len(history) {
		t.Fatalf("read %d historical versions, want %d", found, len(history))
	}
	t.Logf("%d preset members after maintenance", presets)
}

// FuzzDF35SmallContext stages arbitrary small-record batches through the
// automatic context and decodes every staged record back from the pack file.
func FuzzDF35SmallContext(f *testing.F) {
	f.Add([]byte(`{"name":"a","version":"1.0.0","description":"x y z"}`), uint8(80), uint8(7))
	f.Add(bytes.Repeat([]byte{0}, 300), uint8(64), uint8(0))
	f.Add(genRandomBytes(35, 2048), uint8(120), uint8(255))
	l := newAuthLab(f)
	f.Fuzz(func(t *testing.T, seed []byte, count, salt uint8) {
		if len(seed) == 0 || len(seed) > 3000 {
			return
		}
		var recs [][]byte
		for i := range int(count) + smallContextMinRecords/2 {
			r := append(bytes.Clone(seed[i%len(seed):]), seed[:i%len(seed)]...)
			r = append(r, byte(i), byte(i>>8), salt)
			if i%5 == 0 {
				r = append(r, seed...)
			}
			recs = append(recs, r)
		}
		batch, read := df35Batch(recs)
		staged, entries, err := l.s.stagePack(tierHot, batch, read, func(_ compactCandidate, err error) error { return err }, newPackCompressor())
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(staged)
		pf, err := os.Open(staged)
		if err != nil {
			t.Fatal(err)
		}
		defer pf.Close()
		st, _ := pf.Stat()
		layout, _, err := readPackLayout(pf, st.Size())
		if err != nil {
			t.Fatalf("staged pack layout: %v", err)
		}
		dicts := fileDictFunc(pf, layout)
		members := 0
		for _, e := range layout {
			if isPackDict(e.codec) {
				continue
			}
			payload := make([]byte, e.stored)
			if _, err := pf.ReadAt(payload, int64(e.off)); err != nil {
				t.Fatal(err)
			}
			got, err := decodePackPayloadD(e.codec, payload, e.logical, e.sha, nil, dicts, true)
			if err != nil {
				t.Fatalf("record %x: %v", e.sha[:4], err)
			}
			if want, _ := read(e.sha); !bytes.Equal(got, want) {
				t.Fatalf("record %x decoded differently", e.sha[:4])
			}
			members++
		}
		if members != len(batch) || len(entries) != len(layout) {
			t.Fatalf("%d of %d records staged", members, len(batch))
		}
	})
}
