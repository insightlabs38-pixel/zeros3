package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestDF20OnlineCompactionShardReadiness: online compaction removes the
// shard directories it empties. A later loose publication on the same open
// store must recreate them instead of trusting stale readiness bits (DF20
// lifecycle: the second optimize-and-place epoch failed with ENOENT).
func TestDF20OnlineCompactionShardReadiness(t *testing.T) {
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	first := []byte("df20 first loose chunk")
	_, err = s.PutObject("b", "first", first, "application/octet-stream", nil)
	mustOK(t, err)
	sum := sha256.Sum256(first)
	if _, err := os.Stat(s.chunkPath(sum)); err != nil {
		t.Fatalf("fixture did not write a loose chunk: %v", err)
	}
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	_, err = s.compactLive(rr.liveSet(), compactOptions{TargetBytes: 1 << 20, MinBytes: 1})
	mustOK(t, err)
	aa := filepath.Dir(filepath.Dir(s.chunkPath(sum)))
	if _, err := os.Stat(aa); !os.IsNotExist(err) {
		t.Fatalf("compaction kept %s (%v); the case needs the emptied shard removed", aa, err)
	}
	// A body whose single chunk shares the first-level shard of the compacted
	// chunk but not its second level: the parent is gone, the cache said ready.
	var second []byte
	for i := 0; ; i++ {
		second = fmt.Appendf(nil, "df20 second loose chunk %d", i)
		if s2 := sha256.Sum256(second); s2[0] == sum[0] && s2[1] != sum[1] {
			break
		}
	}
	_, err = s.PutObject("b", "second", second, "application/octet-stream", nil)
	mustOK(t, err)
	for key, want := range map[string][]byte{"first": first, "second": second} {
		_, man := repManifestOf(t, s, "b", key)
		if got := repReadAll(t, s, man, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			t.Fatalf("%s reads back differently", key)
		}
	}
	// A stale first-level bit with no compaction involved (the directory went
	// away behind the store): the second-level mkdir heals it.
	var third []byte
	var sum3 [32]byte
	for i := 0; ; i++ {
		third = fmt.Appendf(nil, "df20 third loose chunk %d", i)
		if sum3 = sha256.Sum256(third); !fileExists(filepath.Dir(filepath.Dir(s.chunkPath(sum3)))) {
			break
		}
	}
	s.shardAA[sum3[0]].Store(true)
	_, err = s.PutObject("b", "third", third, "application/octet-stream", nil)
	mustOK(t, err)
	if _, err := os.Stat(s.chunkPath(sum3)); err != nil {
		t.Fatalf("third chunk was not published loose: %v", err)
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
}

// TestDF20RepackMinBenefit: with MinBenefit a recompressing repack leaves a
// fully live pack whose only raw records are incompressible (legacy
// selection rewrites it on every pass) and still compresses a raw pack of
// compressible records. Every object stays exact and the store verifies.
func TestDF20RepackMinBenefit(t *testing.T) {
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off") // DF40: the fixture counts packs whose JSON manifest records compress
	g1CDCSpecific(t, "layout")                // DF39: asserts the physical placement of CDC chunks (packs, segments, tiers, dictionaries, descriptors, remote spans)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	text := func(tag string, n int) []byte {
		var b bytes.Buffer
		for i := 0; b.Len() < n; i++ {
			fmt.Fprintf(&b, "%s line %d: the quick brown fox %d jumps\n", tag, i, i*7919%1000)
		}
		return b.Bytes()[:n]
	}
	mixed := append(text("a", 2<<20), genRandomBytes(2020, 600<<10)...)
	_, err = s.PutObject("b", "mixed", mixed, "application/octet-stream", nil)
	mustOK(t, err)
	repack := func(minBenefit float64) RepackResult {
		t.Helper()
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		res, err := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, MinBenefit: minBenefit})
		mustOK(t, err)
		return res
	}
	if res := repack(0); res.PacksRewritten == 0 || res.CompressedRecords == 0 || res.RawRecords == 0 {
		t.Fatalf("first recompression should leave compressed and raw records: %+v", res)
	}
	if res := repack(0); res.PacksRewritten == 0 {
		t.Fatalf("legacy selection no longer rewrites the mixed pack: %+v", res)
	}
	// DF72: the pack's writer coded records, so its raw ones were tried and it is skipped unsampled.
	if res := repack(0.25); res.PacksRewritten != 0 || res.BytesWritten != 0 || res.BenefitSkipped != 1 || res.BenefitProbeBytes != 0 {
		t.Fatalf("min benefit rewrote an incompressible remainder: %+v", res)
	}
	fresh := text("b", 1<<20)
	_, err = s.PutObject("b", "fresh", fresh, "application/octet-stream", nil)
	mustOK(t, err)
	res := repack(0.25)
	if res.PacksRewritten == 0 || res.BenefitSkipped != 1 || res.CompressedRecords == 0 {
		t.Fatalf("min benefit should compress the raw packs and keep the mixed one: %+v", res)
	}
	for _, u := range res.Selected {
		if u.CompressedRecs != 0 {
			t.Fatalf("min benefit selected the recompressed pack %s", u.ID)
		}
	}
	for key, want := range map[string][]byte{"mixed": mixed, "fresh": fresh} {
		_, man := repManifestOf(t, s, "b", key)
		if got := repReadAll(t, s, man, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			t.Fatalf("%s reads back differently", key)
		}
	}
	vr, err := s.Verify(true)
	if err != nil || !vr.OK() {
		t.Fatalf("deep verify: %v %v", err, vr.Issues)
	}
}

// df20Client issues signed requests without calling t.Fatal off the test
// goroutine: errors come back to the caller.
type df20Client struct {
	t      *testing.T
	base   string
	signer testSigner
	http   *http.Client
}

func newDF20Client(t *testing.T, s *Store, conns int) (*df20Client, func()) {
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = conns + 2
	c := &df20Client{t: t, base: ts.URL, signer: signer, http: &http.Client{Transport: tr, Timeout: 10 * time.Minute}}
	return c, func() { tr.CloseIdleConnections(); ts.Close() }
}

func (c *df20Client) do(method, path string, body []byte) ([]byte, http.Header, error) {
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	signTestRequest(c.t, req, c.signer, req.URL.Path, req.URL.RawQuery, body, time.Now(), nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err == nil && resp.StatusCode/100 != 2 {
		err = fmt.Errorf("%s %s: status %d: %.200s", method, path, resp.StatusCode, data)
	}
	return data, resp.Header, err
}

// put stores body under key and checks the returned ETag (MD5 for a single
// part, the S3 multipart form otherwise).
func (c *df20Client) put(key string, body []byte, partSize int) error {
	if partSize > 0 && len(body) > partSize {
		var split []int
		for rest := len(body); rest > 0; rest -= partSize {
			split = append(split, min(rest, partSize))
		}
		return c.putParts(key, body, split)
	}
	_, h, err := c.do("PUT", "/b/"+key, body)
	if err == nil {
		if sum := md5.Sum(body); strings.Trim(h.Get("ETag"), `"`) != hex.EncodeToString(sum[:]) {
			err = fmt.Errorf("PUT %s: ETag %s", key, h.Get("ETag"))
		}
	}
	return err
}

// putParts uploads body as a multipart upload whose parts have the given
// sizes (the last part takes whatever remains).
func (c *df20Client) putParts(key string, body []byte, split []int) error {
	data, _, err := c.do("POST", "/b/"+key+"?uploads", nil)
	if err != nil {
		return err
	}
	var init initiateMultipartUploadResult
	if err := xml.Unmarshal(data, &init); err != nil {
		return err
	}
	var parts []completedPartXML
	var whole [][]byte
	for off, n := 0, 1; off < len(body); n++ {
		size := len(body) - off
		if n < len(split) {
			size = min(split[n-1], size)
		}
		part := body[off : off+size]
		off += size
		_, h, err := c.do("PUT", fmt.Sprintf("/b/%s?partNumber=%d&uploadId=%s", key, n, init.UploadId), part)
		if err != nil {
			return err
		}
		parts = append(parts, completedPartXML{PartNumber: n, ETag: h.Get("ETag")})
		whole = append(whole, part)
	}
	req, err := xml.Marshal(completeMultipartUploadXML{Part: parts})
	if err != nil {
		return err
	}
	data, _, err = c.do("POST", fmt.Sprintf("/b/%s?uploadId=%s", key, init.UploadId), req)
	if err == nil && !bytes.Contains(data, []byte(manualMultipartETag(whole))) {
		err = fmt.Errorf("complete %s: unexpected ETag in %.200s", key, data)
	}
	return err
}

// TestDF20MultipartPartReuse: a completion that reuses verified part chunk
// digests yields exactly the manifest a single PUT of the same bytes yields
// (chunk list and object SHA-256), for part splits that cut chunks anywhere,
// repeat content across parts, and end with a short part; it matches the
// completion without reuse, and the store verifies.
func TestDF20MultipartPartReuse(t *testing.T) {
	block := genRandomBytes(2001, 3<<20)
	body := slices.Concat(block, genRandomBytes(2002, 4<<20+12345), block[:1<<20], genRandomBytes(2003, 9<<20+777))
	splits := [][]int{
		{5 << 20, 5<<20 + 1, 5<<20 + 999},
		{6<<20 + 4321, 7 << 20},
		{len(body)}, // one part
	}
	for _, reuse := range []bool{true, false} {
		old := ingestAblate.noPartReuse
		ingestAblate.noPartReuse = !reuse
		s, err := OpenStore(t.TempDir())
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		c, stop := newDF20Client(t, s, 1)
		_, err = s.PutObject("b", "single", body, "application/octet-stream", nil)
		mustOK(t, err)
		_, want := repManifestOf(t, s, "b", "single")
		for i, split := range splits {
			key := fmt.Sprintf("mp%d", i)
			mustOK(t, c.putParts(key, body, split))
			_, got := repManifestOf(t, s, "b", key)
			if got.ObjectSHA256 != want.ObjectSHA256 || !slices.Equal(got.Chunks, want.Chunks) {
				t.Fatalf("reuse=%v split %v: completed manifest differs from the single PUT (%d vs %d chunks)", reuse, split, len(got.Chunks), len(want.Chunks))
			}
			if data := repReadAll(t, s, got, byteRange{0, int64(len(body)) - 1}); !bytes.Equal(data, body) {
				t.Fatalf("reuse=%v split %v: completed object reads back differently", reuse, split)
			}
		}
		res, err := s.Verify(true)
		if err != nil || !res.OK() {
			t.Fatalf("deep verify: %v %v", err, res.Issues)
		}
		stop()
		s.Close()
		ingestAblate.noPartReuse = old
	}
}

// TestDF20MultipartSpans: the cursor names exactly the spans that coincide
// with a part chunk, across part boundaries and empty parts.
func TestDF20MultipartSpans(t *testing.T) {
	ref := func(i, n int) chunkRef {
		s := sha256.Sum256([]byte{byte(i)})
		return chunkRef{SHA256: hex.EncodeToString(s[:]), Length: int64(n)}
	}
	parts := []*multipartPart{
		{chunks: []chunkRef{ref(1, 10), ref(2, 20)}},
		{},
		{chunks: []chunkRef{ref(3, 5), ref(4, 7)}},
	}
	m := &multipartSpans{parts: parts}
	for _, q := range []struct {
		off, n int64
		want   int // part chunk id, 0: none
	}{{0, 10, 1}, {10, 15, 0}, {25, 10, 0}, {35, 7, 4}, {42, 1, 0}} {
		sum, ok := m.known(q.off, q.n)
		if want := sha256.Sum256([]byte{byte(q.want)}); ok != (q.want != 0) || ok && sum != want {
			t.Fatalf("known(%d, %d) = %x, %v; want chunk %d", q.off, q.n, sum[:4], ok, q.want)
		}
	}
}
