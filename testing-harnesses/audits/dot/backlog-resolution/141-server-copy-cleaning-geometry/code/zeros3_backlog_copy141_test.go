package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func copy141Pack(t *testing.T, s *Store, records [][]byte) ([]byte, packInfo, []packEntry) {
	t.Helper()
	b, e := s.newPackBuilder(tierHot, nil, len(records))
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range records {
		b.Add(sha256.Sum256(q), q)
	}
	p, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	info, entries, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return data, info, entries
}
func copy141Readback(t *testing.T, rs *remoteStore, key string, want []byte, id string) {
	t.Helper()
	ctx := t.Context()
	size, e := rs.head(ctx, key)
	if e != nil || size != int64(len(want)) {
		t.Fatalf("exact length %d %v", size, e)
	}
	got := make([]byte, size)
	if e = rs.getInto(ctx, key, size, 0, [][]byte{got}, nil); e != nil || !bytes.Equal(got, want) {
		t.Fatalf("complete exact remote readback %v", e)
	}
	f, e := os.CreateTemp(t.TempDir(), "verified-pack-*")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(got); e != nil {
		t.Fatal(e)
	}
	f.Close()
	info, _, e := verifyPackFile(f.Name())
	if e != nil || info.id != id {
		t.Fatalf("native verified downloaded pack %v", e)
	}
}

// Geometry-only upper bound with legal non-final S3 part sizes;
// target records can be split inside a long source run, but the header
// and index/footer are literal unless the original leading run is kept.
func copy141Geometry(es []packEntry, keep func(int) bool) (int64, int64) {
	const minPart = int64(5 << 20)
	var pending, saved, body, count int64
	pending = packHeaderSize
	var run int64
	flush := func() {
		if run == 0 {
			return
		}
		need := int64(0)
		if pending > 0 && pending < minPart {
			need = minPart - pending
		}
		if run-need >= minPart {
			saved += run - need
			pending = 0
		} else {
			pending += run
		}
		run = 0
	}
	for i, v := range es {
		if !keep(i) {
			flush()
			continue
		}
		n := int64(v.stored) + v.recHdr()
		body += n
		count++
		if i == 0 {
			run += packHeaderSize
			pending = 0
		}
		run += n
	}
	flush()
	return saved, body + packHeaderSize + count*packIndexEntrySize + packFooterSize
}
func TestBacklogCopy141(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil {
		t.Fatal(e)
	}
	var records [][]byte
	seen := map[[32]byte]bool{}
	for off := 0; off+(64<<10) <= len(b) && len(records) < 256; off += 64 << 10 {
		p := b[off : off+(64<<10)]
		id := sha256.Sum256(p)
		if !seen[id] {
			records = append(records, p)
			seen[id] = true
		}
	}
	if len(records) != 256 {
		t.Fatalf("unique source %d", len(records))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	old, oldInfo, es := copy141Pack(t, s, records)
	var keep [][]byte
	keep = append(keep, records[:96]...)
	keep = append(keep, records[128:224]...)
	target, info, _ := copy141Pack(t, s, keep)
	// Actual immutable physical record spans. First retains original header;
	// later span starts on a native record header, not an arbitrary payload.
	spans := [][2]int64{{0, int64(es[95].off) + int64(es[95].stored)}, {int64(es[128].off) - int64(es[128].recHdr()), int64(es[223].off) + int64(es[223].stored)}}
	var prefix []byte
	for _, v := range spans {
		if v[1]-v[0] < 5<<20 {
			t.Fatal("not legal nonfinal multipart size")
		}
		prefix = append(prefix, old[v[0]:v[1]]...)
	}
	if !bytes.Equal(prefix, target[:len(prefix)]) {
		t.Fatal("contiguous native wire differs")
	}
	tail := target[len(prefix):]
	backend, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer backend.Close()
	if e = backend.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "LOCALCOPYTEST141KEY1", SecretAccessKey: "LocalOwnedTestOnly141NoExternalCredential"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	srv := httptest.NewServer(NewServer(backend, creds, "us-east-1"))
	defer srv.Close()
	clientDir := t.TempDir()
	cs, e := OpenStore(clientDir)
	if e != nil {
		t.Fatal(e)
	}
	if e = cs.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(clientDir, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "copy141", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	rs, e := remoteStoreFor(clientDir)
	if e != nil {
		t.Fatal(e)
	}
	defer closeRemoteStore(clientDir)
	ctx := t.Context()
	if e = rs.upload(ctx, "source.pack", bytes.NewReader(old), int64(len(old))); e != nil {
		t.Fatal(e)
	}
	copy141Readback(t, rs, "source.pack", old, oldInfo.id)
	var etag string
	e = rs.do(ctx, "owned source head", http.MethodHead, rs.objectURL("source.pack", ""), nil, nil, func(resp *http.Response) error {
		if resp.StatusCode != http.StatusOK {
			return remoteStatusError(resp)
		}
		etag = resp.Header.Get("ETag")
		if etag == "" {
			return fmt.Errorf("no source ETag")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	// Standard full literal upload with unchanged full readback baseline.
	before := rs.snapshot()
	at, cpu := time.Now(), heat93CPU()
	if e = rs.upload(ctx, "literal.pack", bytes.NewReader(target), int64(len(target))); e != nil {
		t.Fatal(e)
	}
	copy141Readback(t, rs, "literal.pack", target, info.id)
	literal := remoteStatsDelta(rs.snapshot(), before)
	t.Logf("literal target=%d uploaded=%d readback=%d CPU=%s wall=%s native_id=%s", len(target), literal.PutBytes, literal.GetBytes, heat93CPU()-cpu, time.Since(at), info.id)
	// Actual two copy parts plus final literal index/footer. Source precondition
	// bound to the already independently read and locally verified immutable
	// source. A new independent target still receives complete exact readback.
	before = rs.snapshot()
	at, cpu = time.Now(), heat93CPU()
	var created struct {
		UploadID string `xml:"UploadId"`
	}
	if e = rs.post(ctx, "copied.pack", "uploads", nil, &created); e != nil || created.UploadID == "" {
		t.Fatal(e)
	}
	upload := url.QueryEscape(created.UploadID)
	completed := false
	defer func() {
		if !completed {
			_ = rs.del(context.Background(), "copied.pack", "uploadId="+upload)
		}
	}()
	var parts []completedPartXML
	for i, v := range spans {
		var copied copyPartResult
		headers := map[string]string{
			"X-Amz-Copy-Source":          "/" + rs.cfg.Bucket + "/" + rs.fullKey("source.pack"),
			"X-Amz-Copy-Source-Range":    fmt.Sprintf("bytes=%d-%d", v[0], v[1]-1),
			"X-Amz-Copy-Source-If-Match": etag,
		}
		e = rs.do(ctx, "owned local range copy", http.MethodPut, rs.objectURL("copied.pack", fmt.Sprintf("partNumber=%d&uploadId=%s", i+1, upload)), nil, headers, func(resp *http.Response) error {
			if resp.StatusCode != http.StatusOK {
				return remoteStatusError(resp)
			}
			return xml.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&copied)
		})
		if e != nil || copied.ETag == "" {
			t.Fatalf("owned endpoint copy %v", e)
		}
		parts = append(parts, completedPartXML{PartNumber: i + 1, ETag: copied.ETag})
	}
	last, e := rs.put(ctx, "copied.pack", fmt.Sprintf("partNumber=3&uploadId=%s", upload), tail)
	if e != nil {
		t.Fatal(e)
	}
	parts = append(parts, completedPartXML{PartNumber: 3, ETag: last})
	body, e := xml.Marshal(completeMultipartUploadXML{Part: parts})
	if e != nil {
		t.Fatal(e)
	}
	var done completeMultipartUploadResult
	if e = rs.post(ctx, "copied.pack", "uploadId="+upload, body, &done); e != nil {
		t.Fatal(e)
	}
	completed = true
	copy141Readback(t, rs, "copied.pack", target, info.id)
	moved := remoteStatsDelta(rs.snapshot(), before)
	t.Logf("copy source=%d target=%d copied=%d literal_uploaded=%d readback=%d CPU=%s wall=%s native_id=%s", len(old), len(target), len(prefix), moved.PutBytes, moved.GetBytes, heat93CPU()-cpu, time.Since(at), info.id)
	// Fragmented controls are geometry-only, no unneeded remote operation.
	for _, c := range []struct {
		name string
		keep func(int) bool
	}{
		{"actual-two-runs", func(i int) bool { return i < 96 || i >= 128 && i < 224 }},
		{"leading-dead-two-runs", func(i int) bool { return i >= 32 && i < 128 || i >= 160 && i < 256 }},
		{"fragmented-75pct", func(i int) bool { return i%4 != 3 }},
		{"three-long-runs", func(i int) bool { return i < 80 || i >= 88 && i < 168 || i >= 176 }},
		{"tail-only", func(i int) bool { return i >= 128 }},
	} {
		n, total := copy141Geometry(es, c.keep)
		t.Logf("geometry %s target=%d copyable=%d literal=%d", c.name, total, n, total-n)
	}
}
