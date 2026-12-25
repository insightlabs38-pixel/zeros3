package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type manifest1198 struct {
	id  string
	sum [32]byte
	raw []byte
}

func validate1198(m manifest1198, b []byte) error {
	if sha256.Sum256(b) != m.sum || !bytes.Equal(b, m.raw) {
		return fmt.Errorf("exact healthy manifest digest")
	}
	var x manifestV1
	var e error
	if isPagedManifest(b) {
		x, _, e = decodePagedManifest(b, false, true, nil)
	} else {
		e = unmarshalManifest(b, &x)
	}
	if e != nil || x.ManifestUUID != m.id {
		return fmt.Errorf("exact healthy manifest identity: %v", e)
	}
	return nil
}
func TestBacklogManifestBatch1198(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1198_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("source", e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	avail, total, e := statfsSpace(dir)
	if e != nil || avail < 2*spaceFloorAuto(total)+(32<<20) {
		t.Fatal("actual fixture headroom", avail, total, e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var items []manifest1198
	take := func(key string) {
		obj, e := s.lookupObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.loadManifestBytes(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		m := manifest1198{obj.manifestUUID, obj.manifestSHA256, bytes.Clone(b)}
		if e = validate1198(m, b); e != nil {
			t.Fatal(e)
		}
		items = append(items, m)
	}
	put := func(key string, b []byte) {
		end := s.beginOp()
		defer end()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 512; i++ {
		k := fmt.Sprintf("obj-%04d", i)
		n := 1024 * (1 + i%16)
		off := i * 4096
		put(k, raw[off:off+n])
		take(k)
	}
	put("wide-source", raw[:4<<20])
	take("wide-source")
	for i := 0; i < 4; i++ {
		var ranges []ComposeRange
		var want []byte
		src := 0
		length := int64(4096)
		for j := 0; j < 640; j++ {
			off := int64((j+i*37)%1024) * length
			ranges = append(ranges, ComposeRange{Source: &src, Offset: off, Length: &length})
			want = append(want, raw[off:off+length]...)
		}
		key := fmt.Sprintf("wide-%02d", i)
		size := int64(len(want))
		_, e = s.Compose(context.Background(), ComposeRequest{Version: 2, Bucket: "b", Key: key, Sources: []ComposeSource{{Bucket: "b", Key: "wide-source"}}, Ranges: ranges, Size: &size, SHA256: fmt.Sprintf("%x", sha256.Sum256(want)), CutAtRanges: true})
		if e != nil {
			t.Fatal(e)
		}
		take(key)
		_, m, e := s.HeadObject("b", key)
		if e != nil || m.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(want)) {
			t.Fatal("native composed healthy root", e)
		}
	}
	totalBytes, maxRecord, paged := 0, 0, 0
	for _, m := range items {
		totalBytes += len(m.raw)
		maxRecord = max(maxRecord, len(m.raw))
		if isPagedManifest(m.raw) {
			paged++
		}
	}
	t.Logf("manifest1198 geometry records=%d raw=%d max_record=%d paged=%d", len(items), totalBytes, maxRecord, paged)
	creds := Credentials{AccessKeyID: "LOCAL1198TESTACCESS", SecretAccessKey: "LocalOnlyManifestBatch1198DummySecret"}
	srv := NewServer(s, creds, "us-east-1")
	var delay, calls, uri atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			calls.Add(1)
			uri.Add(int64(len(r.URL.RequestURI())))
			time.Sleep(time.Duration(delay.Load()))
		}
		srv.ServeHTTP(w, r)
	}))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
	for _, workers := range []int{8, 16} {
		for _, ms := range []int64{0, 8} {
			delay.Store(ms * int64(time.Millisecond))
			calls.Store(0)
			uri.Store(0)
			start := time.Now()
			var next atomic.Int64
			errCh := make(chan error, workers)
			var wg sync.WaitGroup
			for range workers {
				wg.Go(func() {
					for {
						i := int(next.Add(1) - 1)
						if i >= len(items) {
							return
						}
						m := items[i]
						b, e := fetchRepairManifest(context.Background(), cfg, m.id, m.sum)
						if e == nil {
							e = validate1198(m, b)
						}
						if e != nil {
							errCh <- e
							return
						}
					}
				})
			}
			wg.Wait()
			close(errCh)
			for e := range errCh {
				t.Fatal("healthy authorized fetch", e)
			}
			t.Logf("manifest1198 workers=%d delay_ms=%d calls=%d uri_bytes=%d body_bytes=%d elapsed_ns=%d", workers, ms, calls.Load(), uri.Load(), totalBytes, time.Since(start).Nanoseconds())
		}
	}
	// Independent bounded local frame reference; no native wire endpoint or repair action.
	for _, capRecords := range []int{16, 64, 256} {
		const maxBatch = 4 << 20
		var framed, batchBytes, batchCount, peak int
		start := time.Now()
		for at := 0; at < len(items); {
			end := at
			sum := 0
			for end < len(items) && end-at < capRecords {
				m := items[end]
				n := len(m.raw) + len(m.id) + 32 + 20
				if end > at && sum+n > maxBatch {
					break
				}
				sum += n
				end++
			}
			file, e := os.CreateTemp(dir, "reference-batch-")
			if e != nil {
				t.Fatal(e)
			}
			w := bufio.NewWriter(file)
			for _, m := range items[at:end] {
				header := binary.AppendUvarint(nil, uint64(len(m.id)))
				header = append(header, m.id...)
				header = append(header, m.sum[:]...)
				header = binary.AppendUvarint(header, uint64(len(m.raw)))
				if _, e = w.Write(header); e != nil {
					t.Fatal(e)
				}
				if _, e = w.Write(m.raw); e != nil {
					t.Fatal(e)
				}
				framed += len(header) + len(m.raw)
			}
			if e = w.Flush(); e != nil {
				t.Fatal(e)
			}
			if _, e = file.Seek(0, 0); e != nil {
				t.Fatal(e)
			}
			r := bufio.NewReader(file)
			for _, m := range items[at:end] {
				n, e := binary.ReadUvarint(r)
				if e != nil || n != uint64(len(m.id)) {
					t.Fatal("exact ID framing", e)
				}
				id := make([]byte, n)
				if _, e = io.ReadFull(r, id); e != nil || string(id) != m.id {
					t.Fatal("exact ID", e)
				}
				var sum [32]byte
				if _, e = io.ReadFull(r, sum[:]); e != nil || sum != m.sum {
					t.Fatal("exact digest", e)
				}
				n, e = binary.ReadUvarint(r)
				if e != nil || n != uint64(len(m.raw)) {
					t.Fatal("exact length", e)
				}
				b := make([]byte, n)
				peak = max(peak, len(b))
				if _, e = io.ReadFull(r, b); e != nil {
					t.Fatal(e)
				}
				if e = validate1198(m, b); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = r.ReadByte(); e != io.EOF {
				t.Fatal("exact complete framing", e)
			}
			file.Close()
			os.Remove(file.Name())
			batchBytes += sum
			batchCount++
			at = end
		}
		t.Logf("manifest1198 batch_cap=%d batches=%d raw=%d framed=%d modeled_bound=%d peak_body=%d local_io_ns=%d", capRecords, batchCount, totalBytes, framed, batchBytes, peak, time.Since(start).Nanoseconds())
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("healthy source deep", e, vr.Issues)
	}
}
