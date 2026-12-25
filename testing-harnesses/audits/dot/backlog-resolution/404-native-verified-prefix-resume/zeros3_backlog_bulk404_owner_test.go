package main

// Exact owner TestBulk functions extracted for the isolated focused build.
import (
"sync/atomic"
"encoding/binary"
"bytes"
"context"
"errors"
"path/filepath"
"fmt"
"encoding/hex"
"net/http"
"net/http/httptest"
"net/http/httputil"
"io"
"testing/iotest"
"encoding/json"
"os"
"reflect"
"crypto/sha256"
"strconv"
"strings"
"sync"
"testing"
"time"
"net/url"
)

func TestBulkFraming_RejectsMalformedFrames(t *testing.T) {
	c1, c2 := genRandomBytes(1, 1000), genRandomBytes(2, 2000)
	good := bulkTestFrame(c1, c2)
	edit := func(f func(b []byte)) []byte {
		b := append([]byte(nil), good...)
		f(b)
		return b
	}
	header := func(count uint32, total uint64) []byte {
		b := appendBulkHeader(nil, bulkKindData, 0, 0)
		binary.BigEndian.PutUint32(b[8:], count)
		binary.BigEndian.PutUint64(b[12:], total)
		return b
	}
	sum1 := sha256.Sum256(c1)
	contradictory := appendBulkHeader(nil, bulkKindData, 2, 2000)
	contradictory = append(append(appendBulkDesc(contradictory, sum1, 1000), c1...), appendBulkDesc(nil, sum1, 999)...)
	recLen := bulkHeaderLen + 32 // offset of the first record's length field
	flipped := edit(func(b []byte) { b[bulkHeaderLen+bulkDescLen+10] ^= 1 })

	cases := []struct {
		name  string
		frame []byte
		want  error
	}{
		{"wrong magic", edit(func(b []byte) { b[0] = 'X' }), errBulkFraming},
		{"unsupported version", edit(func(b []byte) { b[4] = 3 }), errBulkFraming},
		{"unsupported message type", edit(func(b []byte) { b[5] = 9 }), errBulkFraming},
		{"wrong message type for the endpoint", edit(func(b []byte) { b[5] = bulkKindFetch }), errBulkFraming},
		{"nonzero reserved", edit(func(b []byte) { b[6] = 1 }), errBulkFraming},
		{"zero count", header(0, 0), errBulkFraming},
		{"empty frame", header(0, 5), errBulkFraming},
		{"oversized count", header(maxBulkRecords+1, maxBulkRecords+1), errBulkTooLarge},
		{"huge count is refused before allocation", header(0xffffffff, 1<<40), errBulkTooLarge},
		{"count larger than body", edit(func(b []byte) { binary.BigEndian.PutUint32(b[8:], 3) }), errBulkFraming},
		{"count smaller than body", edit(func(b []byte) { binary.BigEndian.PutUint32(b[8:], 1) }), errBulkFraming},
		{"zero chunk length", edit(func(b []byte) { binary.BigEndian.PutUint32(b[recLen:], 0) }), errBulkFraming},
		{"length above the CDC maximum", edit(func(b []byte) { binary.BigEndian.PutUint32(b[recLen:], maxSyncChunkBytes+1) }), errBulkFraming},
		{"cumulative bytes above the batch maximum", header(300, 300*maxSyncChunkBytes), errBulkTooLarge},
		{"total below the record count", header(2, 1), errBulkFraming},
		{"total above what the records can hold", header(2, 2*maxSyncChunkBytes+1), errBulkFraming},
		{"declared total smaller than the records", edit(func(b []byte) { binary.BigEndian.PutUint64(b[12:], 2999) }), errBulkFraming},
		{"declared total larger than the records", edit(func(b []byte) { binary.BigEndian.PutUint64(b[12:], 3001) }), errBulkFraming},
		{"truncated header", good[:bulkHeaderLen-1], errBulkFraming},
		{"truncated descriptor", good[:bulkHeaderLen+10], errBulkFraming},
		{"truncated payload", good[:bulkHeaderLen+bulkDescLen+500], errBulkFraming},
		{"payload longer than declared", edit(func(b []byte) { binary.BigEndian.PutUint32(b[recLen:], 999) }), errBulkDigest},
		{"payload shorter than declared", edit(func(b []byte) { binary.BigEndian.PutUint32(b[recLen:], 1001) }), errBulkDigest},
		{"trailing garbage", append(append([]byte(nil), good...), 0), errBulkFraming},
		{"payload does not match its digest", flipped, errBulkDigest},
		{"duplicate descriptors", bulkTestFrame(c1, c1), errBulkFraming},
		{"same digest with contradictory lengths", contradictory, errBulkFraming},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := parseBulkTestFrame(c.frame, bulkKindData, bulkBatchLimits); !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
		})
	}
	if n, err := parseBulkTestFrame(good, bulkKindData, bulkBatchLimits); err != nil || n != 2 {
		t.Fatalf("valid frame: n=%d err=%v", n, err)
	}
}

func TestBulkFraming_BoundaryBatchesParse(t *testing.T) {
	tiny := make([][]byte, maxBulkRecords)
	for i := range tiny {
		tiny[i] = binary.BigEndian.AppendUint32([]byte("tiny-"), uint32(i))
	}
	if n, err := parseBulkTestFrame(bulkTestFrame(tiny...), bulkKindData, bulkBatchLimits); err != nil || n != maxBulkRecords {
		t.Fatalf("max-count batch: n=%d err=%v", n, err)
	}
	// An exactly-at-the-limit byte total passes; one more chunk does not.
	full := make([][]byte, maxBulkBytes/maxSyncChunkBytes)
	for i := range full {
		full[i] = genRandomBytes(int64(100+i), maxSyncChunkBytes)
	}
	if n, err := parseBulkTestFrame(bulkTestFrame(full...), bulkKindData, bulkBatchLimits); err != nil || n != len(full) {
		t.Fatalf("max-bytes batch: n=%d err=%v", n, err)
	}
	over := appendBulkHeader(nil, bulkKindData, len(full)+1, int64(len(full)+1)*maxSyncChunkBytes)
	if _, err := parseBulkTestFrame(over, bulkKindData, bulkBatchLimits); !errors.Is(err, errBulkTooLarge) {
		t.Fatalf("over-limit batch: %v", err)
	}
	// Negotiate alone tolerates a repeated descriptor, never a contradictory one.
	d := bulkTestDesc(tiny[0])
	sum, _, _ := normalizedSyncDigest(d.SHA256, d.Length)
	neg := appendBulkHeader(nil, bulkKindNegotiate, 2, 2*d.Length)
	neg = appendBulkDesc(appendBulkDesc(neg, sum, int(d.Length)), sum, int(d.Length))
	if n, err := parseBulkTestFrame(neg, bulkKindNegotiate, bulkNegotiateLimits); err != nil || n != 2 {
		t.Fatalf("duplicate negotiate descriptors: n=%d err=%v", n, err)
	}
}

func TestBulkDiscovery_AdvertisedAdditivelyAndWithdrawable(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	d, err := discoverZeroS3Sync(n.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Protocol != zeros3SyncProtocolVersion {
		t.Fatalf("overall sync protocol = %d, want it to stay %d", d.Protocol, zeros3SyncProtocolVersion)
	}
	caps, ok := bulkCapsOf(d)
	if !ok || caps.maxRecords != maxBulkRecords || caps.maxBytes != maxBulkBytes {
		t.Fatalf("bulk capability = %+v %v", caps, ok)
	}

	// A client that predates the extension decodes the same response strictly.
	resp, body, err := n.cfg.signAndDo(context.Background(), http.MethodGet, zeros3SyncInfoPath, nil, nil)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("info: %v", err)
	}
	var old struct {
		Protocol          int    `json:"protocol"`
		CDC               string `json:"cdc"`
		Hash              string `json:"hash"`
		DeltaSync         bool   `json:"delta_sync"`
		MaxHashesPerBatch int    `json:"max_hashes_per_batch"`
		MaxBatchBytes     int64  `json:"max_batch_bytes"`
		MaxChunkBytes     int    `json:"max_chunk_bytes"`
	}
	if err := json.Unmarshal(body, &old); err != nil || old.Protocol != 1 || old.MaxChunkBytes != maxSyncChunkBytes {
		t.Fatalf("legacy decode: %v %+v", err, old)
	}

	n = newBulkTestNode(t, fx.srv, fx.creds, fx.region, "b", bulkOnlyIf(false, nil))
	d, err = discoverZeroS3Sync(n.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bulkCapsOf(d); ok || d.BulkProtocol != 0 {
		t.Fatalf("withdrawn bulk capability still advertised: %+v", d)
	}
	if st, _ := rawBulkPost(t, n.cfg, zeros3BulkNegotiatePath, bulkTestFrame([]byte("x"))); st != http.StatusNotFound {
		t.Fatalf("v2 endpoint on a server without bulk: status %d, want 404", st)
	}
	for _, c := range []syncDiscoveryResponse{
		{BulkProtocol: 3, MaxBulkChunks: 10, MaxBulkBytes: 1 << 20},
		{BulkProtocol: 2, MaxBulkChunks: 0, MaxBulkBytes: 1 << 20},
		{BulkProtocol: 2, MaxBulkChunks: 10, MaxBulkBytes: 100},
	} {
		if _, ok := bulkCapsOf(c); ok {
			t.Fatalf("capability %+v must not enable bulk", c)
		}
	}
	if caps, ok := bulkCapsOf(syncDiscoveryResponse{BulkProtocol: 2, MaxBulkChunks: 1 << 30, MaxBulkBytes: 1 << 40}); !ok || caps.maxRecords != maxBulkRecords || caps.maxBytes != maxBulkBytes {
		t.Fatalf("advertised limits must be clamped to this build's: %+v", caps)
	}
}

func TestBulkNegotiate_MatchesV1ForEveryPhysicalState(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	d2, err := discoverZeroS3Sync(n.cfg)
	if err != nil {
		t.Fatal(err)
	}
	d1 := syncDiscoveryResponse{MaxHashesPerBatch: maxSyncBatchDescriptors}
	var absent []syncChunkDescriptor
	for i := 0; i < 20; i++ {
		absent = append(absent, bulkTestDesc(genRandomBytes(int64(8000+i), 1000+i*977)))
	}
	all := fx.all()
	var mixed []syncChunkDescriptor
	for i := 0; i < len(all) || i < len(absent); i++ {
		if i < len(all) {
			mixed = append(mixed, all[i])
		}
		if i < len(absent) {
			mixed = append(mixed, absent[i])
		}
	}
	dups := append(append(append([]syncChunkDescriptor{}, mixed...), mixed...), all[0], absent[0])
	cases := map[string][]syncChunkDescriptor{
		"all present":    all,
		"all missing":    absent,
		"mixed":          mixed,
		"duplicates":     dups,
		"packed raw":     fx.classes["packed-raw"],
		"packed deflate": fx.classes["packed-deflate"],
		"loose":          fx.classes["loose"],
	}
	for name, descs := range cases {
		t.Run(name, func(t *testing.T) {
			m1, err := negotiateSyncMissing(n.cfg, d1, descs)
			if err != nil {
				t.Fatal(err)
			}
			m2, err := negotiateSyncMissing(n.cfg, d2, descs)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(m1, m2) {
				t.Fatalf("v1 missing %d, v2 missing %d", len(m1), len(m2))
			}
		})
	}

	// Order: the v2 response lists the missing set in first-seen request order.
	req, err := encodeBulkDescriptors(bulkKindNegotiate, dups)
	if err != nil {
		t.Fatal(err)
	}
	st, body := rawBulkPost(t, n.cfg, zeros3BulkNegotiatePath, req)
	if st != http.StatusOK {
		t.Fatalf("status %d: %s", st, body)
	}
	br, err := newBulkReader(bytes.NewReader(body), bulkKindMissing, bulkLimits{maxRecords: maxBulkRecords, allowEmpty: true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for {
		rec, err := br.next(nil)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, hex.EncodeToString(rec.sum[:]))
	}
	var want []string
	for _, a := range mixed {
		for _, b := range absent {
			if a == b {
				want = append(want, a.SHA256)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("v2 missing order = %v, want %v", got, want)
	}
}

func TestBulkNegotiate_SplitsLargeSetsAndStaysReadOnly(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	d, _ := discoverZeroS3Sync(n.cfg)
	var descs []syncChunkDescriptor
	for i := 0; i < 2*maxBulkRecords+10; i++ {
		descs = append(descs, bulkTestDesc(binary.BigEndian.AppendUint64([]byte("negotiate-"), uint64(i))))
	}
	before := packTestStats(t, fx.store).LooseChunkCount
	missing, err := negotiateSyncMissing(n.cfg, d, descs)
	if err != nil || len(missing) != len(descs) {
		t.Fatalf("missing %d of %d: %v", len(missing), len(descs), err)
	}
	if got := n.cnt.n(bulkNegKey); got != 3 {
		t.Fatalf("negotiate requests = %d, want 3 (v1 would need %d)", got, (len(descs)+maxSyncBatchDescriptors-1)/maxSyncBatchDescriptors)
	}
	if packTestStats(t, fx.store).LooseChunkCount != before {
		t.Fatal("negotiation wrote to the store")
	}
}

func TestBulkFetch_SendsOnlyLogicalBytesFromAnyRepresentation(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	var want []syncChunkDescriptor
	want = append(want, fx.classes["loose"][:3]...)
	want = append(want, fx.classes["packed-deflate"][:3]...)
	want = append(want, fx.classes["packed-raw"][:3]...)
	want = append(want, fx.classes["packed-deflate"][3:6]...)
	var frame bytes.Buffer
	got := map[int][]byte{}
	err := fetchBulkChunks(context.Background(), n.cfg, want, func(i int, data []byte) error {
		got[i] = append([]byte(nil), data...)
		return nil
	}, &frame)
	if err != nil {
		t.Fatal(err)
	}
	var logical int64
	for i, d := range want {
		if !bytes.Equal(got[i], fx.chunks[d.SHA256]) {
			t.Fatalf("chunk %d differs from its logical bytes", i)
		}
		logical += d.Length
	}
	// Exact frame: header + descriptors + logical payloads, no codec or
	// stored-length leakage even though DEFLATE chunks are in the batch.
	if int64(frame.Len()) != bulkFrameSize(bulkKindData, want) || int64(frame.Len()) != int64(bulkHeaderLen+bulkDescLen*len(want))+logical {
		t.Fatalf("frame is %d bytes for %d logical", frame.Len(), logical)
	}
	// Body EOF can precede the server wrapper's final counter update. Close
	// joins outstanding handlers before inspecting their completed bookkeeping.
	n.ts.Close()
	if n.cnt.n(bulkFetchKey) != 1 {
		t.Fatalf("fetch requests = %d", n.cnt.n(bulkFetchKey))
	}
	if n.cnt.respBytes(bulkFetchKey) != int64(frame.Len()) {
		t.Fatalf("wire bytes %d != frame %d", n.cnt.respBytes(bulkFetchKey), frame.Len())
	}
}

func TestBulkFetch_ServerSideFailures(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	type tc struct {
		name   string
		setup  func(t *testing.T, fx *bulkTestFixture) (req []syncChunkDescriptor)
		status int // non-zero: whole request refused before any payload
		prefix int // otherwise: verified chunks delivered before the failure
	}
	loose := func(fx *bulkTestFixture, i int) syncChunkDescriptor { return fx.classes["loose"][i] }
	raw := func(fx *bulkTestFixture, i int) syncChunkDescriptor { return fx.classes["packed-raw"][i] }
	cases := []tc{
		{"missing chunk", func(t *testing.T, fx *bulkTestFixture) []syncChunkDescriptor {
			return []syncChunkDescriptor{loose(fx, 0), bulkTestDesc([]byte("not in this store"))}
		}, http.StatusNotFound, 0},
		{"wrong declared length", func(t *testing.T, fx *bulkTestFixture) []syncChunkDescriptor {
			d := loose(fx, 0)
			d.Length--
			return []syncChunkDescriptor{d}
		}, http.StatusConflict, 0},
		{"corrupt first chunk is refused before the status line", func(t *testing.T, fx *bulkTestFixture) []syncChunkDescriptor {
			flipLooseChunkByte(t, fx.store, loose(fx, 0).SHA256)
			return []syncChunkDescriptor{loose(fx, 0), loose(fx, 1)}
		}, http.StatusNotFound, 0},
		{"corrupt loose chunk after valid frames", func(t *testing.T, fx *bulkTestFixture) []syncChunkDescriptor {
			flipLooseChunkByte(t, fx.store, loose(fx, 2).SHA256)
			return []syncChunkDescriptor{loose(fx, 0), loose(fx, 1), loose(fx, 2), loose(fx, 3)}
		}, 0, 2},
		{"corrupt packed chunk after valid frames", func(t *testing.T, fx *bulkTestFixture) []syncChunkDescriptor {
			corruptPackedChunk(t, fx.store, raw(fx, 1).SHA256)
			return []syncChunkDescriptor{loose(fx, 0), raw(fx, 0), raw(fx, 1), raw(fx, 2)}
		}, 0, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fx := newBulkTestFixture(t)
			n := fx.node(t)
			req := c.setup(t, fx)
			var delivered int
			err := fetchBulkChunks(context.Background(), n.cfg, req, func(i int, data []byte) error {
				if bulkTestDesc(data) != req[i] {
					t.Fatalf("delivered chunk %d does not hash to its digest", i)
				}
				delivered++
				return nil
			}, nil)
			if err == nil {
				t.Fatal("fetch of a damaged batch succeeded")
			}
			if c.status != 0 && !strings.Contains(err.Error(), fmt.Sprintf("status %d", c.status)) {
				t.Fatalf("err = %v, want status %d", err, c.status)
			}
			if c.status == 0 && !errors.Is(err, errBulkFraming) {
				t.Fatalf("err = %v, want an incomplete-frame error", err)
			}
			if delivered != c.prefix {
				t.Fatalf("delivered %d verified chunks, want %d", delivered, c.prefix)
			}
		})
	}

	t.Run("a valid alternate copy is served", func(t *testing.T) {
		fx := newBulkTestFixture(t)
		n := fx.node(t)
		packed := fx.classes["packed-raw"][0]
		corruptPackedChunk(t, fx.store, packed.SHA256)
		sum, _ := decodeHexSHA256(packed.SHA256)
		if err := os.MkdirAll(filepath.Dir(fx.store.chunkPath(sum)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fx.store.chunkPath(sum), fx.chunks[packed.SHA256], 0o644); err != nil {
			t.Fatal(err)
		}
		if err := fetchBulkChunks(context.Background(), n.cfg, []syncChunkDescriptor{packed}, nil, nil); err != nil {
			t.Fatalf("fetch with a good loose fallback: %v", err)
		}
	})

	t.Run("duplicate request is refused", func(t *testing.T) {
		fx := newBulkTestFixture(t)
		d := fx.classes["loose"][0]
		req, _ := encodeBulkDescriptors(bulkKindFetch, []syncChunkDescriptor{d, d})
		if st, _ := rawBulkPost(t, fx.node(t).cfg, zeros3BulkFetchPath, req); st != http.StatusBadRequest {
			t.Fatalf("status %d", st)
		}
	})
}

func TestBulkFetch_ClientRejectsDishonestResponses(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	want := fx.classes["loose"][:4]
	var good bytes.Buffer
	if err := fetchBulkChunks(context.Background(), n.cfg, want, nil, &good); err != nil {
		t.Fatal(err)
	}
	frame := good.Bytes()
	recSize := func(i int) int { return bulkDescLen + int(want[i].Length) }
	swapped := append([]byte(nil), frame[:bulkHeaderLen]...)
	for _, i := range []int{1, 0, 2, 3} {
		off := bulkHeaderLen
		for j := 0; j < i; j++ {
			off += recSize(j)
		}
		swapped = append(swapped, frame[off:off+recSize(i)]...)
	}
	flipped := append([]byte(nil), frame...)
	flipped[len(flipped)-5] ^= 1
	extra := append(append([]byte(nil), frame...), 0)
	fewer := bulkTestFrame(fx.chunks[want[0].SHA256], fx.chunks[want[1].SHA256])
	cases := []struct {
		name  string
		body  []byte
		valid int // verified chunks that legitimately precede the failure
	}{
		{"records reordered", swapped, 0},
		{"truncated frame", frame[:len(frame)-10], 3},
		{"payload altered", flipped, 3},
		{"bytes after the frame", extra, 4},
		{"fewer chunks than requested", fewer, 0},
		{"no body", nil, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", strconv.Itoa(len(c.body)))
				_, _ = w.Write(c.body)
			}))
			defer fake.Close()
			cfg := n.cfg
			cfg.Endpoint, cfg.HTTPClient = fake.URL, fake.Client()
			delivered := 0
			err := fetchBulkChunks(context.Background(), cfg, want, func(i int, data []byte) error {
				delivered++
				return nil
			}, nil)
			if err == nil {
				t.Fatal("dishonest response accepted")
			}
			if delivered > c.valid {
				t.Fatalf("delivered %d chunks before detecting the fault, at most %d are valid", delivered, c.valid)
			}
		})
	}
}

func TestBulkUpload_PublishesThroughCASAndIsIdempotent(t *testing.T) {
	n := bulkTestUploadServer(t, nil)
	var chunks [][]byte
	for i := 0; i < 200; i++ {
		chunks = append(chunks, genRandomBytes(int64(500+i), 1+(i*7919)%maxSyncChunkBytes))
	}
	frame := bulkTestFrame(chunks...)
	for pass := 0; pass < 2; pass++ { // the retry is a no-op
		if err := uploadBulkFrame(context.Background(), n.cfg, frame); err != nil {
			t.Fatalf("pass %d: %v", pass, err)
		}
	}
	for _, c := range chunks {
		if !n.has(bulkTestDesc(c)) {
			t.Fatal("uploaded chunk missing")
		}
	}
	if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(chunks[0])); err != nil {
		t.Fatalf("single chunk: %v", err)
	}
	if res, err := n.srv.store.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res)
	}

	tiny := make([][]byte, maxBulkRecords)
	for i := range tiny {
		tiny[i] = binary.BigEndian.AppendUint32([]byte("t"), uint32(i))
	}
	if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(tiny...)); err != nil {
		t.Fatalf("max-count batch: %v", err)
	}
	over := appendBulkHeader(nil, bulkKindData, maxBulkRecords+1, maxBulkRecords+1)
	if st, _ := rawBulkPost(t, n.cfg, zeros3BulkUploadPath, over); st != http.StatusBadRequest {
		t.Fatalf("over-count header: status %d", st)
	}
	over = appendBulkHeader(nil, bulkKindData, maxBulkBytes/maxSyncChunkBytes+1, int64(maxBulkBytes/maxSyncChunkBytes+1)*maxSyncChunkBytes)
	if st, _ := rawBulkPost(t, n.cfg, zeros3BulkUploadPath, over); st != http.StatusBadRequest {
		t.Fatalf("over-bytes header: status %d", st)
	}
}

func TestBulkUpload_NearByteLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("writes a 64 MiB batch")
	}
	n := bulkTestUploadServer(t, nil)
	full := make([][]byte, maxBulkBytes/maxSyncChunkBytes)
	for i := range full {
		full[i] = genRandomBytes(int64(9000+i), maxSyncChunkBytes)
	}
	if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(full...)); err != nil {
		t.Fatalf("batch at the byte limit: %v", err)
	}
	if !n.has(bulkTestDesc(full[len(full)-1])) {
		t.Fatal("last chunk missing")
	}
}

func TestBulkUpload_PresentAndPackedChunksAreNoOps(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	n := fx.node(t)
	var chunks [][]byte
	for _, d := range append(append([]syncChunkDescriptor{}, fx.classes["packed-deflate"][:2]...), fx.classes["loose"][:2]...) {
		chunks = append(chunks, fx.chunks[d.SHA256])
	}
	before := packTestStats(t, fx.store)
	if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(chunks...)); err != nil {
		t.Fatal(err)
	}
	if after := packTestStats(t, fx.store); after.LooseChunkCount != before.LooseChunkCount {
		t.Fatalf("re-uploading present chunks created %d loose files", after.LooseChunkCount-before.LooseChunkCount)
	}
}

func TestBulkUpload_FailuresPublishNoPartialBatchAndNeverCommit(t *testing.T) {
	good := [][]byte{genRandomBytes(11, 3000), genRandomBytes(12, 4000), genRandomBytes(13, 5000), genRandomBytes(14, 6000)}
	badDigest := bulkTestFrame(good...)
	badDigest[bulkHeaderLen+2*bulkDescLen+3000+4000+7] ^= 1 // inside the third payload
	badLength := bulkTestFrame(good...)
	binary.BigEndian.PutUint32(badLength[bulkHeaderLen+32:], 2999)
	dup := bulkTestFrame(good[0], good[1])
	dup = append(dup, dup[bulkHeaderLen:bulkHeaderLen+bulkDescLen+3000]...)
	binary.BigEndian.PutUint32(dup[8:], 3)
	binary.BigEndian.PutUint64(dup[12:], 3000+4000+3000)
	laterTruncated := bulkTestFrame(good...)
	laterTruncated = laterTruncated[:bulkHeaderLen+2*bulkDescLen+3000+4000+20]
	cases := []struct {
		name    string
		frame   []byte
		persist int // leading good chunks that were already published
	}{
		// A partial batch is published only after the whole request
		// verifies, so these small frames leave nothing behind.
		{"digest mismatch in a later record", badDigest, 0},
		{"declared length disagrees with payload", badLength, 0},
		{"duplicate record", dup, 0},
		{"malformed later record", laterTruncated, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := bulkTestUploadServer(t, nil)
			if st, _ := rawBulkPost(t, n.cfg, zeros3BulkUploadPath, c.frame); st != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", st)
			}
			for i, g := range good {
				if got := n.has(bulkTestDesc(g)); got != (i < c.persist) {
					t.Fatalf("chunk %d present=%v, want %v", i, got, i < c.persist)
				}
			}
			if _, err := n.srv.store.lookupObject("b", "x"); err == nil {
				t.Fatal("a failed upload must not create objects")
			}
			// A corrected retry succeeds and the store verifies.
			if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(good...)); err != nil {
				t.Fatalf("retry: %v", err)
			}
			if res, err := n.srv.store.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}

	t.Run("request payload hash mismatch is not acknowledged", func(t *testing.T) {
		n := bulkTestUploadServer(t, nil)
		frame := bulkTestFrame(good...)
		req, _ := http.NewRequest(http.MethodPost, n.ts.URL+zeros3BulkUploadPath, bytes.NewReader(frame))
		wrong := sha256.Sum256([]byte("a different body"))
		if err := signSigV4Request(req, n.creds, n.cfg.Region, hex.EncodeToString(wrong[:]), time.Now()); err != nil {
			t.Fatal(err)
		}
		resp, err := n.ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status %d, want 403 XAmzContentSHA256Mismatch", resp.StatusCode)
		}
		if _, err := n.srv.store.lookupObject("b", "x"); err == nil {
			t.Fatal("unexpected object")
		}
	})

	t.Run("interrupted body", func(t *testing.T) {
		cut := bulkHeaderLen + bulkDescLen + 3000 + bulkDescLen + 1000
		n := bulkTestUploadServer(t, func(h http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				r.Body = io.NopCloser(io.MultiReader(io.LimitReader(r.Body, int64(cut)), iotest.ErrReader(io.ErrUnexpectedEOF)))
				h.ServeHTTP(w, r)
			})
		})
		if err := uploadBulkFrame(context.Background(), n.cfg, bulkTestFrame(good...)); err == nil {
			t.Fatal("interrupted upload was acknowledged")
		}
		if n.has(bulkTestDesc(good[0])) || n.has(bulkTestDesc(good[1])) {
			t.Fatal("an interrupted request's partial batch must not be published")
		}
	})
}

func TestBulkPlanner_BoundsBothAxesAndKeepsOrder(t *testing.T) {
	mk := func(n int, length int64) []syncChunkDescriptor {
		out := make([]syncChunkDescriptor, n)
		for i := range out {
			out[i] = syncChunkDescriptor{SHA256: fmt.Sprintf("%064x", i), Length: length}
		}
		return out
	}
	pol := bulkPolicy{maxRecords: 100, targetBytes: 1 << 20}
	for _, c := range []struct {
		name   string
		descs  []syncChunkDescriptor
		batchN int
	}{
		{"thousands of tiny chunks are bounded by count", mk(5000, 100), 50},
		{"few large chunks are bounded by bytes", mk(40, maxSyncChunkBytes), 10},
		{"empty", nil, 0},
		{"single oversized chunk stands alone", mk(1, 2<<20), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			batches := planBulkBatches(c.descs, pol)
			if len(batches) != c.batchN {
				t.Fatalf("%d batches, want %d", len(batches), c.batchN)
			}
			var flat []syncChunkDescriptor
			for _, b := range batches {
				if len(b) > pol.maxRecords || (len(b) > 1 && bulkDescriptorBytes(b) > pol.targetBytes) {
					t.Fatalf("batch of %d chunks / %d bytes exceeds the policy", len(b), bulkDescriptorBytes(b))
				}
				flat = append(flat, b...)
			}
			if !reflect.DeepEqual(flat, c.descs) && len(c.descs) > 0 {
				t.Fatal("batches do not concatenate back to the input order")
			}
		})
	}
	a, b := bulkCaps{maxRecords: 64, maxBytes: 4 << 20}, bulkCaps{maxRecords: 4096, maxBytes: maxBulkBytes}
	if p := bulkPolicyFor(a, b); p.maxRecords != 64 || p.targetBytes != 4<<20 {
		t.Fatalf("policy must honor the tighter endpoint: %+v", p)
	}
}

func TestBulkBudget_BoundsConcurrentBytesRegardlessOfWorkers(t *testing.T) {
	b := newByteBudget(10)
	var cur, peak int64
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := b.acquire(context.Background(), 4)
			if err != nil {
				t.Error(err)
				return
			}
			c := atomic.AddInt64(&cur, 4)
			for p := atomic.LoadInt64(&peak); c > p && !atomic.CompareAndSwapInt64(&peak, p, c); p = atomic.LoadInt64(&peak) {
			}
			time.Sleep(time.Millisecond)
			atomic.AddInt64(&cur, -4)
			release()
		}()
	}
	wg.Wait()
	if peak > 10 {
		t.Fatalf("peak in-flight %d exceeds the budget 10", peak)
	}
	release, err := b.acquire(context.Background(), 1000) // oversized batches still run, alone
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := b.acquire(ctx, 1); err == nil {
		t.Fatal("acquire beyond the budget should block until its context ends")
	}
	release()
}

func TestBulkSync_UsesBulkAndMatchesV1Stats(t *testing.T) {
	data := genRandomBytes(7100, 6_000_000)
	path := writeSyncTempFile(t, t.TempDir(), "f.bin", data)
	run := func(bulk bool) (syncStats, *bulkTestNode) {
		_, srv, creds, region := newSyncTestServer(t)
		n := newBulkTestNode(t, srv, creds, region, "b", bulkOnlyIf(bulk, nil))
		createSyncTestBucket(t, n.ts, creds, region, "b")
		n.cfg.LocalPath, n.cfg.Key = path, "f"
		stats, err := syncFile(n.cfg)
		if err != nil {
			t.Fatalf("bulk=%v: %v", bulk, err)
		}
		_, got, err := srv.store.GetObject("b", "f")
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("bulk=%v: object differs (%v)", bulk, err)
		}
		return stats, n
	}
	v1Stats, v1 := run(false)
	v2Stats, v2 := run(true)
	if v1Stats != v2Stats {
		t.Fatalf("stats differ:\n v1 %+v\n v2 %+v", v1Stats, v2Stats)
	}
	if v2.cnt.n("v1 PUT chunk") != 0 || v2.cnt.n(bulkUploadKey) != 1 || v2.cnt.n(bulkNegKey) != 1 {
		t.Fatalf("bulk sync requests: %+v", v2.cnt.reqs)
	}
	if v1.cnt.n("v1 PUT chunk") != v1Stats.UniqueChunksUploaded || v1.cnt.n(bulkUploadKey) != 0 {
		t.Fatalf("v1 sync requests: %+v", v1.cnt.reqs)
	}

	// A rerun finds everything present and uploads nothing; an edit moves only its chunks.
	stats, err := syncFile(v2.cfg)
	if err != nil || stats.UploadedBytes != 0 || v2.cnt.n(bulkUploadKey) != 1 {
		t.Fatalf("rerun: %+v %v %+v", stats, err, v2.cnt.reqs)
	}
	data[3_000_000] ^= 0xff
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	stats, err = syncFile(v2.cfg)
	if err != nil || stats.UploadedBytes == 0 || stats.UploadedBytes > 4*cdcMaxChunkSize || v2.cnt.n(bulkUploadKey) != 2 {
		t.Fatalf("edit: %+v %v %+v", stats, err, v2.cnt.reqs)
	}
}

func TestBulkSync_ChunkChangedAfterScanIsNeverSent(t *testing.T) {
	data := genRandomBytes(7200, 2_000_000)
	path := writeSyncTempFile(t, t.TempDir(), "f.bin", data)
	n := bulkTestUploadServer(t, nil)
	chunks, total, err := scanLocalFileForSync(path)
	if err != nil {
		t.Fatal(err)
	}
	plan := buildSyncPlan(chunks, total)
	mutated := append([]byte(nil), data...)
	mutated[len(mutated)/2] ^= 0xff // same size, different bytes
	if err := os.WriteFile(path, mutated, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := n.cfg
	cfg.LocalPath = path
	missing := map[string]bool{}
	for _, d := range plan.unique {
		missing[d.SHA256] = true
	}
	_, err = uploadMissingSyncChunksBulk(cfg, bulkPolicyFor(bulkCaps{maxRecords: maxBulkRecords, maxBytes: maxBulkBytes}), plan, missing)
	if !errors.Is(err, errSyncLocalMutation) {
		t.Fatalf("err = %v, want errSyncLocalMutation", err)
	}
	if n.cnt.n(bulkUploadKey) != 0 {
		t.Fatalf("a batch containing a changed chunk was transmitted: %+v", n.cnt.reqs)
	}
	for _, d := range plan.unique {
		if n.has(d) {
			t.Fatal("chunk published from a batch that failed local re-verification")
		}
	}
}

func TestBulkReplicate_NewToNewUsesBulkAndCollapsesRequests(t *testing.T) {
	body := genRandomBytes(7300, 6_000_000)
	v1Src, v1Dst := newBulkTestPair(t, false, false, body, nil)
	v1Stats, err := bulkTestReplicate(v1Src, v1Dst, 4)
	if err != nil {
		t.Fatal(err)
	}
	src, dst := newBulkTestPair(t, true, true, body, nil)
	stats, err := bulkTestReplicate(src, dst, 4)
	if err != nil {
		t.Fatal(err)
	}
	if stats != v1Stats {
		t.Fatalf("stats differ:\n v1 %+v\n v2 %+v", v1Stats, stats)
	}
	bulkTestDestHas(t, dst, body)
	// A length-delimited reply can finish at the client before the server
	// wrapper records its counters. Wait for all counted handlers to exit.
	for _, node := range []*bulkTestNode{v1Src, v1Dst, src, dst} {
		node.ts.Close()
	}
	if src.cnt.n("v1 GET chunk")+dst.cnt.n("v1 PUT chunk") != 0 || src.cnt.n(bulkFetchKey) != 1 || dst.cnt.n(bulkUploadKey) != 1 {
		t.Fatalf("bulk requests: src %+v dst %+v", src.cnt.reqs, dst.cnt.reqs)
	}
	v1Reqs, v2Reqs := v1Src.cnt.transfers()+v1Dst.cnt.transfers(), src.cnt.transfers()+dst.cnt.transfers()
	if v2Reqs*20 > v1Reqs {
		t.Fatalf("transfer requests %d -> %d, want a >=95%% reduction", v1Reqs, v2Reqs)
	}
	if dst.cnt.n("POST "+zeros3SyncCommitPath) != 1 {
		t.Fatalf("commit requests: %+v", dst.cnt.reqs)
	}
}

func TestBulkReplicate_ThroughStandardReverseProxy(t *testing.T) {
	body := genRandomBytes(7310, 6_000_000)
	src, dst := newBulkTestPair(t, true, true, body, nil)
	via := func(n *bulkTestNode) {
		u, err := url.Parse(n.ts.URL)
		if err != nil {
			t.Fatal(err)
		}
		// DF103: the proxy's inbound requests are full duplex. Without that, net/http closes the inbound request
		// body as the proxy writes its first response bytes, racing the transport's final read of that body
		// (its check for bytes past Content-Length); a lost race closes the backend connection mid-response
		// ("ReverseProxy read error during body copy: use of closed network connection", then a truncated
		// frame). The race is the standard library proxy's, reproduced deterministically by forcing that order
		// (DF103/code), and it is independent of what the backend sends.
		rp := httputil.NewSingleHostReverseProxy(u)
		px := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := http.NewResponseController(w).EnableFullDuplex(); err != nil {
				t.Error(err)
			}
			rp.ServeHTTP(w, r)
		}))
		t.Cleanup(px.Close)
		n.cfg.Endpoint = px.URL
	}
	via(src)
	via(dst)
	if _, err := bulkTestReplicate(src, dst, 8); err != nil {
		t.Fatal(err)
	}
	bulkTestDestHas(t, dst, body)
	src.ts.Close()
	dst.ts.Close()
	if src.cnt.n(bulkFetchKey) == 0 || dst.cnt.n(bulkUploadKey) == 0 || src.cnt.n("v1 GET chunk")+dst.cnt.n("v1 PUT chunk") != 0 {
		t.Fatalf("bulk not used through proxy: src %+v dst %+v", src.cnt.reqs, dst.cnt.reqs)
	}
}

func TestBulkReplicate_FallsBackToV1WhenEitherEndLacksBulk(t *testing.T) {
	body := genRandomBytes(7400, 2_000_000)
	for _, c := range []struct {
		name         string
		srcOK, dstOK bool
	}{{"source lacks bulk", false, true}, {"destination lacks bulk", true, false}, {"neither", false, false}} {
		t.Run(c.name, func(t *testing.T) {
			src, dst := newBulkTestPair(t, c.srcOK, c.dstOK, body, nil)
			if _, err := bulkTestReplicate(src, dst, 4); err != nil {
				t.Fatal(err)
			}
			bulkTestDestHas(t, dst, body)
			// Chunks move over v1; v2 negotiation is used exactly where it was advertised.
			wantNeg := 0
			if c.dstOK {
				wantNeg = 1
			}
			if src.cnt.n(bulkFetchKey)+dst.cnt.n(bulkUploadKey)+src.cnt.n(bulkNegKey) != 0 || dst.cnt.n(bulkNegKey) != wantNeg {
				t.Fatalf("unexpected v2 requests: src %+v dst %+v", src.cnt.reqs, dst.cnt.reqs)
			}
			if dst.cnt.n("v1 PUT chunk") == 0 || src.cnt.n("v1 GET chunk") == 0 {
				t.Fatal("v1 transfer path unused")
			}
		})
	}
}

func TestBulkReplicate_PhysicalSourceRepresentationDoesNotChangeWireBytes(t *testing.T) {
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	fx := newBulkTestFixture(t)
	for _, name := range []string{"packed-deflate", "packed-raw", "loose"} {
		t.Run(name, func(t *testing.T) {
			src := fx.node(t)
			_, dstSrv, creds, region := newSyncTestServer(t)
			mustCreateReplicateBucket(t, dstSrv, "dst")
			dst := newBulkTestNode(t, dstSrv, creds, region, "dst", nil)
			src.cfg.Key, dst.cfg.Key = name, name
			stats, err := bulkTestReplicate(src, dst, 2)
			if err != nil {
				t.Fatal(err)
			}
			var uniqueBytes int64
			unique := map[string]bool{}
			for _, d := range fx.classes[name] {
				if !unique[d.SHA256] {
					unique[d.SHA256] = true
					uniqueBytes += d.Length
				}
			}
			if stats.UploadedBytes != uniqueBytes {
				t.Fatalf("uploaded %d, want the logical %d", stats.UploadedBytes, uniqueBytes)
			}
			src.ts.Close() // wait for the response counter to finish

			framing := int64(len(unique)*bulkDescLen + src.cnt.n(bulkFetchKey)*bulkHeaderLen)
			if got := src.cnt.respBytes(bulkFetchKey); got != uniqueBytes+framing {
				t.Fatalf("fetch wire bytes %d, want logical %d + framing %d", got, uniqueBytes, framing)
			}
			_, got, err := dstSrv.store.GetObject("dst", name)
			if err != nil || !bytes.Equal(got, fx.bodies[name]) {
				t.Fatalf("destination differs: %v", err)
			}
			if packTestStats(t, dstSrv.store).PackCount != 0 {
				t.Fatal("the destination chooses its own representation; it must start loose")
			}
			if res, err := dstSrv.store.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}
}

func TestBulkReplicate_AdvertisedBulkFailureIsReportedNotHidden(t *testing.T) {
	body := genRandomBytes(7500, 1_000_000)
	_, dst := newBulkTestPair(t, true, true, body, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == zeros3BulkUploadPath {
				writeSyncError(w, http.StatusInternalServerError, "InternalError", "bulk is broken")
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	src, _ := newBulkTestPair(t, true, true, body, nil)
	_, err := bulkTestReplicate(src, dst, 4)
	if err == nil || !strings.Contains(err.Error(), "bulk is broken") {
		t.Fatalf("err = %v, want the bulk failure surfaced", err)
	}
	if dst.cnt.n("v1 PUT chunk") != 0 {
		t.Fatal("a structural bulk failure must not silently downgrade to v1")
	}
	if _, err := dst.srv.store.lookupObject("dst", "obj.bin"); err == nil {
		t.Fatal("destination committed after a failed transfer")
	}
}

func TestBulkReplicate_InterruptedTransferResumesThroughNegotiation(t *testing.T) {
	bulkTestSetTarget(t, 512<<10)
	body := genRandomBytes(7600, 6_000_000)
	var failing atomic.Bool
	failing.Store(true)
	var uploads atomic.Int64
	src, dst := newBulkTestPair(t, true, true, body, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// From the fourth upload on, while failing (DF124: one 503 alone is retried).
			if r.URL.Path == zeros3BulkUploadPath && uploads.Add(1) >= 4 && failing.Load() {
				writeSyncError(w, http.StatusServiceUnavailable, "Unavailable", "connection lost")
				return
			}
			h.ServeHTTP(w, r)
		})
	})
	if _, err := bulkTestReplicate(src, dst, 1); err == nil {
		t.Fatal("first attempt should fail")
	}
	if _, err := dst.srv.store.lookupObject("dst", "obj.bin"); err == nil {
		t.Fatal("namespace must be unchanged after the failed attempt")
	}
	if dst.cnt.n("POST "+zeros3SyncCommitPath) != 0 {
		t.Fatal("commit must not be attempted")
	}
	// The object's chunks the destination holds, whatever file they are in.
	held := func() (n int) {
		_, man, err := src.srv.store.HeadObject("src", "obj.bin")
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, c := range man.Chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			if _, err := dst.srv.store.casStat(sum); err == nil && !seen[c.SHA256] {
				n++
			}
			seen[c.SHA256] = true
		}
		return n
	}
	published := held()
	if published == 0 {
		t.Fatal("earlier batches should remain published in CAS")
	}

	failing.Store(false)
	uploadsBefore := dst.cnt.n(bulkUploadKey)
	stats, err := bulkTestReplicate(src, dst, 1)
	if err != nil {
		t.Fatalf("rerun: %v", err)
	}
	if total := held(); stats.UniqueChunksUploaded+published != total {
		t.Fatalf("rerun uploaded %d chunks with %d already published, destination holds %d", stats.UniqueChunksUploaded, published, total)
	}
	if stats.UploadedBytes >= int64(len(body)) || stats.UniqueChunksUploaded >= stats.TotalChunks {
		t.Fatalf("rerun should transfer only the remainder: %+v", stats)
	}
	if got := dst.cnt.n(bulkUploadKey) - uploadsBefore; got < 1 || got > 12 {
		t.Fatalf("rerun uploads = %d", got)
	}
	if dst.cnt.n("POST "+zeros3SyncCommitPath) != 1 {
		t.Fatalf("object must commit exactly once: %+v", dst.cnt.reqs)
	}
	bulkTestDestHas(t, dst, body)
}

func TestBulkUpload_WaitsForTransportToReleaseFrame(t *testing.T) {
	release := make(chan struct{})
	var closed atomic.Bool
	rt := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		go func() {
			<-release
			closed.Store(true)
			r.Body.Close()
		}()
		return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	cfg := syncClientConfig{Endpoint: "http://bulk.invalid", Creds: Credentials{AccessKeyID: "a", SecretAccessKey: "b"}, Region: "us-east-1", HTTPClient: &http.Client{Transport: rt}}
	done := make(chan error, 1)
	go func() { done <- uploadBulkFrame(context.Background(), cfg, make([]byte, 1<<10)) }()
	select {
	case err := <-done:
		t.Fatalf("uploadBulkFrame returned (%v) while the transport still held the frame", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-done; err == nil || !closed.Load() {
		t.Fatalf("want a 503 error after the body was released, got %v (closed=%v)", err, closed.Load())
	}
}

func TestBulkRestore_UsesBulkAcrossServers(t *testing.T) {
	_, srcSrv, _, dstSrv, creds, region := newReplicateTestServerPair(t)
	body := genRandomBytes(7700, 3_000_000)
	mustPutSourceObject(t, srcSrv, "src", "k", body, "application/octet-stream", nil)
	mustCreateReplicateBucket(t, dstSrv, "dst")
	src := newBulkTestNode(t, srcSrv, creds, region, "src", nil)
	dst := newBulkTestNode(t, dstSrv, creds, region, "dst", nil)
	summary, err := createSnapshotRemote(src.cfg, "src", "")
	if err != nil {
		t.Fatal(err)
	}
	result, err := restoreNamespace(restoreNamespaceConfig{Snapshot: src.cfg, SnapshotID: summary.SnapshotID, Dest: dst.cfg})
	if err != nil || !result.OK() {
		t.Fatalf("restore: %v %+v", err, result)
	}
	if src.cnt.n(bulkFetchKey) == 0 || dst.cnt.n(bulkUploadKey) == 0 || src.cnt.n("v1 GET chunk")+dst.cnt.n("v1 PUT chunk") != 0 {
		t.Fatalf("restore did not use bulk: src %+v dst %+v", src.cnt.reqs, dst.cnt.reqs)
	}
	_, got, err := dstSrv.store.GetObject("dst", "k")
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("restored object differs: %v", err)
	}
}

func TestBulkRepair_PartialSuccessSurvivesBatchFailure(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	useLooseLayout(t, "fixture mixes loose and packed chunks / counts packs, so it needs a loose starting layout (production-layout pack behaviour: TestLayoutMatrix_* and the direct-pack tests)")
	body := genRandomBytes(7800, 3_000_000)
	for _, c := range []struct {
		name      string
		peerSetup func(t *testing.T, peer *Server, chunks []chunkRef) (unresolved map[string]bool, wrap func(http.Handler) http.Handler)
	}{
		{"one corrupt chunk on the peer", func(t *testing.T, peer *Server, chunks []chunkRef) (map[string]bool, func(http.Handler) http.Handler) {
			last := chunks[0].SHA256
			for _, c := range chunks {
				last = max(last, c.SHA256)
			}
			flipLooseChunkByte(t, peer.store, last)
			return map[string]bool{last: true}, nil
		}},
		{"one chunk absent from the peer", func(t *testing.T, peer *Server, chunks []chunkRef) (map[string]bool, func(http.Handler) http.Handler) {
			deleteChunkOnDisk(t, peer.store, chunks[5].SHA256)
			return map[string]bool{chunks[5].SHA256: true}, nil
		}},
		{"bulk endpoint failing outright", func(t *testing.T, peer *Server, chunks []chunkRef) (map[string]bool, func(http.Handler) http.Handler) {
			return map[string]bool{}, func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == zeros3BulkFetchPath {
						writeSyncError(w, http.StatusInternalServerError, "InternalError", "bulk down")
						return
					}
					h.ServeHTTP(w, r)
				})
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, store := mustCreateLocalStore(t)
			if err := store.CreateBucket("b"); err != nil {
				t.Fatal(err)
			}
			entry := mustPutObject(t, store, "b", "k", body, "application/octet-stream", nil)
			man := mustManifestFor(t, store, entry)
			_, peerSrv, creds, region := newSyncTestServer(t)
			primePeerWithObject(t, peerSrv, "b", "k", body, "application/octet-stream", nil)
			unresolved, wrap := c.peerSetup(t, peerSrv, man.Chunks)
			peer := newBulkTestNode(t, peerSrv, creds, region, "", wrap)
			for _, ch := range man.Chunks {
				corruptChunkOnDisk(t, store, ch.SHA256)
			}
			stats, err := store.repairFromPeer(repairConfig{Peer: peer.cfg, Workers: 4})
			if err != nil {
				t.Fatal(err)
			}
			if stats.BadChunks != len(man.Chunks) || stats.Unresolved != len(unresolved) || stats.Repaired != len(man.Chunks)-len(unresolved) {
				t.Fatalf("stats = %+v", stats)
			}
			for _, f := range stats.Failures {
				if !unresolved[f.SHA256] {
					t.Fatalf("unexpected failure %+v", f)
				}
			}
			if len(unresolved) == 0 && !stats.PostRepairOK {
				t.Fatalf("clean repair did not verify: %+v", stats.PostRepairResult)
			}
			if peer.cnt.n(bulkFetchKey) == 0 {
				t.Fatal("repair against a bulk-capable peer never used bulk")
			}
			v1 := peer.cnt.n("v1 GET chunk")
			if c.name == "one corrupt chunk on the peer" {
				// Mid-stream corruption keeps the verified prefix; only the tail is retried.
				if v1 != 1 {
					t.Fatalf("v1 fallback fetches = %d, want only the damaged chunk", v1)
				}
			} else if v1 != len(man.Chunks) {
				t.Fatalf("a refused batch is retried chunk by chunk: %d fetches for %d chunks", v1, len(man.Chunks))
			}
		})
	}
}
