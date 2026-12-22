package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// df47Covered rewrites the objects df46Gone will delete into incompressible
// random bytes of the same length. Dictionary and context selection never
// sample incompressible records, so the deletions leave dead records whose
// bytes no context holds: a kept context passes DF47's dead-record screen and
// live cover check (liveCovered) while the deletions still leave dead records.
func df47Covered(objs map[string][]byte, heavy bool) map[string][]byte {
	r := rand.New(rand.NewPCG(47, 47))
	for _, k := range slices.Sorted(maps.Keys(objs)) {
		if df46Gone(k, heavy) {
			b := make([]byte, len(objs[k]))
			for i := range b {
				b[i] = byte(r.Uint32())
			}
			objs[k] = b
		}
	}
	return objs
}

// df47Warm stores objs and repacks them compressed into hot packs.
func df47Warm(t *testing.T, objs map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, objs)
	s.Close()
	b5Repack(t, dir, repackOptions{})
	return dir
}

// df47Payloads maps every record of codec in the store's packs to its stored payload.
func df47Payloads(t *testing.T, dir string, codecs ...byte) map[[32]byte][]byte {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	out := map[[32]byte][]byte{}
	for _, p := range s.packSnap().packs {
		b, err := os.ReadFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if slices.Contains(codecs, e.codec) {
				out[e.sha] = slices.Clone(b[e.off : e.off+uint64(e.stored)])
			}
		}
	}
	return out
}

// df47Shrink deletes keys (every n-th by sorted order from offset), drops history
// and collects; the caller repacks.
func df47Shrink(t *testing.T, dir string, objs map[string][]byte, gone func(string) bool) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range slices.Sorted(maps.Keys(objs)) {
		if gone(k) {
			if err := s.DeleteObject("b", k); err != nil {
				t.Fatal(err)
			}
			delete(objs, k)
		}
	}
	s.maintPruneHistory(0)
	s.Close()
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
}

func df47Check(t *testing.T, dir string, objs map[string][]byte) {
	t.Helper()
	df33ResetDicts()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

func df47TextObjects(n int) map[string][]byte {
	objs := map[string][]byte{}
	for i := range n {
		objs[fmt.Sprintf("t%03d", i)] = b5Text(uint64(4700+i), 9000+i*700)
	}
	return objs
}

// TestDF47PlainCarry: after deletes, a repack copies every surviving
// self-contained DEFLATE record of the doomed hot packs byte for byte instead of
// re-encoding it; reads, verify -deep and a reopen are exact. repack -recompress
// re-encodes (nothing is copied); with plain carry off the records are re-encoded
// to the same bytes (same coder), so the copy saves only the encode.
func TestDF47PlainCarry(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts physical DEFLATE records
	for _, arm := range []string{"carry", "recompress", "off"} {
		t.Run(arm, func(t *testing.T) {
			if arm == "off" {
				saved := plainCarryEnabled
				plainCarryEnabled = false
				defer func() { plainCarryEnabled = saved }()
			}
			objs := df47TextObjects(40)
			dir := df47Warm(t, objs)
			before := df47Payloads(t, dir, packCodecDeflate, packCodecStatic)
			if len(before) < 30 {
				t.Fatalf("only %d compressed records", len(before))
			}
			df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '3' })
			res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: arm == "recompress"})
			if err != nil {
				t.Fatal(err)
			}
			after := df47Payloads(t, dir, packCodecDeflate, packCodecStatic)
			same := 0
			for sum, p := range after {
				if bytes.Equal(p, before[sum]) {
					same++
				}
			}
			// DF71: compact manifests are records DEFLATE does not shrink; they stay raw
			// in the compressed packs and are carried too (transportPlain).
			carriedRaw := len(df47Payloads(t, dir, packCodecRaw))
			switch arm {
			case "carry":
				if res.PacksRewritten == 0 || res.PlainTransported == 0 || res.PlainTransported != len(after)+carriedRaw || same != len(after) {
					t.Fatalf("rewritten %d, transported %d of %d+%d records, %d unchanged", res.PacksRewritten, res.PlainTransported,
						len(after), carriedRaw, same)
				}
			default:
				if res.PlainTransported != 0 {
					t.Fatalf("%s transported %d records", arm, res.PlainTransported)
				}
			}
			df47Check(t, dir, objs)
		})
	}
}

// TestDF47PlainCarryRefusesDamage: a damaged DEFLATE record is never copied: the
// carry falls back to the ordinary read, finds no intact copy, and the pack is
// held and quarantined as before (nothing removed); every other object reads exact.
func TestDF47PlainCarryRefusesDamage(t *testing.T) {
	g1CDCSpecific(t, "layout") // damages a physical record
	objs := df47TextObjects(30)
	dir := df47Warm(t, objs)
	df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '5' })
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	live := map[[32]byte]bool{} // objects under 16 KiB are one chunk
	for _, v := range objs {
		live[sha256.Sum256(v)] = true
	}
	var victim [32]byte
	var path string
	for _, p := range s.packSnap().packs {
		_, entries, _ := loadPackFile(p.path)
		for _, e := range entries {
			if e.codec == packCodecDeflate && live[e.sha] && victim == ([32]byte{}) {
				victim, path = e.sha, p.path
				df46Flip(t, p.path, int64(e.off)+int64(e.stored)/2)
			}
		}
	}
	s.Close()
	if victim == ([32]byte{}) {
		t.Fatal("no live DEFLATE record")
	}
	res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
	if err != nil {
		t.Fatal(err)
	}
	// Section 13d3 isolation: the pack holding the damaged copy is held in place
	// and quarantined; nothing of it was copied.
	if res.HeldPacks == 0 || len(res.Quarantined) == 0 || res.Quarantined[0].Digest != hex.EncodeToString(victim[:]) {
		t.Fatalf("damaged record not isolated: held %d, quarantined %+v", res.HeldPacks, res.Quarantined)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the damaged pack was removed: %v", err)
	}
	for k, v := range objs {
		if sha256.Sum256(v) == victim {
			delete(objs, k)
		}
	}
	df33ResetDicts()
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5CheckAll(t, s, objs)
	s.Close()
}

// TestDF47RawCarry: a raw record of a pack its writer compressed (DEFLATE could
// not save 1/16 of it) is copied unchanged; a raw record of a pack written
// without compression is not, so repack -compress still compresses it.
func TestDF47RawCarry(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts physical raw and DEFLATE records
	r := rand.New(rand.NewPCG(47, 1))
	objs := df47TextObjects(24)
	for i := range 12 {
		b := make([]byte, 6000+i*300)
		for j := range b {
			b[j] = byte(r.Uint32())
		}
		objs[fmt.Sprintf("r%02d", i)] = b
	}
	dir := df47Warm(t, objs)
	before := df47Payloads(t, dir, packCodecRaw)
	if len(before) < 10 {
		t.Fatalf("only %d raw records", len(before))
	}
	df47Shrink(t, dir, objs, func(k string) bool { return k[len(k)-1] == '7' })
	res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
	if err != nil {
		t.Fatal(err)
	}
	after := df47Payloads(t, dir, packCodecRaw)
	for sum, p := range after {
		if !bytes.Equal(p, before[sum]) {
			t.Fatalf("raw record %x changed", sum[:6])
		}
	}
	if res.PlainTransported < len(after)+20 {
		t.Fatalf("transported %d records, %d raw survive", res.PlainTransported, len(after))
	}
	df47Check(t, dir, objs)

	// Packs written without compression: every record raw, none copied.
	text := df47TextObjects(20)
	dir = t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, text)
	s.Close()
	if _, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100}); err != nil {
		t.Fatal(err)
	}
	df47Shrink(t, dir, text, func(k string) bool { return k[len(k)-1] == '1' })
	res, err = repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.PlainTransported != 0 || len(df47Payloads(t, dir, packCodecDeflate)) == 0 {
		t.Fatalf("raw records of an uncompressed pack: transported %d", res.PlainTransported)
	}
	df47Check(t, dir, text)
}

// df47SmallObjects: n small JSON-like objects sharing vocabulary, each with a
// field of its own, so a pack of them gets a DF35 small-record context.
func df47SmallObjects(n int) map[string][]byte {
	objs := map[string][]byte{}
	tmpl := b5Text(4747, 3000)
	for i := range n {
		objs[fmt.Sprintf("o%03d", i)] = fmt.Appendf(nil, "{\"id\": %d, \"kind\": %q, \"note\": %q, \"own\": %q}", i, tmpl[i%11*90:i%11*90+700], tmpl[(i*7)%2000:(i*7)%2000+300], b5Text(uint64(9000+i), 120+i%9*40))
	}
	return objs
}

// df47Contexts lists the store's pack contexts (preset contexts and LZRC
// dictionaries, without their magic-prefixed copies) by digest.
func df47Contexts(t *testing.T, dir string) map[[32]byte][]byte {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	out := map[[32]byte][]byte{}
	for _, p := range s.packSnap().packs {
		f, err := os.Open(p.path)
		if err != nil {
			t.Fatal(err)
		}
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !isPackDict(e.codec) {
				continue
			}
			v, err := fileDictFunc(f, entries)(e.sha)
			if err == nil && sha256.Sum256(v.data) == e.sha {
				out[e.sha] = v.data
			}
		}
		f.Close()
	}
	return out
}

// TestDF47PresetKeep: small-pack consolidation (nothing deleted) merges a pack
// with a small-record context into a larger pack: the replacement keeps the
// dominant source pack's context and copies its preset records unchanged; the
// other pack's records are coded with that context. Deletions are covered by
// TestDF47KeepRefusedForDeletedBytes: a deleted object's manifest is unique, so
// a context that sampled it is refused. Reads, verify -deep, reopen exact.
func TestDF47PresetKeep(t *testing.T) {
	noPackRefs(t)              // DF137: these records would share a reference; the test is about what small records do without one
	g1CDCSpecific(t, "layout") // asserts physical preset records and contexts
	objs := df47SmallObjects(400)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	first, second := map[string][]byte{}, map[string][]byte{}
	for k, v := range objs {
		if k < "o300" {
			first[k] = v
		} else {
			second[k] = v
		}
	}
	b5PutAll(t, s, first)
	s.Close()
	b5Repack(t, dir, repackOptions{})
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b5PutAll(t, s, second)
	s.Close()
	// Compress only the new raw pack: a compact (ZMF4) manifest can stay raw
	// under its pack's preset context, and Recompress re-selects any pack
	// holding a raw record, which would merge both packs here (DF71).
	b5Repack(t, dir, repackOptions{MinBenefit: archiveMinBenefit})
	before := df47Payloads(t, dir, packCodecPreset)
	ctxBefore := df47Contexts(t, dir)
	if len(before) < 400 || len(ctxBefore) < 2 {
		t.Fatalf("%d preset records, %d contexts", len(before), len(ctxBefore))
	}
	res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 95, Compress: true, ConsolidateBelow: 8 << 20, ConsolidateMin: 2})
	if err != nil {
		t.Fatal(err)
	}
	after := df47Payloads(t, dir, packCodecPreset)
	same := 0
	for sum, p := range after {
		if bytes.Equal(p, before[sum]) {
			same++
		}
	}
	kept := 0
	for d := range df47Contexts(t, dir) {
		if _, ok := ctxBefore[d]; ok {
			kept++
		}
	}
	if res.ConsolidatedPacks < 2 || res.PresetTransported == 0 || res.PresetTransported != same || 2*same < len(after) || kept == 0 || res.KeepRefused != 0 {
		t.Fatalf("consolidated %d, transported %d, %d of %d preset records unchanged, %d contexts kept, %d refused", res.ConsolidatedPacks, res.PresetTransported, same, len(after), kept, res.KeepRefused)
	}
	df47Check(t, dir, objs)
}

// TestDF47KeepRefusedForDeletedBytes: a context (cold LZRC dictionary, DF46, or
// small-record context) that holds bytes only deleted objects had (or their
// manifests) is never kept by a repack: it is refused, its records are re-encoded under a context selected
// afresh, and no context left in the store has a 16-byte window that occurs only
// in deleted objects. Reads, verify -deep and a reopen are exact.
func TestDF47KeepRefusedForDeletedBytes(t *testing.T) {
	noPackRefs(t) // DF137: these records would share a reference; the test is about what small records do without one
	dfDenseCold(t)
	g1CDCSpecific(t, "layout") // inspects physical contexts
	for _, cold := range []bool{true, false} {
		t.Run(fmt.Sprint("cold=", cold), func(t *testing.T) {
			var objs map[string][]byte
			var dir string
			if cold {
				objs = df33SmallObjects(400)
				dir = df23Native(t, objs)
			} else {
				objs = df47SmallObjects(400)
				dir = df47Warm(t, objs)
			}
			deleted := map[string][]byte{}
			for k, v := range objs {
				if df46Gone(k, false) {
					deleted[k] = v
				}
			}
			df47Shrink(t, dir, objs, func(k string) bool { return df46Gone(k, false) })
			opt := repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}
			if cold {
				opt.Tier = "cold"
			}
			res, err := repackStore(dir, opt)
			if err != nil {
				t.Fatal(err)
			}
			// Cold: the dictionary sampled deleted objects' unique text, so it is
			// refused (deterministic). Hot: whether the small-record context sampled
			// a deleted object or its manifest depends on digests (timestamps), so
			// only the contract below is asserted; a keep must then have been covered.
			if cold && (res.KeepRefused == 0 || res.DictsKept != 0) || !cold && res.KeepRefused == 0 && res.PresetTransported == 0 {
				t.Fatalf("refused %d, preset transported %d, dictionaries kept %d", res.KeepRefused, res.PresetTransported, res.DictsKept)
			}
			const w = ctxCoverWindow
			live := map[string]bool{}
			for _, v := range objs {
				for i := 0; i+w <= len(v); i++ {
					live[string(v[i:i+w])] = true
				}
			}
			dead := map[string]bool{}
			for _, v := range deleted {
				for i := 0; i+w <= len(v); i++ {
					if s := string(v[i : i+w]); !live[s] {
						dead[s] = true
					}
				}
			}
			for d, data := range df47Contexts(t, dir) {
				for i := 0; i+w <= len(data); i++ {
					if dead[string(data[i:i+w])] {
						t.Fatalf("context %x holds bytes only a deleted object had (offset %d)", d[:6], i)
					}
				}
			}
			df47Check(t, dir, objs)
		})
	}
}

// TestDF47CtxCover: a context is accepted when every byte lies in a live
// 16-byte window or in a joint of a live record's suffix and another's prefix
// (how DF33/DF35 concatenate samples); a run only a deleted record holds, or an
// interior fragment no live record ends or starts with, is refused.
func TestDF47CtxCover(t *testing.T) {
	a, b, c := b5Text(1, 400), b5Text(2, 400), b5Text(3, 400)
	dead := b5Text(4, 400)
	join := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	cases := []struct {
		name string
		ctx  []byte
		ok   bool
	}{
		{"pieces", join(a[100:300], b[50:250]), true},
		{"joint", join(a[200:], b[:5], c[:200]), true}, // a's suffix, b's 5-byte prefix, c
		{"short-tail", join(c[100:300], a[395:], b[:300]), true},
		{"dead-run", join(a[:200], dead[100:140], b[:200]), false},
		{"dead-fragment", join(a[:200], dead[100:105], c[200:300]), false},
		{"tiny", a[10:20], true},
	}
	for _, tc := range cases {
		cov := newCtxCover(tc.ctx)
		for _, r := range [][]byte{a, b, c} {
			cov.feed(r)
		}
		if got := cov.complete(); got != tc.ok {
			t.Errorf("%s: complete %v, want %v", tc.name, got, tc.ok)
		}
	}
	if newCtxCover(nil).complete() != true {
		t.Error("an empty context is trivially covered")
	}
}

// TestDF47PlainCarryKill: a real process SIGKILL while a hot repack copies
// DEFLATE and preset records (mid-staging, before publication, after the rename,
// before the first source pack is removed) leaves every surviving object exact
// and verify -deep clean; the next repack completes and copies again.
func TestDF47PlainCarryKill(t *testing.T) {
	noPackRefs(t)              // DF137: these records would share a reference; the test is about what small records do without one
	g1CDCSpecific(t, "layout") // asserts copied physical records
	opt := repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}
	if cut := os.Getenv("ZEROS3_DF47_KILL"); cut != "" {
		n, _ := strconv.Atoi(os.Getenv("ZEROS3_DF47_KILL_AT"))
		testHook = func(point string) {
			if point == cut {
				if n--; n <= 0 {
					syscall.Kill(os.Getpid(), syscall.SIGKILL)
				}
			}
		}
		_, err := repackStore(os.Getenv("ZEROS3_DF47_STORE"), opt)
		t.Fatalf("missed the requested cut: %v", err)
	}
	for _, c := range []struct {
		cut string
		at  int
	}{{hookPackRecordWritten, 40}, {hookPackBeforePublish, 1}, {hookPackAfterRename, 1}, {hookBeforePackDelete, 1}} {
		t.Run(c.cut, func(t *testing.T) {
			objs := df47Covered(df47SmallObjects(300), false)
			maps.Copy(objs, df47TextObjects(20))
			dir := df47Warm(t, objs)
			df47Shrink(t, dir, objs, func(k string) bool { return df46Gone(k, false) || k == "t013" })
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDF47PlainCarryKill$")
			child.Env = append(os.Environ(), "ZEROS3_DF47_KILL="+c.cut, "ZEROS3_DF47_KILL_AT="+strconv.Itoa(c.at), "ZEROS3_DF47_STORE="+dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("expected a SIGKILL at %s: %v\n%s", c.cut, err, out)
			}
			df47Check(t, dir, objs)
			res, err := repackStore(dir, opt)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := gcCollect(dir, true); err != nil {
				t.Fatal(err)
			}
			df47Check(t, dir, objs)
			if c.cut != hookBeforePackDelete && c.cut != hookPackAfterRename && res.PlainTransported+res.PresetTransported == 0 {
				t.Fatalf("the repack after the kill copied nothing: %+v", res)
			}
		})
	}
}
