package main

// DF57 differential tests: the rewritten shared primitives against verbatim
// copies of the incumbent implementations (df57ref*).

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func df57RefEncodeBytes(raw []byte) string {
	var sb strings.Builder
	for _, b := range raw {
		if isUnreservedByte(b) {
			sb.WriteByte(b)
		} else {
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String()
}

func df57RefCanonicalURI(rawPath string) (string, error) {
	if rawPath == "" {
		rawPath = "/"
	}
	segs := strings.Split(rawPath, "/")
	for i, seg := range segs {
		decoded, err := percentDecodeToBytes(seg)
		if err != nil {
			return "", err
		}
		segs[i] = df57RefEncodeBytes(decoded)
	}
	return strings.Join(segs, "/"), nil
}

func df57RefCanonicalQuery(rawQuery, excludeKey string) (string, error) {
	if rawQuery == "" {
		return "", nil
	}
	parts := strings.Split(rawQuery, "&")
	pairs := make([]queryPair, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		rawK, rawV := p, ""
		if idx := strings.IndexByte(p, '='); idx >= 0 {
			rawK, rawV = p[:idx], p[idx+1:]
		}
		dk, err := percentDecodeToBytes(rawK)
		if err != nil {
			return "", err
		}
		if excludeKey != "" && string(dk) == excludeKey {
			continue
		}
		dv, err := percentDecodeToBytes(rawV)
		if err != nil {
			return "", err
		}
		pairs = append(pairs, queryPair{k: df57RefEncodeBytes(dk), v: df57RefEncodeBytes(dv)})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].k != pairs[j].k {
			return pairs[i].k < pairs[j].k
		}
		return pairs[i].v < pairs[j].v
	})
	out := make([]string, len(pairs))
	for i, p := range pairs {
		out[i] = p.k + "=" + p.v
	}
	return strings.Join(out, "&"), nil
}

func df57RefCanonicalHeaders(r *http.Request, signed []string) (string, error) {
	names := append([]string{}, signed...)
	sort.Strings(names)
	var sb strings.Builder
	for _, name := range names {
		var value string
		if strings.EqualFold(name, "host") {
			value = r.Host
		} else {
			vals := r.Header.Values(http.CanonicalHeaderKey(name))
			if len(vals) == 0 {
				return "", fmt.Errorf("missing signed header %q", name)
			}
			trimmed := make([]string, len(vals))
			for i, v := range vals {
				trimmed[i] = collapseWhitespace(strings.TrimSpace(v))
			}
			value = strings.Join(trimmed, ",")
		}
		sb.WriteString(strings.ToLower(name))
		sb.WriteByte(':')
		sb.WriteString(value)
		sb.WriteByte('\n')
	}
	return sb.String(), nil
}

func df57RefSignedHeadersList(signed []string) string {
	names := make([]string, len(signed))
	for i, n := range signed {
		names[i] = strings.ToLower(n)
	}
	sort.Strings(names)
	return strings.Join(names, ";")
}

func df57ErrText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// df57Text draws strings over an alphabet weighted toward SigV4 edge cases:
// reserved bytes, percent triplets (valid and broken), case, tabs, runs of
// spaces, multi-byte and invalid UTF-8.
func df57Text(r *rand.Rand, max int) string {
	pieces := []string{"a", "Z", "0", "-", "_", ".", "~", "/", "%", "%2F", "%2f", "%4", "%zz", "%41", "+", "=", "&", " ", "  ", "\t", "é", "\xff", "日本", "*", "?", "#", "\x00", "İ", "K"}
	var sb strings.Builder
	for n := r.IntN(max + 1); n > 0; n-- {
		sb.WriteString(pieces[r.IntN(len(pieces))])
	}
	return sb.String()
}

func TestDF57ParseAuthorizationHeader(t *testing.T) {
	for _, cred := range []string{"a/b/c/d/aws4_request", "a/b/c/d", "a/b/c/d/e/aws4_request", "a/b/c/d/x", "/////", "a//c/d/aws4_request", "a/b/c/d/aws4_request/"} {
		h := "AWS4-HMAC-SHA256 Credential=" + cred + ", SignedHeaders=host;x-amz-date, Signature=ab"
		auth, err := parseAuthorizationHeader(h)
		cp := strings.Split(cred, "/")
		ok := len(cp) == 5 && cp[4] == "aws4_request"
		if (err == nil) != ok || ok && (auth.accessKeyID != cp[0] || auth.date != cp[1] || auth.region != cp[2] || auth.service != cp[3]) {
			t.Fatalf("credential %q: %+v %v", cred, auth, err)
		}
	}
}

func TestDF57SigV4CanonicalDifferential(t *testing.T) {
	r := rand.New(rand.NewPCG(57, 1))
	for i := range 20000 {
		p := df57Text(r, 12)
		got, gerr := sigv4CanonicalURI(p)
		want, werr := df57RefCanonicalURI(p)
		if got != want && werr == nil || df57ErrText(gerr) != df57ErrText(werr) {
			t.Fatalf("uri %q: got %q %v, want %q %v", p, got, gerr, want, werr)
		}
		raw := []byte(df57Text(r, 10))
		if g, w := sigv4EncodeBytes(raw), df57RefEncodeBytes(raw); g != w {
			t.Fatalf("encode %q: %q vs %q", raw, g, w)
		}
		q := df57Text(r, 14)
		for _, ex := range []string{"", "X-Amz-Signature", "a"} {
			got, gerr := sigv4CanonicalQueryExcluding(q, ex)
			want, werr := df57RefCanonicalQuery(q, ex)
			if got != want && werr == nil || df57ErrText(gerr) != df57ErrText(werr) {
				t.Fatalf("query %q ex %q: got %q %v, want %q %v", q, ex, got, gerr, want, werr)
			}
		}
		// Headers: random names (case, unsorted, duplicates, host), repeated values.
		req, _ := http.NewRequest(http.MethodGet, "http://h/", nil)
		req.Host = df57Text(r, 4)
		nameChoices := []string{"host", "Host", "x-amz-date", "X-Amz-Date", "x-amz-content-sha256", "content-type", "x-amz-meta-a", "x-amz-meta-B", "x_odd", "x amz", "é-x", "a.b", "missing"}
		var signed []string
		for n := 1 + r.IntN(5); n > 0; n-- {
			signed = append(signed, nameChoices[r.IntN(len(nameChoices))])
		}
		for _, name := range nameChoices[:len(nameChoices)-1] {
			for k := r.IntN(3); k > 0; k-- {
				req.Header.Add(name, df57Text(r, 6))
			}
		}
		if i%3 == 0 {
			sort.Strings(signed)
		}
		gotH, gerr := sigv4CanonicalHeaders(req, signed)
		wantH, werr := df57RefCanonicalHeaders(req, signed)
		if gotH != wantH && werr == nil || df57ErrText(gerr) != df57ErrText(werr) {
			t.Fatalf("headers %q: got %q %v, want %q %v", signed, gotH, gerr, wantH, werr)
		}
		if g, w := sigv4SignedHeadersList(signed), df57RefSignedHeadersList(signed); g != w {
			t.Fatalf("signed list %q: %q vs %q", signed, g, w)
		}
		name := df57Text(r, 6)
		var kb [64]byte
		if key, ok := canonicalHeaderKeyInto(&kb, name); ok && string(key) != http.CanonicalHeaderKey(name) {
			t.Fatalf("header key %q: %q vs %q", name, key, http.CanonicalHeaderKey(name))
		}
		hdr := http.Header{http.CanonicalHeaderKey(name): {"v"}}
		if g, w := headerValuesFor(hdr, name), hdr.Values(name); !reflect.DeepEqual(g, w) {
			t.Fatalf("header values %q: %q vs %q", name, g, w)
		}
		v := df57Text(r, 8)
		if g, w := string(appendCanonicalHeaderValue(nil, v)), collapseWhitespace(strings.TrimSpace(v)); g != w {
			t.Fatalf("header value %q: %q vs %q", v, g, w)
		}
	}
}

func TestDF57HMACMatchesCryptoHMAC(t *testing.T) {
	r := rand.New(rand.NewPCG(57, 2))
	for _, klen := range []int{0, 1, 32, 63, 64, 65, 200} {
		for _, mlen := range []int{0, 1, 55, 56, 64, 119, 120, 447, 448, 449, 2000} {
			key, msg := make([]byte, klen), make([]byte, mlen)
			for i := range key {
				key[i] = byte(r.Uint32())
			}
			for i := range msg {
				msg[i] = byte(r.Uint32())
			}
			h := hmac.New(sha256.New, key)
			h.Write(msg)
			want := h.Sum(nil)
			if got := hmacSHA256Sum(key, msg); !bytes.Equal(got[:], want) {
				t.Fatalf("key %d msg %d: hmac mismatch", klen, mlen)
			}
			if got := hmacSHA256(key, string(msg)); !bytes.Equal(got, want) {
				t.Fatalf("key %d msg %d: hmac (string) mismatch", klen, mlen)
			}
		}
	}
}

// TestDF57SignatureCaseAndLength checks the decoded signature comparison:
// upper-case hex still verifies; a truncated, extended or non-hex signature
// does not.
func TestDF57SignatureCaseAndLength(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	mk := func(mut func(string) string) int {
		req := mustAuthRequest(t, signer)
		a := req.Header.Get("Authorization")
		i := strings.LastIndex(a, "Signature=") + len("Signature=")
		req.Header.Set("Authorization", a[:i]+mut(a[i:]))
		w := newDF57Recorder()
		srv.ServeHTTP(w, req)
		return w.code
	}
	if c := mk(func(s string) string { return s }); c != http.StatusOK {
		t.Fatalf("valid: %d", c)
	}
	if c := mk(strings.ToUpper); c != http.StatusOK {
		t.Fatalf("upper-case signature: %d", c)
	}
	for name, mut := range map[string]func(string) string{
		"short": func(s string) string { return s[:63] },
		"long":  func(s string) string { return s + "0" },
		"nonhex": func(s string) string {
			return "g" + s[1:]
		},
		"flip": func(s string) string {
			b := []byte(s)
			b[10] ^= 1
			return string(b)
		},
	} {
		if c := mk(mut); c != http.StatusForbidden {
			t.Fatalf("%s signature: %d", name, c)
		}
	}
}

type df57Recorder struct {
	h    http.Header
	code int
}

func newDF57Recorder() *df57Recorder                { return &df57Recorder{h: http.Header{}, code: http.StatusOK} }
func (d *df57Recorder) Header() http.Header         { return d.h }
func (d *df57Recorder) Write(p []byte) (int, error) { return len(p), nil }
func (d *df57Recorder) WriteHeader(c int)           { d.code = c }

func mustAuthRequest(t *testing.T, signer testSigner) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.RequestURI = "/"
	signTestRequest(t, req, signer, "/", "", nil, time.Now(), nil)
	return req
}

// df57RefDecodeBinary is the incumbent (f8b0db08) decodeBinaryManifestCore.
func df57RefDecodeBinary(data []byte, refs bool) (manifestV1, []byte, error) {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	if len(data) < manifestBinHeader || len(data) > maxManifestBin || string(data[:4]) != manifestBinMagic ||
		data[4]&^15 != 0 || !allZero(data[5:8]) || binary.LittleEndian.Uint64(data[8:]) > math.MaxInt64 {
		return m, nil, errors.New("manifest binary: invalid header")
	}
	flags := data[4]
	m.VerifiedIngest = flags&8 != 0
	m.TotalLength = int64(binary.LittleEndian.Uint64(data[8:]))
	r := binaryManifestReader{rest: data[manifestBinHeader:]}
	m.ManifestUUID, m.VersionID, m.ContentType, m.ETag = r.text(), r.text(), r.text(), r.text()
	stamp := r.text()
	if err := m.CreatedAt.UnmarshalText([]byte(stamp)); err != nil || m.ManifestUUID == "" {
		return m, nil, errors.New("manifest binary: invalid identity or creation time")
	}
	if canonical, _ := m.CreatedAt.MarshalText(); string(canonical) != stamp {
		return m, nil, errors.New("manifest binary: noncanonical creation time")
	}
	if flags&4 != 0 {
		m.ObjectSHA256 = hex.EncodeToString(r.take(sha256.Size))
	}
	nm := r.count(min(len(r.rest)/2, 1<<20))
	if flags&2 == 0 || nm != 0 {
		m.Metadata = make([]metadataKV, nm)
	}
	for i := range m.Metadata {
		m.Metadata[i] = metadataKV{Key: r.text(), Value: r.text()}
		if i > 0 && m.Metadata[i-1].Key >= m.Metadata[i].Key {
			return m, nil, errors.New("manifest binary: unordered metadata")
		}
	}
	n := r.count(len(r.rest) / manifestBinChunk)
	rows := r.take(n * manifestBinChunk)
	claimed := r.take(sha256.Size)
	if r.err != nil {
		return m, nil, r.err
	}
	clid := manifestChunkListID(rows)
	if len(r.rest) != 0 || !bytes.Equal(clid[:], claimed) || flags&1 != 0 && n != 0 || flags&2 != 0 && nm != 0 {
		return m, nil, errors.New("manifest binary: chunk-list identity, flags, or length mismatch")
	}
	if refs && flags&1 == 0 { // flags&1: a nil chunk list (n != 0 was refused above)
		m.Chunks = make([]chunkRef, n)
	}
	var total int64
	for i := range n {
		row := rows[i*manifestBinChunk:]
		length := int64(binary.LittleEndian.Uint32(row[32:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest binary: invalid chunk length")
		}
		if refs {
			m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(row[:32]), Length: length}
		}
		total += length
	}
	if total != m.TotalLength {
		return m, nil, errors.New("manifest binary: chunk lengths disagree with total")
	}
	return m, rows, nil
}

func df57Manifest(r *rand.Rand, chunks int) manifestV1 {
	m := manifestV1{
		ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256",
		ManifestUUID: fmt.Sprintf("m-%d", r.Uint64()), VersionID: "v1", ContentType: "text/plain", ETag: "e",
		CreatedAt: time.Unix(1700000000+int64(r.IntN(1e6)), int64(r.IntN(1e9))).UTC(),
	}
	if r.IntN(2) == 0 {
		var sum [32]byte
		sum[0] = byte(r.Uint32())
		m.ObjectSHA256 = hex.EncodeToString(sum[:])
	}
	if r.IntN(3) > 0 {
		m.Metadata = []metadataKV{{Key: "a", Value: "1"}, {Key: "b", Value: "é"}}
	}
	if chunks > 0 || r.IntN(2) == 0 {
		m.Chunks = make([]chunkRef, chunks)
	}
	for i := range m.Chunks {
		var sum [32]byte
		for j := range sum {
			sum[j] = byte(r.Uint32())
		}
		m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: 1 + int64(r.IntN(cdcMaxChunkSize))}
		m.TotalLength += m.Chunks[i].Length
	}
	return m
}

// TestDF57BinaryManifestDifferential checks the decoded chunk list, the
// rows-only decode and the served projection of binary manifests against the
// JSON form of the same manifest.
func TestDF57BinaryManifestDifferential(t *testing.T) {
	r := rand.New(rand.NewPCG(57, 3))
	for _, n := range []int{0, 1, 2, 7, 64, 1024} {
		m := df57Manifest(r, n)
		bin, err := encodeBinaryManifest(m)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeBinaryManifest(bin)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, m) {
			t.Fatalf("n=%d: round trip differs:\n%+v\n%+v", n, got, m)
		}
		noRefs, rows, err := decodeBinaryManifestRows(bin, false)
		want := m
		want.Chunks = nil
		if err != nil || !reflect.DeepEqual(noRefs, want) || len(rows) != n*manifestBinChunk {
			t.Fatalf("n=%d: rows-only decode differs: %v", n, err)
		}
		sha := sha256.Sum256(bin)
		sm, err := parseServedManifest(bin, m.ManifestUUID, sha)
		if err != nil {
			t.Fatal(err)
		}
		ref, err := newServedManifest(m, sha)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(sm, ref) {
			t.Fatalf("n=%d: served projection differs", n)
		}
		js, _ := json.Marshal(m)
		smj, err := parseServedManifest(js, m.ManifestUUID, sha)
		if err != nil || !reflect.DeepEqual(smj.sums, sm.sums) || !reflect.DeepEqual(smj.ends, sm.ends) {
			t.Fatalf("n=%d: JSON and binary served projections differ: %v", n, err)
		}
		// Corrupt and truncated forms: same result and error text as the
		// incumbent decoder, and the served projection fails alike.
		for k := range 256 {
			bad := bytes.Clone(bin)
			if k%4 == 3 {
				bad = bad[:r.IntN(len(bad))]
			} else {
				bad[r.IntN(len(bad))] ^= byte(1 + k%255)
			}
			if bytes.HasPrefix(bad, []byte(manifestCompactMagic)) {
				continue // a ZMF4 header: TestDF71CompactDifferential covers that generation
			}
			for _, refs := range []bool{true, false} {
				g, grows, e1 := decodeBinaryManifestCore(bad, refs, true)
				w, wrows, e0 := df57RefDecodeBinary(bad, refs)
				if df57ErrText(e1) != df57ErrText(e0) || e0 == nil && (!reflect.DeepEqual(g, w) || !bytes.Equal(grows, wrows)) {
					t.Fatalf("n=%d refs=%v: corrupt input: got %v, incumbent %v", n, refs, e1, e0)
				}
			}
			if err := df66CheckValidateOnly(bad); err != nil {
				t.Fatalf("n=%d: corrupt input: %v", n, err)
			}
			_, e1 := decodeBinaryManifest(bad)
			_, e2 := parseServedManifest(bad, m.ManifestUUID, sha)
			if (e1 == nil) != (e2 == nil) {
				t.Fatalf("n=%d: corrupt byte: decode %v, served %v", n, e1, e2)
			}
		}
	}
}

func FuzzDF57BinaryManifest(f *testing.F) {
	r := rand.New(rand.NewPCG(57, 4))
	for _, n := range []int{0, 1, 3} {
		bin, _ := encodeBinaryManifest(df57Manifest(r, n))
		f.Add(bin)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if bytes.HasPrefix(data, []byte(manifestCompactMagic)) {
			return // ZMF4: FuzzDF71Compact
		}
		for _, refs := range []bool{true, false} {
			g, grows, e1 := decodeBinaryManifestCore(data, refs, true)
			w, wrows, e0 := df57RefDecodeBinary(data, refs)
			if df57ErrText(e1) != df57ErrText(e0) || e0 == nil && (!reflect.DeepEqual(g, w) || !bytes.Equal(grows, wrows)) {
				t.Fatalf("refs=%v: got %v, incumbent %v", refs, e1, e0)
			}
		}
		if err := df66CheckValidateOnly(data); err != nil {
			t.Fatal(err)
		}
		if bytes.HasPrefix(data, []byte(manifestBinMagic)) {
			sm, err := parseServedManifest(data, "id", [32]byte{})
			m, merr := decodeBinaryManifest(data)
			if (err == nil) != (merr == nil) {
				t.Fatalf("served %v, decode %v", err, merr)
			}
			if err == nil {
				ref, rerr := newServedManifest(m, [32]byte{})
				if rerr != nil || !reflect.DeepEqual(sm, ref) {
					t.Fatalf("served projection differs: %v", rerr)
				}
			}
		}
	})
}

func FuzzDF57SigV4Canonical(f *testing.F) {
	f.Add("/bkt/a%2Fb/c d", "list-type=2&prefix=a%20b&x", " a\tb  c ")
	f.Fuzz(func(t *testing.T, path, query, value string) {
		got, gerr := sigv4CanonicalURI(path)
		want, werr := df57RefCanonicalURI(path)
		if got != want && werr == nil || df57ErrText(gerr) != df57ErrText(werr) {
			t.Fatalf("uri %q: %q %v vs %q %v", path, got, gerr, want, werr)
		}
		for _, ex := range []string{"", "X-Amz-Signature"} {
			got, gerr := sigv4CanonicalQueryExcluding(query, ex)
			want, werr := df57RefCanonicalQuery(query, ex)
			if got != want && werr == nil || df57ErrText(gerr) != df57ErrText(werr) {
				t.Fatalf("query %q: %q %v vs %q %v", query, got, gerr, want, werr)
			}
		}
		if g, w := string(appendCanonicalHeaderValue(nil, value)), collapseWhitespace(strings.TrimSpace(value)); g != w {
			t.Fatalf("value %q: %q vs %q", value, g, w)
		}
		if g, w := sigv4EncodeBytes([]byte(value)), df57RefEncodeBytes([]byte(value)); g != w {
			t.Fatalf("encode %q", value)
		}
	})
}

// df66CheckValidateOnly: decodeBinaryManifestCore with text false accepts and
// refuses exactly what the incumbent decoder does, with the same error text,
// and returns the same numeric fields, creation time and rows (DF66).
func df66CheckValidateOnly(data []byte) error {
	g, grows, e1 := decodeBinaryManifestCore(data, false, false)
	w, wrows, e0 := df57RefDecodeBinary(data, false)
	if df57ErrText(e1) != df57ErrText(e0) {
		return fmt.Errorf("validate-only: got %v, incumbent %v", e1, e0)
	}
	if e0 == nil && (!g.CreatedAt.Equal(w.CreatedAt) || g.CreatedAt.String() != w.CreatedAt.String() ||
		g.TotalLength != w.TotalLength || g.VerifiedIngest != w.VerifiedIngest || !bytes.Equal(grows, wrows) ||
		g.ManifestUUID != "" || g.ObjectSHA256 != "" || g.Metadata != nil || g.Chunks != nil) {
		return fmt.Errorf("validate-only: fields differ from the incumbent")
	}
	return nil
}
