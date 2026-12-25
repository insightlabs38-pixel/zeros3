package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConsolidationConcurrentDurableSuffix(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if !s.txnOn() {
		t.Fatal("publication units not active")
	}
	const workers = 12
	const width = 37
	var keys [workers][]string
	for w := range workers {
		for i := range width {
			k := fmt.Sprintf("group/%02d/%03d", w, i)
			keys[w] = append(keys[w], k)
			if i%3 != 0 {
				if _, e = s.PutObject("b", k, []byte(k), "text/plain", nil); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	c := Credentials{AccessKeyID: "AKIAMA4794SIGNEDFIXTURE", SecretAccessKey: "MA4794LocalSignedFixture0123456789"}
	srv := NewServer(s, c, "us-east-1")
	begin := make(chan struct{})
	var group sync.WaitGroup
	for w := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-begin
			body := deleteRequestXML(false, keys[w]...)
			r := httptest.NewRequest(http.MethodPost, "/b?delete", bytes.NewReader(body))
			sum := sha256.Sum256(body)
			if e := signSigV4Request(r, c, "us-east-1", hex.EncodeToString(sum[:]), time.Now()); e != nil {
				t.Error(e)
				return
			}
			out := httptest.NewRecorder()
			srv.ServeHTTP(out, r)
			var result deleteResultXML
			if e := xml.Unmarshal(out.Body.Bytes(), &result); e != nil || out.Code != 200 || len(result.Deleted) != width || len(result.Errors) != 0 {
				t.Errorf("reply group=%d code=%d parsed=%+v err=%v", w, out.Code, result, e)
				return
			}
			for i, d := range result.Deleted {
				if d.Key != keys[w][i] {
					t.Errorf("reply changed order group=%d row=%d", w, i)
				}
			}
		}()
	}
	close(begin)
	group.Wait()
	j := s.journal
	j.mu.Lock()
	tailAt, writeAt := j.tailAt, j.writeOffset
	capacity := cap(j.prevTail)
	stored := bytes.Clone(j.prevTail)
	actual := make([]byte, txnTailBytes)
	_, err := j.f.ReadAt(actual, writeAt-txnTailBytes)
	j.mu.Unlock()
	if err != nil || tailAt != writeAt || capacity != txnTailBytes || !bytes.Equal(actual, stored) {
		t.Fatalf("wrong durable suffix: offset=%d/%d cap=%d err=%v", tailAt, writeAt, capacity, err)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.ListObjectsV2("b", "", "", "", 1000)
	if e != nil || len(p.contents) != 0 {
		t.Fatalf("some acknowledged deletes missing after reopen: %d %v", len(p.contents), e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify after concurrent deletes: %+v %v", v, e)
	}
}

func TestConsolidationRestoreSlabGuard(t *testing.T) {
	for _, tc := range [][3]int{{0, 0, 0}, {1, 1, 0}, {2, 1, 0}, {3, 1, 1}, {8, 8, 0}, {16, 8, 0}, {17, 8, 8}, {1_000_000, 8, 8}} {
		records := restorePrepSlab(tc[0], tc[1])
		if len(records) != tc[2] {
			t.Fatal("unexpected preparation slab", tc, len(records))
		}
	}
	records := restorePrepSlab(17, 8)
	first := initRestoreWindowRecord(records, 0, "first", 0)
	first.err = errNoSuchKey
	a, b := first.ready, first.described
	close(a)
	close(b)
	*first = restoreStep{}
	next := initRestoreWindowRecord(records, 0, "next", 8)
	if next != first || next.ready == a || next.described == b || next.err != nil || next.issued != 8 || next.key != "next" {
		t.Fatal("slot reuse changed request or retained an old notification or result")
	}
}

func TestConsolidationWindowRetention(t *testing.T) {
	var got []string
	calls, maps := 0, 0
	pos := runNamespaceMappedBatches(8, 3, func(i int) (nsBatchEntry, error) {
		maps++
		src := fmt.Sprint(i)
		if i == 2 {
			return nsBatchEntry{Source: src}, errors.New("mapping")
		}
		return nsBatchEntry{Source: src, Dest: "out/" + src}, nil
	}, func(w []nsBatchEntry) (nsBatchReply, error) {
		calls++
		src := []string{}
		for _, entry := range w {
			src = append(src, entry.Source)
		}
		got = append(got, fmt.Sprint(src))
		switch calls {
		case 1:
			return nsBatchReply{Items: []nsBatchOutcome{{Stage: "done"}, {Stage: "skip"}}}, nil
		case 2:
			return nsBatchReply{Items: []nsBatchOutcome{{Stage: "done"}}}, nil
		case 3:
			return nsBatchReply{}, errors.New("lost ordinary reply")
		case 4:
			return nsBatchReply{}, errNSBatchUnsupported
		default:
			t.Fatal("unexpected extra window")
			return nsBatchReply{}, nil
		}
	}, func(_ int, item nsBatchEntry, o nsBatchOutcome) { got = append(got, "settle "+item.Source) }, func(_ int, item nsBatchEntry, e error) {
		got = append(got, "fail "+item.Source+" "+e.Error())
	})
	want := []string{"[0 1]", "settle 0", "[1]", "settle 1", "fail 2 mapping", "[3 4 5]",
		"fail 3 namespace batch outcome unknown: lost ordinary reply",
		"fail 4 namespace batch outcome unknown: lost ordinary reply",
		"fail 5 namespace batch outcome unknown: lost ordinary reply", "[6 7]"}
	if !reflect.DeepEqual(got, want) || pos != 6 || maps != 8 {
		t.Fatalf("got %v %d %d", got, pos, maps)
	}
	maps = 0
	pos = runNamespaceMappedBatches(1000000, 64, func(i int) (nsBatchEntry, error) {
		maps++
		return nsBatchEntry{Source: "src", Dest: "out"}, nil
	}, func(w []nsBatchEntry) (nsBatchReply, error) {
		if len(w) != 64 {
			t.Fatalf("wrong first width %d", len(w))
		}
		return nsBatchReply{}, errNSBatchUnsupported
	}, func(int, nsBatchEntry, nsBatchOutcome) { t.Fatal("unexpected settlement") }, func(int, nsBatchEntry, error) { t.Fatal("unexpected failure") })
	if pos != 0 || maps != 64 {
		t.Fatalf("unbounded first work: %d / %d", pos, maps)
	}
	t.Log("MA4818 actual mapper invoked 64 not one million times on initial clean refusal")
}

func TestConsolidationWideNativeRestore(t *testing.T) {
	src, _, cfg, closeFn := newSnapshotTestServer(t, "b", "d")
	defer closeFn()
	s := src.store
	payload := []byte("real manifest and payload restored through a wide snapshot inventory")
	_, err := s.PutObject("b", "seed", payload, "text/plain", nil)
	mustOK(t, err)
	original, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	if len(original) != 1 {
		t.Fatal("missing seed")
	}
	if err = s.enableSnapshotPages(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{8, 512} {
		rows := make([]snapshotEntryV1, n)
		for i := range rows {
			rows[i] = original[0]
			rows[i].Key = fmt.Sprintf("src/%05d-é", i)
		}
		id := newUUIDv7()
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Unix(1712340123, 11).UTC(), SourceBucket: "b", SourcePrefix: "src", Entries: rows}))
		v, err := readRestoreInventory(cfg, id)
		mustOK(t, err)
		if v.count() != n || (v.keys != nil) != (n == 512) {
			t.Fatalf("unexpected inventory selection at %d", n)
		}
		if n == 8 {
			continue
		}
		counts := &df121RT{base: cfg.HTTPClient.Transport, paths: make(map[string]int)}
		cfg.HTTPClient = &http.Client{Transport: counts}
		dest := cfg
		dest.Bucket = "d"
		save := nsBatchWidth
		nsBatchWidth = 24
		result, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: id, Dest: dest, DestPrefix: "out"})
		nsBatchWidth = save
		if err != nil || result.Replicated != n || result.Failed != 0 {
			t.Fatalf("wide signed restore: result=%+v err=%v", result, err)
		}
		counts.mu.Lock()
		nativeBatches, individual := counts.paths[nativeBatchNamespace], counts.paths[zeros3SyncCommitPath]
		counts.mu.Unlock()
		if nativeBatches == 0 || individual != 0 {
			t.Fatalf("wide restore did not use native namespace batches: %d native, %d individual", nativeBatches, individual)
		}
		p, err := s.ListObjectsV2("d", "out/", "", "", 1000)
		if err != nil || len(p.contents) != n {
			t.Fatalf("restored namespace count: %d %v", len(p.contents), err)
		}
		for _, i := range []int{0, 1, n / 2, n - 2, n - 1} {
			path := fmt.Sprintf("/d/out/%05d-%%C3%%A9", i)
			resp, body, err := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			if err != nil || resp.StatusCode != http.StatusOK || !bytes.Equal(body, payload) {
				t.Fatalf("signed restored read %d: response=%v err=%v body=%q", i, resp, err, body)
			}
		}
	}
}
func TestConsolidationWideLateErrorMatchesStock(t *testing.T) {
	reply := `{"snapshot_id":"id","ignored":"` + strings.Repeat("p", restoreCompactInventoryMin) +
		`","entries":[{"key":"first","size":7},{"key":"last","size":"bad"}]}`
	var calls, writes atomic.Int32
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	defer src.Close()
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writes.Add(1); w.WriteHeader(500) }))
	defer dst.Close()
	cred := Credentials{AccessKeyID: "MA4822FIXTURE", SecretAccessKey: "MA4822LocalFixtureSecret0123456789"}
	cfg := syncClientConfig{Endpoint: src.URL, Creds: cred, Region: "us-east-1", HTTPClient: src.Client()}
	_, stock := showSnapshotRemote(cfg, "id", true)
	_, candidate := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: "id", Dest: syncClientConfig{Endpoint: dst.URL,
		Creds: cred, Region: "us-east-1", HTTPClient: dst.Client(), Bucket: "d"}})
	if stock == nil || candidate == nil || candidate.Error() != "restore: "+stock.Error() || writes.Load() != 0 || calls.Load() != 2 {
		t.Fatalf("wide whole reply acceptance changed: stock=%v candidate=%v writes=%d calls=%d", stock, candidate, writes.Load(), calls.Load())
	}
}

type snapshotShowWritesMA4848 struct {
	http.ResponseWriter
	calls, maxBytes int
}

func (w *snapshotShowWritesMA4848) Write(p []byte) (int, error) {
	w.calls++
	w.maxBytes = max(w.maxBytes, len(p))
	return w.ResponseWriter.Write(p)
}
func TestConsolidationGuardedSnapshotShow(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srv.store
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("show fixture"), "text/plain", nil)
			mustOK(t, err)
			seed, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seed) != 1 {
				t.Fatal("missing seed")
			}
			for _, n := range []int{0, 64, 8000} {
				rows := make([]snapshotEntryV1, n)
				for i := range rows {
					rows[i] = seed[0]
					rows[i].Key = fmt.Sprintf("p/%08d-é<&", i)
				}
				id := newUUIDv7()
				draft := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 7).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}
				if !paged && n >= snapshotShowBoundedRows {
					// A legacy import preserves valid JSON with different
					// whitespace. Its raw rows must never be relayed on show.
					frame, err := encodeSnapshotDescriptor(draft)
					mustOK(t, err)
					var readable bytes.Buffer
					mustOK(t, json.Indent(&readable, frame[snapshotHeaderSize:len(frame)-4], "", " "))
					wire := append([]byte(nil), frame[:snapshotHeaderSize]...)
					binary.BigEndian.PutUint32(wire[6:10], uint32(readable.Len()))
					wire = append(wire, readable.Bytes()...)
					wire = binary.BigEndian.AppendUint32(wire, crc32.Checksum(wire, castagnoliTable))
					mustOK(t, s.publishSnapshotFrame(id, wire))
					_, replay, e := s.readSnapshotFrame(id)
					mustOK(t, e)
					if !bytes.Equal(replay, wire) {
						t.Fatal("noncanonical portable frame changed")
					}
				} else {
					mustOK(t, s.publishSnapshot(draft))
				}
				d, err := s.readSnapshot(id)
				mustOK(t, err)
				expected, err := json.Marshal(snapshotShowResponse{snapshotSummary: func() snapshotSummary {
					sum := summarizeSnapshot(d)
					sum.Commitment, sum.Content = df182Digests(t, s, id)
					return sum
				}(), Entries: d.Entries})
				mustOK(t, err)
				path := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
				local := httptest.NewRequest(http.MethodGet, path, nil)
				sum := sha256.Sum256(nil)
				mustOK(t, signSigV4Request(local, cfg.Creds, cfg.Region, hex.EncodeToString(sum[:]), time.Now()))
				recorder := httptest.NewRecorder()
				counts := &snapshotShowWritesMA4848{ResponseWriter: recorder}
				srv.ServeHTTP(counts, local)
				if recorder.Code != http.StatusOK || !bytes.Equal(recorder.Body.Bytes(), expected) {
					t.Fatalf("canonical show output changed at %d: %d body=%d want=%d", n, recorder.Code, recorder.Body.Len(), len(expected))
				}
				if (n < snapshotShowBoundedRows && counts.calls != 1) ||
					(n >= snapshotShowBoundedRows && (counts.calls < 2 || counts.maxBytes > 32<<10)) {
					t.Fatalf("wrong number or extent of writes: n=%d writes=%d max=%d", n, counts.calls, counts.maxBytes)
				}
				if n >= snapshotShowBoundedRows {
					declared := recorder.Header().Get("Content-Length")
					if (paged && declared != strconv.Itoa(len(expected))) || (!paged && declared != "") {
						t.Fatalf("wrong recorder length header for paged=%v: %q", paged, declared)
					}
					early, err := cfg.signAndDoStream(t.Context(), http.MethodGet, path, nil, nil)
					mustOK(t, err)
					if early.StatusCode != 200 {
						t.Fatal("partial signed response status", early.StatusCode)
					}
					var prefix [313]byte
					_, err = io.ReadFull(early.Body, prefix[:])
					_ = early.Body.Close()
					mustOK(t, err)
					tls := httptest.NewUnstartedServer(srv)
					tls.EnableHTTP2 = true
					tls.StartTLS()
					defer tls.Close()
					cc := cfg
					cc.Endpoint, cc.HTTPClient = tls.URL, tls.Client()
					rsp, b, err := cc.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
					if err != nil || rsp.StatusCode != http.StatusOK || rsp.ProtoMajor != 2 || !bytes.Equal(b, expected) {
						t.Fatalf("TLS/H2 body after early close differed: %v %v", rsp, err)
					}
					if (paged && rsp.ContentLength != int64(len(expected))) || (!paged && rsp.ContentLength != -1) {
						t.Fatalf("wrong HTTP/2 length for paged=%v: %d", paged, rsp.ContentLength)
					}
					t.Logf("exact bounded HTTP/2 body paged=%v bytes=%d length=%d", paged, len(b), rsp.ContentLength)

				}
			}
		})
	}
}

func TestConsolidationExactStatsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	for _, b := range []string{"a", "b", "empty"} {
		mustOK(t, s.CreateBucket(b))
	}
	const n, depth = 96, 6
	put := func(bucket, key string, data []byte) {
		defer s.beginOp()()
		in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
		mustOK(t, e)
		_, e = s.commitIngested(bucket, key, in, "application/octet-stream", nil, putCondition{})
		mustOK(t, e)
	}
	var bytesHist int64
	for v := range depth {
		for i := range n {
			bucket := "a"
			if i%2 == 0 {
				bucket = "b"
			}
			data := bytes.Repeat([]byte{byte(v), byte(i % 13)}, 11+v)
			put(bucket, fmt.Sprintf("key/%03d", i), data)
			if v+1 < depth {
				bytesHist += int64(len(data))
			}
		}
	}
	_, e = s.CreateMultipartUpload("a", "active", "application/octet-stream", nil)
	mustOK(t, e)
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	s.mu.Lock()
	folded := s.ns.gen != nil && s.ns.hist != nil && s.ns.hist.dir.Rows == n
	s.mu.Unlock()
	if !folded {
		t.Fatal("not a real reopened folded history")
	}
	whole, e := s.computeStats(statsScope{})
	mustOK(t, e)
	a, e := s.computeStats(statsScope{bucket: "a"})
	mustOK(t, e)
	b, e := s.computeStats(statsScope{bucket: "b", prefix: "key/"})
	mustOK(t, e)
	missing, e := s.computeStats(statsScope{bucket: "none"})
	mustOK(t, e)
	point, e := s.computeStats(statsScope{bucket: "b", key: "key/000"})
	mustOK(t, e)
	if whole.BucketCount != 3 || whole.CurrentObjectCount != n || whole.HistoricalVersionCount != n*(depth-1) || whole.HistoricalVersionLogicalBytes != bytesHist || whole.ActiveMultipartUploadCount != 1 ||
		whole.CurrentObjectCount != a.CurrentObjectCount+b.CurrentObjectCount || whole.HistoricalVersionCount != a.HistoricalVersionCount+b.HistoricalVersionCount ||
		whole.HistoricalVersionLogicalBytes != a.HistoricalVersionLogicalBytes+b.HistoricalVersionLogicalBytes ||
		point.CurrentObjectCount != 1 || point.HistoricalVersionCount != depth-1 || missing.BucketCount != 0 {
		t.Fatalf("replayed whole and scoped stats changed: %+v %+v %+v %+v", whole, a, b, point)
	}
}
