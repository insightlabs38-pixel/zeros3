package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
	add(func(m *manifestV1) {
		m.ManifestUUID = "0190A3B2-0000-7000-8000-0000000000AA"
		m.VersionID = m.ManifestUUID
	})
	add(func(m *manifestV1) {
		m.ManifestUUID = "legacy-id"
		m.VersionID = "0190a3b2-0000-7000-8000-0000000000ab"
	})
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
		if _, _, err := decodeCompactManifest(b[:n], true, true, nil); err == nil {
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

// BenchmarkDF71Codec compares ZMF2 and ZMF4 on the DF66 shapes, with the
// object digest set as a PUT sets it (the only chunk's digest for one chunk).
func BenchmarkDF71Codec(b *testing.B) {
	for _, sh := range df66Shapes {
		m := df66Manifest(sh.n, sh.kv, sh.kl, sh.vl)
		m.ObjectSHA256 = strings.Repeat("ab", 32)
		if sh.n == 1 {
			m.ObjectSHA256 = m.Chunks[0].SHA256
		}
		for _, g := range []struct {
			name string
			enc  func(manifestV1) ([]byte, error)
		}{{"zmf2", encodeBinaryManifest}, {"zmf4", encodeCompactManifest}} {
			bin, err := g.enc(m)
			if err != nil {
				b.Fatal(err)
			}
			run := func(op string, f func() error) {
				b.Run(sh.name+"/"+op+"/"+g.name, func(b *testing.B) {
					b.ReportAllocs()
					b.ReportMetric(float64(len(bin)), "B/rec")
					for range b.N {
						if err := f(); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
			run("encode", func() error { _, err := g.enc(m); return err })
			run("decode-refs", func() error { _, err := decodeBinaryManifest(bin); return err })
			run("decode-rows", func() error { _, _, err := decodeBinaryManifestRows(bin, false); return err })
			run("created-at", func() error { _, _, err := decodeBinaryManifestCore(bin, false, false); return err })
			run("served", func() error { _, err := parseServedManifest(bin, m.ManifestUUID, [32]byte{}); return err })
		}
	}
}

// df71ManifestBytes returns the stored manifest record of bucket/key.
func df71ManifestBytes(t *testing.T, s *Store, bucket, key string) []byte {
	t.Helper()
	entry, _, err := s.GetObject(bucket, key)
	mustOK(t, err)
	_, data, err := s.readManifestSHA(entry.manifestUUID, entry.manifestSHA256)
	mustOK(t, err)
	return data
}

type df71Object struct {
	key, ctype string
	body       []byte
}

// df71Fill writes a PUT, a metadata PUT, a multi-chunk PUT, an overwrite, a
// copy with replaced metadata and a multipart object; it returns what each key holds.
func df71Fill(t *testing.T, s *Store, bucket, tag string) map[string][]byte {
	t.Helper()
	want := map[string][]byte{}
	for _, o := range []df71Object{{"small", "text/plain", []byte("small " + tag)}, {"typed", "text/x-unlisted", []byte("typed")},
		{"big", "application/octet-stream", b4Body(71, 3<<20)}, {"small", "text/plain", []byte("overwritten " + tag)}} {
		_, err := s.PutObject(bucket, tag+o.key, o.body, o.ctype, map[string]string{"x-amz-meta-tag": tag})
		mustOK(t, err)
		want[tag+o.key] = o.body
	}
	_, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: bucket, SrcKey: tag + "big", DstBucket: bucket, DstKey: tag + "copy",
		Directive: metadataDirectiveReplace, ContentType: "image/png", Metadata: map[string]string{"a": "b"}})
	mustOK(t, err)
	want[tag+"copy"] = want[tag+"big"]
	id, err := s.CreateMultipartUpload(bucket, tag+"mp", "application/json", nil)
	mustOK(t, err)
	p1, p2 := b4Body(72, 5<<20), []byte("tail")
	e1, err := s.UploadPart(bucket, tag+"mp", id, 1, p1)
	mustOK(t, err)
	e2, err := s.UploadPart(bucket, tag+"mp", id, 2, p2)
	mustOK(t, err)
	_, _, err = s.CompleteMultipartUpload(bucket, tag+"mp", id, []completedPart{{1, e1}, {2, e2}})
	mustOK(t, err)
	want[tag+"mp"] = append(bytes.Clone(p1), p2...)
	return want
}

func df71Check(t *testing.T, s *Store, bucket string, want map[string][]byte, stage string) {
	t.Helper()
	for k, b := range want {
		if _, got, err := s.GetObject(bucket, k); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s: %s: %v", stage, k, err)
		}
	}
	page, err := s.ListObjectsV2(bucket, "", "", "", 1000)
	mustOK(t, err)
	if fmt.Sprint(page) == "" {
		t.Fatalf("%s: empty list", stage)
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("%s: deep verify: %+v", stage, v)
	}
}

// TestDF71NewStoreWritesCompact: a new store writes ZMF4 for every write path,
// fences it at the first record and not before, and keeps it through reopen,
// maintenance, deep verify and a bundle round trip into a legacy store.
func TestDF71NewStoreWritesCompact(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	if f := s.formatSnapshot(); f.ManifestBinary != manifestCompactMarker || slices.Contains(f.Features, manifestCompactFeature) {
		t.Fatalf("fresh store format: %+v", f)
	}
	want := df71Fill(t, s, "b", "n/")
	f := s.formatSnapshot()
	if !slices.Contains(f.Features, manifestCompactFeature) || slices.Contains(f.Features, manifestBinFeature) {
		t.Fatalf("features after the first ZMF4 record: %v", f.Features)
	}
	for k := range want {
		data := df71ManifestBytes(t, s, "b", k)
		if !bytes.HasPrefix(data, []byte(manifestCompactMagic)) {
			t.Fatalf("%s: manifest %q", k, data[:4])
		}
		m, err := decodeBinaryManifest(data)
		mustOK(t, err)
		if k == "n/mp" && !strings.HasSuffix(m.ETag, "-2") || data[5]&zmf4ETagMask == zmf4ETagText {
			t.Fatalf("%s: ETag %q stored as form %d", k, m.ETag, data[5]&zmf4ETagMask)
		}
	}
	df71Check(t, s, "b", want, "written")
	mustOK(t, s.Close())
	df52Maintain(t, dir, repackOptions{})
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	df71Check(t, s, "b", want, "maintained and reopened")

	srv, signer := newTestServerAndSignerFor(t, s)
	peer := httptest.NewServer(srv)
	defer peer.Close()
	cfg := mustPeerConfig(peer, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, signer.region)
	snapshot, err := createSnapshotRemote(cfg, "b", "")
	mustOK(t, err)
	var portable bytes.Buffer
	_, err = s.exportBundle(snapshot.SnapshotID, &portable, true)
	mustOK(t, err)
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off")
	dest, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer dest.Close()
	im, err := dest.importBundle(bytes.NewReader(portable.Bytes()))
	mustOK(t, err)
	if df := dest.formatSnapshot(); im.SnapshotID != snapshot.SnapshotID || !slices.Contains(df.Features, manifestCompactFeature) ||
		slices.Contains(df.Features, manifestBinFeature) {
		t.Fatalf("import into a JSON store: %+v features %v", im, df.Features)
	}
	if v, err := dest.Verify(true); err != nil || !v.OK() {
		t.Fatalf("imported: %v %+v", err, v)
	}
}

// TestDF71MixedGenerations: JSON, ZMF2 and ZMF4 manifests in one store read,
// list, maintain and verify alike; a store fenced for ZMF4 keeps writing it.
func TestDF71MixedGenerations(t *testing.T) {
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off") // the test selects each writer itself
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	want := df71Fill(t, s, "b", "json/")
	s.writeBinaryManifests = true
	for k, v := range df71Fill(t, s, "b", "zmf2/") {
		want[k] = v
	}
	s.writeCompactManifests = true
	for k, v := range df71Fill(t, s, "b", "zmf4/") {
		want[k] = v
	}
	for _, g := range []struct{ tag, magic string }{{"json/", "{"}, {"zmf2/", manifestBinMagic}, {"zmf4/", manifestCompactMagic}} {
		if data := df71ManifestBytes(t, s, "b", g.tag+"big"); !bytes.HasPrefix(data, []byte(g.magic)) {
			t.Fatalf("%s: %q", g.tag, data[:4])
		}
	}
	df71Check(t, s, "b", want, "mixed")
	mustOK(t, s.Close())
	df52Maintain(t, dir, repackOptions{})
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	df71Check(t, s, "b", want, "mixed, maintained")
	for _, k := range []string{"json/small", "zmf2/small"} {
		mustOK(t, s.DeleteObject("b", k))
		delete(want, k)
	}
	s.writeBinaryManifests = true // as `serve -binary-manifests`: the store is fenced for ZMF4, so it writes ZMF4
	s.writeCompactManifests = slices.Contains(s.formatSnapshot().Features, manifestCompactFeature)
	_, err = s.PutObject("b", "late", []byte("late"), "", nil)
	mustOK(t, err)
	want["late"] = []byte("late")
	if data := df71ManifestBytes(t, s, "b", "late"); !bytes.HasPrefix(data, []byte(manifestCompactMagic)) {
		t.Fatalf("late write: %q", data[:4])
	}
	df71Check(t, s, "b", want, "after deletes")
}

// TestDF71FencesAndOlderBuilds: the DF69-70 build (it knows ZMF2, not ZMF4)
// refuses a ZMF4 store without changing it; a pre-feature build refuses to
// collect it; legacy copy and authority revert keep the fences right.
func TestDF71FencesAndOlderBuilds(t *testing.T) {
	g1CDCSpecific(t, "storelevel") // older builds open a CDC store; body records raise the format level
	if testing.Short() {
		t.Skip("builds historical binaries")
	}
	prior := buildBinaryAt(t, "08fcb4bc81baa544ca6de6cd497847a66afe47a3")
	prefeature := buildOldBinary(t)
	t.Setenv("ZEROS3_JOURNAL_COMPACT", "off") // as TestDF40PrefeatureBinaryManifests: the pre-feature build reaches the manifests
	t.Setenv("ZEROS3_PACK_FORMAT", "2")       // DF130: new stores name packroot1, a fence of its own (TestDF130MigrationAndOldBuild)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.Close())
	// Before the first ZMF4 record nothing is fenced: the prior build still opens the store.
	if out, errOut, code := runZeros3CLI(t, prior, "stats", "-store", dir); code != 0 {
		t.Fatalf("prior build on an unfenced store: %s %s", out, errOut)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	want := map[string][]byte{}
	for i := range 30 {
		k := fmt.Sprintf("k%02d", i%20)
		want[k] = []byte(strings.Repeat(k, 1500+i))
		_, err := s.PutObject("b", k, want[k], "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	before := treeDigest(t, dir)
	for _, args := range [][]string{{"stats", "-store", dir}, {"gc", "-store", dir, "-apply"}, {"verify", "-store", dir}} {
		if _, errOut, code := runZeros3CLI(t, prior, args...); code == 0 || !strings.Contains(errOut, manifestCompactFeature) {
			t.Fatalf("prior build %v: code=%d %q", args, code, errOut)
		}
	}
	if _, errOut, code := runZeros3CLI(t, prefeature, "gc", "-store", dir, "-apply"); code == 0 || !strings.Contains(errOut, "refusing to delete anything") {
		t.Fatalf("pre-feature gc: code=%d %q", code, errOut)
	}
	if after := treeDigest(t, dir); after != before {
		t.Fatal("an older build changed the ZMF4 store")
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	df71Check(t, s, "b", want, "after the older builds")
	mustOK(t, s.Close())
	// A legacy copy of a current-only ZMF4 store is readable by the pre-feature build.
	src, legacy := filepath.Join(t.TempDir(), "src"), filepath.Join(t.TempDir(), "legacy")
	s, err = OpenStore(src)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", b4Body(73, 2<<20), "text/plain", map[string]string{"m": "1"})
	mustOK(t, err)
	mustOK(t, s.Close())
	mustOK(t, copyLegacyStore(src, legacy))
	legacy = filepath.Join(legacy, "store")
	if f, _ := readFormatVersion(t, legacy); f.ManifestBinary != "" || slices.Contains(f.Features, manifestCompactFeature) {
		t.Fatalf("legacy copy format: %+v", f)
	}
	if out, errOut, code := runZeros3CLI(t, prefeature, "verify", "-store", legacy, "-deep"); code != 0 {
		t.Fatalf("pre-feature build on the legacy copy: %s %s", out, errOut)
	}
}

// TestDF71AuthorityRevertKeepsManifestFences: lowering the authority floor
// keeps the manifest features, since the manifest records stay.
func TestDF71AuthorityRevertKeepsManifestFences(t *testing.T) {
	l := authHistoryLab(t, 171, 5, 1_000_000)
	l.close()
	l.open()
	l.migrate(AuthPolicy{MinSaving: 0.05})
	l.reclaim()
	rep, err := l.s.AuthorityRevertAll()
	if err != nil || rep.Records == 0 {
		t.Fatalf("revert: %+v %v", rep, err)
	}
	l.exact("reverted")
	l.close()
	if f, _ := readFormatVersion(t, l.dir); !slices.Contains(f.Features, manifestCompactFeature) {
		t.Fatalf("features after the floor was lowered: %v", f.Features)
	}
	l.open()
	l.verifyOK("reverted, reopened")
	l.close()
}
