package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// df71Manifests are edge manifests for the ZMF4 codec: every compact and text
// form of every field, nil and empty lists, and the DF66 golden shapes.
func df71Manifests() []manifestV1 {
	out := df66GoldenManifests()
	r := rand.New(rand.NewPCG(71, 1))
	for _, n := range []int{0, 1, 2, 7, 64} {
		out = append(out, df57Manifest(r, n))
	}
	base := df66Manifest(1, 0, 0, 0)
	base.ManifestUUID = "0190a3b2-0000-7000-8000-0000000000aa"
	base.VersionID = base.ManifestUUID
	base.ETag = "0123456789abcdef0123456789abcdef"
	base.ObjectSHA256 = base.Chunks[0].SHA256
	add := func(f func(m *manifestV1)) {
		m := base
		m.Chunks = append([]chunkRef(nil), base.Chunks...)
		f(&m)
		out = append(out, m)
	}
	add(func(m *manifestV1) {})
	add(func(m *manifestV1) { m.VersionID = "0190a3b2-0000-7000-8000-0000000000ab" })
	add(func(m *manifestV1) { m.VersionID = "null" })
	add(func(m *manifestV1) { m.VersionID = "" })
	add(func(m *manifestV1) { m.ManifestUUID = "0190A3B2-0000-7000-8000-0000000000AA"; m.VersionID = m.ManifestUUID })
	add(func(m *manifestV1) { m.ManifestUUID = "legacy-id"; m.VersionID = "0190a3b2-0000-7000-8000-0000000000ab" })
	add(func(m *manifestV1) { m.ManifestUUID = "legacy-id"; m.VersionID = "other" })
	for _, e := range []string{"", "x", "0123456789abcdef0123456789abcdef-1", "0123456789abcdef0123456789abcdef-10000",
		"0123456789abcdef0123456789abcdef-2147483647", "0123456789abcdef0123456789abcdef-2147483648",
		"0123456789abcdef0123456789abcdef-0", "0123456789abcdef0123456789abcdef-01", "0123456789abcdef0123456789abcdef-",
		"0123456789ABCDEF0123456789abcdef", "0123456789abcdef0123456789abcdef-+1", "\"0123456789abcdef0123456789abcdef\"",
		"0123456789abcdef0123456789abcdef0"} {
		add(func(m *manifestV1) { m.ETag = e })
	}
	for _, ct := range []string{"", "text/plain", "text/x-unlisted", "Application/Octet-Stream", "é/x"} {
		add(func(m *manifestV1) { m.ContentType = ct })
	}
	for _, at := range []time.Time{time.Unix(0, 0).UTC(), time.Unix(-1, 999).UTC(), time.Unix(1765000000, 1).In(time.FixedZone("UTC", 0)),
		time.Unix(1765000000, 1).In(time.FixedZone("x", -7200)), time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2300, 1, 1, 0, 0, 0, 5, time.UTC), time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC), {}} {
		add(func(m *manifestV1) { m.CreatedAt = at })
	}
	add(func(m *manifestV1) { m.ObjectSHA256 = "" })
	add(func(m *manifestV1) { m.ObjectSHA256 = strings.Repeat("ab", 32) })
	add(func(m *manifestV1) { m.ObjectSHA256 = strings.ToUpper(m.Chunks[0].SHA256) })
	add(func(m *manifestV1) { m.Chunks[0].SHA256 = strings.ToUpper(m.Chunks[0].SHA256) })
	add(func(m *manifestV1) { m.Metadata = []metadataKV{} })
	add(func(m *manifestV1) { m.Metadata = []metadataKV{{"a", ""}, {"b", "é"}} })
	add(func(m *manifestV1) { m.VerifiedIngest = true })
	add(func(m *manifestV1) { m.Chunks, m.TotalLength, m.ObjectSHA256 = nil, 0, "" })
	add(func(m *manifestV1) { m.Chunks, m.TotalLength = []chunkRef{}, 0 })
	add(func(m *manifestV1) { m.Chunks = append(m.Chunks, m.Chunks[0]); m.TotalLength *= 2 })
	return out
}

// TestDF71CompactDifferential: ZMF4 encodes exactly the manifests ZMF2 encodes,
// decodes them to the value ZMF2 decodes, in every decoder mode, and is the
// only encoding of that value.
func TestDF71CompactDifferential(t *testing.T) {
	for i, m := range df71Manifests() {
		b2, e2 := encodeBinaryManifest(m)
		b4, e4 := encodeCompactManifest(m)
		if (e2 == nil) != (e4 == nil) {
			t.Fatalf("%d: ZMF2 %v, ZMF4 %v", i, e2, e4)
		}
		if e2 != nil {
			continue
		}
		if !isBinaryManifest(b4) || len(b4) >= len(b2) {
			t.Fatalf("%d: ZMF4 %d bytes, ZMF2 %d", i, len(b4), len(b2))
		}
		for _, refs := range []bool{true, false} {
			for _, text := range []bool{true, false} {
				w, wrows, werr := decodeBinaryManifestCore(b2, refs, text)
				g, grows, gerr := decodeBinaryManifestCore(b4, refs, text)
				if werr != nil || gerr != nil || !reflect.DeepEqual(g, w) || !bytes.Equal(grows, wrows) ||
					g.CreatedAt.String() != w.CreatedAt.String() {
					t.Fatalf("%d refs=%v text=%v: %v %v\nZMF4 %+v\nZMF2 %+v", i, refs, text, gerr, werr, g, w)
				}
			}
		}
		back, _ := decodeBinaryManifest(b4)
		if again, err := encodeCompactManifest(back); err != nil || !bytes.Equal(again, b4) {
			t.Fatalf("%d: re-encoding differs: %v", i, err)
		}
		sha := sha256.Sum256(b4)
		s4, err4 := parseServedManifest(b4, m.ManifestUUID, sha)
		s2, err2 := parseServedManifest(b2, m.ManifestUUID, sha)
		if err4 != nil || err2 != nil || !reflect.DeepEqual(s4, s2) {
			t.Fatalf("%d: served projection differs: %v %v", i, err4, err2)
		}
		var viaUnmarshal manifestV1
		if err := unmarshalManifest(b4, &viaUnmarshal); err != nil || !reflect.DeepEqual(viaUnmarshal, back) {
			t.Fatalf("%d: unmarshalManifest: %v", i, err)
		}
		if len(b4) <= 4096 { // every truncation and bit flip of the small records
			df71CheckMutations(t, b4)
		}
	}
}

// df71CheckMutations: no truncation is accepted, and an accepted bit flip is
// itself the canonical encoding of what it decodes to.
func df71CheckMutations(t *testing.T, b []byte) {
	t.Helper()
	for n := range len(b) {
		if _, _, err := decodeCompactManifest(b[:n], true, true); err == nil {
			t.Fatalf("truncation to %d accepted", n)
		}
	}
	for i := range b {
		for bit := range 8 {
			bad := bytes.Clone(b)
			bad[i] ^= 1 << bit
			if err := df71CheckAccepted(bad); err != nil {
				t.Fatalf("flip %d.%d: %v", i, bit, err)
			}
		}
	}
}

// df71CheckAccepted checks one input: the modes agree on acceptance, and an
// accepted input re-encodes to itself and is a value ZMF2 encodes the same way.
func df71CheckAccepted(data []byte) error {
	full, rows, err := decodeBinaryManifestCore(data, true, true)
	lite, lrows, lerr := decodeBinaryManifestCore(data, false, false)
	if (err == nil) != (lerr == nil) || err != nil && err.Error() != lerr.Error() {
		return fmt.Errorf("modes disagree: %v / %v", err, lerr)
	}
	if err != nil || !bytes.HasPrefix(data, []byte(manifestCompactMagic)) {
		return nil
	}
	if !bytes.Equal(rows, lrows) || !full.CreatedAt.Equal(lite.CreatedAt) || full.TotalLength != lite.TotalLength ||
		full.VerifiedIngest != lite.VerifiedIngest || lite.ManifestUUID != "" || lite.Metadata != nil || lite.Chunks != nil {
		return fmt.Errorf("validate-only fields differ")
	}
	again, err := encodeCompactManifest(full)
	if err != nil || !bytes.Equal(again, data) {
		return fmt.Errorf("accepted a noncanonical encoding (%v)", err)
	}
	b2, err := encodeBinaryManifest(full)
	if err != nil {
		return fmt.Errorf("accepted a value ZMF2 refuses: %v", err)
	}
	if w, _ := decodeBinaryManifest(b2); !reflect.DeepEqual(w, full) {
		return fmt.Errorf("ZMF2 decodes the value differently")
	}
	return nil
}

func FuzzDF71Compact(f *testing.F) {
	for _, m := range df71Manifests()[:12] {
		if b, err := encodeCompactManifest(m); err == nil {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if err := df71CheckAccepted(data); err != nil {
			t.Fatal(err)
		}
	})
}

// df71Golden pins the ZMF4 encodings of the DF66 golden manifests (SHA-256 of the bytes).
var df71Golden = []string{
	"6c7f28afc2d1d800502cb3d9eca19f9dc9be950f7b3ea38e6370aad7d47a3d4f", // 117 bytes
	"93e7ceebc42516681c75723f1e1b265d0c8b3d51bcd308e3c0f6ac6162bd25d6", // 4005 bytes
	"11537bcbc7a8c6fd8203c56328cfccff4a9f750d72cb6e77c1840e718226d24e", // 741 bytes
	"11c9ea8c65ad403d3af6fa76a2fc2df7c8d807bace85e4f85757e3227b6bd98a", // 589907 bytes
	"c5d98c29a65756b198b0b8f1298a08db61d06e367955f6a4f6ab4101cbe97f89", // 175 bytes
	"4a15d1c713010082cf8153a8ade56ff8585c6df6aa4f7344ffd62ea80758b1a0", // 89 bytes
}

func TestDF71EncodeGolden(t *testing.T) {
	for i, m := range df66GoldenManifests() {
		b, err := encodeCompactManifest(m)
		if err != nil {
			t.Fatal(i, err)
		}
		sum := sha256.Sum256(b)
		got := hex.EncodeToString(sum[:])
		if os.Getenv("ZEROS3_DF71_GOLDEN") != "" {
			fmt.Printf("%q, // %d bytes\n", got, len(b))
			continue
		}
		if i >= len(df71Golden) || got != df71Golden[i] {
			t.Fatalf("manifest %d: canonical ZMF4 encoding changed: %s", i, got)
		}
	}
	// One record spelled out (85 bytes): a one-chunk PUT of 1000 bytes. Flags: object digest = the chunk's;
	// forms: MD5 ETag, Unix time. UUID, content type 1, ETag, time, no metadata, one row.
	m := df66GoldenManifests()[0]
	m.ObjectSHA256 = m.Chunks[0].SHA256
	b, _ := encodeCompactManifest(m)
	want := "5a4d4634" + "8405" + "0190a3b2000070008000000000000000" + "01" + "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee" +
		"154dec13268a7e18" + "00" + "01" + m.Chunks[0].SHA256 + "e8030000"
	if got := hex.EncodeToString(b); got != want {
		t.Fatalf("one-chunk record:\n got %s\nwant %s", got, want)
	}
}
