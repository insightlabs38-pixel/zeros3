package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
)

func ma169ReadGroups(t *testing.T, path string) ([]byte, []int, []int) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(path, "journal", "visibility.log"))
	if e != nil {
		t.Fatal(e)
	}
	_, p, e := journalGroupHeader(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	var rows, sizes []int
	for p.end < int64(len(b)) {
		sn, n, ok := journalGroupGeometry(b[p.end:], p)
		if !ok {
			t.Fatal("invalid native group geometry")
		}
		p, ok = journalCheckGroup(b[p.end:p.end+int64(sn)], p, n)
		if !ok {
			t.Fatal("invalid native group proof")
		}
		rows = append(rows, n)
		sizes = append(sizes, sn)
	}
	return b, rows, sizes
}

func TestMA170RegressMA169QueuedAtomicReplay(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, fail := range []bool{false, true} {
		name := "success"
		if fail {
			name = "sync-failure"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if e = s.CreateBucket("batch"); e != nil {
				t.Fatal(e)
			}
			if err := s.enablePartBatch169(); err != nil {
				t.Fatal(err)
			}
			s.releaseSlice170 = 2
			id, e := s.CreateMultipartUpload("batch", "key", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			for i, body := range []string{"first real chunk", "second real chunk", "last replacement chunk"} {
				if _, e = s.UploadPart("batch", "key", id, i+1, []byte(body)); e != nil {
					t.Fatal(e)
				}
			}
			parts, e := s.ListParts("batch", "key", id)
			if e != nil || len(parts) != 3 {
				t.Fatal(e, len(parts))
			}
			makeReq := func(id string, row int) *rootCommitReq {
				p := *parts[row]
				p.partNumber = 1
				raw, e := encodeUploadPartPayload(journalUploadPartPayload{UploadID: id, PartNumber: 1, Size: p.size, ETag: p.etag, Chunks: p.chunks, Pages: p.pages, Proof: p.proof, UploadedAt: p.uploadedAt})
				if e != nil {
					t.Fatal(e)
				}
				return &rootCommitReq{part169: &partCommit169{bucket: "batch", key: "key", upload: id, part: &p, payload: raw}}
			}
			before, prior, _ := ma169ReadGroups(t, dir)
			a, invalid, b := makeReq(id, 1), makeReq("absent", 2), makeReq(id, 2)
			if fail {
				testJournalFault = func(p string, _ int) (int, error) {
					if p == faultJournalSync {
						return 0, syscall.EIO
					}
					return 0, nil
				}
				defer func() { testJournalFault = nil }()
			}
			s.submitRootCommits([]*rootCommitReq{a, invalid, b})
			if !errors.Is(invalid.err, errNoSuchUpload) {
				t.Fatalf("bad sibling: %v", invalid.err)
			}
			after, now, _ := ma169ReadGroups(t, dir)
			want := parts[2].etag
			if fail {
				want = parts[0].etag
				if !errors.Is(a.err, syscall.EIO) || !errors.Is(b.err, syscall.EIO) || !bytes.Equal(before, after) {
					t.Fatalf("rollback expectations: %v %v", a.err, b.err)
				}
				if _, e = s.UploadPart("batch", "key", id, 4, []byte("must fail")); e == nil || !strings.Contains(e.Error(), "poisoned") {
					t.Fatalf("writer did not fail closed: %v", e)
				}
			} else if a.err != nil || b.err != nil || len(now) != len(prior)+1 || now[len(prior)] != 2 {
				t.Fatalf("valid siblings not grouped: %v %v %v", a.err, b.err, now)
			}
			for pass := range 2 {
				live, e := s.ListParts("batch", "key", id)
				if e != nil || len(live) != 3 || live[0].etag != want {
					t.Fatalf("view %d: %v %v", pass, live, e)
				}
				if pass == 0 {
					testJournalFault = nil
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStoreShared(dir)
					if e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}

func TestMA170RegressMA169SignedComplete(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if err := s.enablePartBatch169(); err != nil {
		t.Fatal(err)
	}
	s.releaseSlice170 = 2
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	if e := doCreateBucket(t, client, ts.URL, signer, "batch"); e != nil {
		t.Fatal(e)
	}
	upload := doCreateMultipartUpload(t, client, ts.URL, signer, "batch", "signed")
	const n = 6
	data := make([][]byte, n)
	ordered := make([]completedPartXML, n)
	for i := range n {
		data[i] = genRandomBytes(int64(19209+i%2), 5<<20)
	}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			tag, code, b := doUploadPart(t, client, ts.URL, signer, "batch", "signed", upload, i+1, data[i])
			if code != http.StatusOK {
				t.Errorf("part %d: %d: %s", i, code, b)
				return
			}
			ordered[i] = completedPartXML{PartNumber: i + 1, ETag: tag}
		})
	}
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}
	page, code := doListPartsQuery(t, client, ts.URL, signer, "batch", "signed", upload, "max-parts=2&part-number-marker=3")
	if code != http.StatusOK || len(page.Part) != 2 || page.Part[0].PartNumber != 4 || page.Part[1].PartNumber != 5 {
		t.Fatalf("cursor page status=%d %+v", code, page)
	}
	result, code, body := doCompleteMultipartUpload(t, client, ts.URL, signer, "batch", "signed", upload, ordered)
	wantTag := "\"" + manualMultipartETag(data) + "\""
	if code != http.StatusOK || result.ETag != wantTag {
		t.Fatalf("complete: %d %s", code, body)
	}
	if _, code = doListPartsQuery(t, client, ts.URL, signer, "batch", "signed", upload, ""); code != http.StatusNotFound {
		t.Fatalf("upload still live: %d", code)
	}
	response := doSignedRequest(t, client, ts.URL, signer, http.MethodGet, "/batch/signed", nil, nil)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("ETag") != wantTag {
		t.Fatal(response.Status, response.Header.Get("ETag"))
	}
	for i, part := range data {
		got := make([]byte, len(part))
		if _, e = io.ReadFull(response.Body, got); e != nil || !bytes.Equal(got, part) {
			t.Fatal(i, e)
		}
	}
	if _, e = io.ReadFull(response.Body, []byte{0}); e != io.EOF {
		t.Fatal("extra body", e)
	}
}

func TestMA170RegressMA169DispatcherBoundsAndSerialFence(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("bounds"); e != nil {
		t.Fatal(e)
	}
	id, e := s.CreateMultipartUpload("bounds", "key", "text/plain", nil)
	if e != nil {
		t.Fatal(e)
	}
	data := []byte("authentic repeated chunk for grouped journal geometry")
	if _, e = s.UploadPart("bounds", "key", id, 1, data); e != nil {
		t.Fatal(e)
	}
	parts, e := s.ListParts("bounds", "key", id)
	if e != nil || len(parts) != 1 || len(parts[0].chunks) != 1 {
		t.Fatal(e, parts)
	}
	_, before, _ := ma169ReadGroups(t, dir)
	makeReq := func(num, repeat int) *rootCommitReq {
		part := *parts[0]
		part.partNumber = num
		part.chunks = make([]chunkRef, repeat)
		part.size = int64(len(data) * repeat)
		part.proof = nil
		h := md5.New()
		for i := range repeat {
			part.chunks[i] = parts[0].chunks[0]
			h.Write(data)
		}
		part.etag = hex.EncodeToString(h.Sum(nil))
		b, e := encodeUploadPartPayload(journalUploadPartPayload{UploadID: id, ETag: part.etag, PartNumber: num, Size: part.size, Chunks: part.chunks, UploadedAt: part.uploadedAt})
		if e != nil {
			t.Fatal(e)
		}
		return &rootCommitReq{part169: &partCommit169{bucket: "bounds", key: "key", upload: id, part: &part, payload: b}}
	}
	var q []*rootCommitReq
	for i := 2; i <= 21; i++ {
		q = append(q, makeReq(i, 1))
	}
	sawFence := false
	q = append(q, &rootCommitReq{serial: func() error {
		rows, e := s.ListParts("bounds", "key", id)
		if e != nil {
			return e
		}
		if len(rows) != 21 {
			t.Errorf("fence saw %d rows, want 21", len(rows))
		}
		sawFence = true
		return nil
	}})
	for i := 22; i <= 26; i++ {
		q = append(q, makeReq(i, 1250))
	}
	frame := journalHeaderSize + 4 + len(q[len(q)-1].part169.payload)
	overhead := journalGroupBegin + journalGroupFooter
	if 2*frame+overhead > partBatchBytes169 || 3*frame+overhead <= partBatchBytes169 {
		t.Fatalf("fixture frame=%d", frame)
	}
	s.submitRootCommits(q)
	if !sawFence {
		t.Fatal("serial fence skipped")
	}
	for i, r := range q {
		if r.err != nil {
			t.Fatalf("request %d: %v", i, r.err)
		}
	}
	_, rows, sizes := ma169ReadGroups(t, dir)
	want := []int{16, 4, 2, 2, 1}
	if !reflect.DeepEqual(rows[len(before):], want) {
		t.Fatalf("rows: %v want %v", rows[len(before):], want)
	}
	for _, n := range sizes[len(before):] {
		if n > partBatchBytes169 {
			t.Fatal(n)
		}
	}
	read, e := OpenStoreShared(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer read.Close()
	loaded, e := read.ListParts("bounds", "key", id)
	if e != nil || len(loaded) != 26 || loaded[25].etag != q[len(q)-1].part169.part.etag {
		t.Fatal(e, len(loaded))
	}
}
