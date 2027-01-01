package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Test-only explicit semantic comparison; exact default and all write guards stay untouched.
func mergeSemantic5000(s *Store, base, ours, theirs []snapshotEntryV1) ([]snapshotEntryV1, int, int, error) {
	bm := map[string]*snapshotEntryV1{}
	om := map[string]*snapshotEntryV1{}
	tm := map[string]*snapshotEntryV1{}
	keys := map[string]bool{}
	for i := range base {
		bm[base[i].Key] = &base[i]
		keys[base[i].Key] = true
	}
	for i := range ours {
		om[ours[i].Key] = &ours[i]
		keys[ours[i].Key] = true
	}
	for i := range theirs {
		tm[theirs[i].Key] = &theirs[i]
		keys[theirs[i].Key] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	slices.Sort(sorted)
	var out []snapshotEntryV1
	conflicts, checks := 0, 0
	same := func(a, b *snapshotEntryV1) (bool, error) {
		if sameVersion(a, b) {
			return true, nil
		}
		if a == nil || b == nil {
			return false, nil
		}
		checks++
		return s.sameObject(a, b)
	}
	for _, k := range sorted {
		b, o, t := bm[k], om[k], tm[k]
		use := o
		ot, e := same(o, t)
		if e != nil {
			return nil, 0, checks, e
		}
		if !ot {
			tb, e := same(t, b)
			if e != nil {
				return nil, 0, checks, e
			}
			if !tb {
				ob, e := same(o, b)
				if e != nil {
					return nil, 0, checks, e
				}
				if ob {
					use = t
				} else {
					conflicts++
				}
			}
		}
		if use != nil {
			out = append(out, *use)
		}
	}
	return out, conflicts, checks, nil
}
func TestCaptureSemanticReput5000(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, bucket := range []string{"base", "ours", "theirs"} {
		if e = s.CreateBucket(bucket); e != nil {
			t.Fatal(e)
		}
	}
	root := filepath.Join(runtime.GOROOT(), "src", "cmd", "compile", "internal", "ssa")
	entries, e := os.ReadDir(root)
	if e != nil {
		t.Fatal(e)
	}
	var files []string
	for _, x := range entries {
		if !x.IsDir() && filepath.Ext(x.Name()) == ".go" {
			files = append(files, x.Name())
		}
	}
	if len(files) < 48 {
		t.Fatal("insufficient real files")
	}
	files = files[:48]
	source := map[string][]byte{}
	expected := map[string][]byte{}
	expectedMeta := map[string]string{}
	var trueConflicts int
	put := func(bucket, key string, b []byte, meta string) {
		t.Helper()
		if _, e := s.PutObject(bucket, key, b, "text/x-go", map[string]string{"test-source": meta}); e != nil {
			t.Fatal(e)
		}
	}
	for i, name := range files {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		source[name] = b
		put("base", name, b, "original")
		changed := append(append([]byte(nil), b...), []byte("\n// controlled branch edit\n")...)
		switch i % 8 {
		case 0:
			put("ours", name, b, "original")
			put("theirs", name, changed, "original")
			expected[name] = changed
			expectedMeta[name] = "original"
		case 1:
			put("ours", name, changed, "original")
			put("theirs", name, b, "original")
			expected[name] = changed
			expectedMeta[name] = "original"
		case 2:
			put("ours", name, b, "original")
			put("theirs", name, b, "changed")
			expected[name] = b
			expectedMeta[name] = "changed"
		case 3:
			put("ours", name, b, "original") // theirs removes
		case 4:
			put("theirs", name, b, "original") // ours removes
		case 5:
			put("ours", name, b, "ours")
			put("theirs", name, b, "theirs")
			expected[name] = b
			expectedMeta[name] = "ours"
			trueConflicts++
		case 6:
			put("ours", name, changed, "original")
			put("theirs", name, changed, "original")
			expected[name] = changed
			expectedMeta[name] = "original"
		case 7:
			put("ours", name, b, "original")
			put("theirs", name, b, "original")
			expected[name] = b
			expectedMeta[name] = "original"
		}
	}
	// New objects on both sides and separate real conflict control.
	put("ours", "added-ours", source[files[0]], "original")
	expected["added-ours"] = source[files[0]]
	expectedMeta["added-ours"] = "original"
	put("theirs", "added-theirs", source[files[1]], "original")
	expected["added-theirs"] = source[files[1]]
	expectedMeta["added-theirs"] = "original"
	capture := func(b string) []snapshotEntryV1 {
		t.Helper()
		c, e := s.CaptureTake(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: b, Members: []CaptureMember{{Name: "members", Kind: "snapshot", Bucket: b}}}, func() {})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.CaptureVerify(c.Series, c.Generation); e != nil {
			t.Fatal(e)
		}
		snap, e := s.readSnapshot(c.Members[0].ID)
		if e != nil {
			t.Fatal(e)
		}
		return snap.Entries
	}
	base, ours, theirs := capture("base"), capture("ours"), capture("theirs")
	// Distinct object versions must actually exist even when body and attributes match.
	oi, ok := slices.BinarySearchFunc(ours, files[0], func(x snapshotEntryV1, k string) int { return strings.Compare(x.Key, k) })
	bi, bok := slices.BinarySearchFunc(base, files[0], func(x snapshotEntryV1, k string) int { return strings.Compare(x.Key, k) })
	if !ok || !bok || sameVersion(&base[bi], &ours[oi]) {
		t.Fatal("reput unexpectedly identical version")
	}
	same, e := s.sameObject(&base[bi], &ours[oi])
	if e != nil || !same {
		t.Fatal("reput semantic identity", e)
	}
	var stock MemberMerge
	a := time.Now()
	got, e := s.mergeRows(base, ours, theirs, "", &stock)
	if e != nil {
		t.Fatal(e)
	}
	stockNS := time.Since(a).Nanoseconds()
	a = time.Now()
	out, conflicts, checks, e := mergeSemantic5000(s, base, ours, theirs)
	if e != nil {
		t.Fatal(e)
	}
	candidateNS := time.Since(a).Nanoseconds()
	if conflicts != trueConflicts || len(stock.Conflicts) <= trueConflicts || len(out) != len(expected) {
		t.Fatal("conflict or count", len(stock.Conflicts), conflicts, trueConflicts, len(got), len(out), len(expected))
	}
	for _, x := range out {
		want, ok := expected[x.Key]
		if !ok {
			t.Fatal("unexpected key", x.Key)
		}
		sum, e := decodeHexSHA256(x.ManifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		_, m, e := s.readBundleManifest(bundleManifestRef{x.ManifestUUID, sum})
		if e != nil {
			t.Fatal(e)
		}
		body, e := s.readManifestRange(m, byteRange{start: 0, end: m.TotalLength - 1})
		if e != nil || !bytes.Equal(body, want) {
			t.Fatal("body differs", x.Key, e)
		}
		if len(m.Metadata) != 1 || m.Metadata[0].Value != expectedMeta[x.Key] {
			t.Fatal("metadata differs", x.Key, m.Metadata)
		}
	}
	bad := slices.Clone(ours)
	bad[oi].ManifestSHA256 = fmt.Sprintf("%064x", 42)
	if _, _, _, e = mergeSemantic5000(s, base, bad, theirs); e == nil {
		t.Fatal("unverified descriptor accepted")
	}
	t.Logf("actual_files=%d stock_conflicts=%d semantic_conflicts=%d verified_keys=%d checks=%d stock_ns=%d semantic_ns=%d exact=true", len(files), len(stock.Conflicts), conflicts, len(out), checks, stockNS, candidateNS)
}
