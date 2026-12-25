package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// Reference: reassemble one canonical bulk frame exclusively from individually
// verified native records. Only a replay-safe transport truncation may keep
// that prefix; a framing, digest or application error returns immediately.
// If end-of-response validation failed after the final record, fetch that
// final record again and require its exact response ending.
func br404Legacy(ctx context.Context, src, dst syncClientConfig, want []syncChunkDescriptor) error {
	size := bulkFrameSize(bulkKindData, want)
	release, e := bulkBudget.acquire(ctx, size)
	if e != nil {
		return e
	}
	defer release()
	buf := getBulkFrame(size)
	defer putBulkFrame(buf)
	frame := bytes.NewBuffer(buf)
	for attempt := 1; ; attempt++ {
		frame.Reset()
		e = fetchBulkChunks(ctx, src, want, nil, frame)
		if e == nil {
			break
		}
		if !peerCutShort(e) || attempt >= peerAttempts || !peerBackoff(ctx, attempt) {
			return e
		}
	}
	return uploadBulkFrame(ctx, dst, frame.Bytes())
}

type br400Writer struct {
	http.ResponseWriter
	n      *atomic.Int64
	left   int64
	cut    bool
	endCut bool
}

func (w *br400Writer) WriteHeader(code int) {
	if w.endCut {
		n, e := strconv.ParseInt(w.Header().Get("Content-Length"), 10, 64)
		if e == nil && n > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(n+1, 10))
		}
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *br400Writer) Write(p []byte) (int, error) {
	if w.cut && w.left <= 0 {
		return 0, io.ErrClosedPipe
	}
	if w.cut && int64(len(p)) > w.left {
		n, e := w.ResponseWriter.Write(p[:w.left])
		w.n.Add(int64(n))
		w.left -= int64(n)
		if e != nil {
			return n, e
		}
		return n, io.ErrClosedPipe
	}
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	if w.cut {
		w.left -= int64(n)
	}
	return n, e
}
func (w *br400Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func TestBacklogBulkResume404(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	data = data[1<<20 : 3<<20] // actual compressed/uncompressed native executable bytes
	source, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer source.Close()
	ps, e := source.authWritePieces(context.Background(), data)
	if e != nil {
		t.Fatal(e)
	}
	var want []syncChunkDescriptor
	var joined []byte
	seen := map[[32]byte]bool{}
	for _, p := range ps {
		if seen[p.SHA] {
			continue
		}
		seen[p.SHA] = true
		want = append(want, syncChunkDescriptor{SHA256: hex.EncodeToString(p.SHA[:]), Length: p.Len})
		b, e := source.casRead(p.SHA)
		if e != nil {
			t.Fatal(e)
		}
		joined = append(joined, b...)
	}
	total := bulkFrameSize(bulkKindData, want)
	if len(want) < 8 {
		t.Fatal("actual native chunk count", len(want))
	}
	creds := Credentials{"owned-bulk-fixture", "local-generated-key"}
	for _, fraction := range []int{0, 25, 75, 95, 100, 101} {
		for _, resume := range []bool{false, true} {
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			handler := NewServer(source, creds, "us-east-1")
			var fetches, read atomic.Int64
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == zeros3BulkFetchPath {
					call := fetches.Add(1)
					wrapper := &br400Writer{ResponseWriter: w, n: &read, cut: call == 1 && fraction < 100, endCut: call == 1 && fraction == 101, left: total * int64(fraction) / 100}
					handler.ServeHTTP(wrapper, r)
					return
				}
				handler.ServeHTTP(w, r)
			}))
			to := httptest.NewServer(NewServer(dst, creds, "us-east-1"))
			sc := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
			dc := syncClientConfig{Endpoint: to.URL, Creds: creds, Region: "us-east-1"}
			at := time.Now()
			if resume {
				e = relayBulkChunks(context.Background(), 1, sc, dc, bulkPolicy{maxRecords: len(want), targetBytes: bulkDescriptorBytes(want)}, want, "owned fixture")
			} else {
				e = br404Legacy(context.Background(), sc, dc, want)
			}
			wall := time.Since(at)
			ts.Close()
			to.Close()
			if e != nil {
				t.Fatal("transport resume", fraction, resume, e)
			}
			if fraction != 100 && fetches.Load() < 2 {
				t.Fatal("expected transport retry")
			}
			for _, d := range want {
				sum, _ := decodeHexSHA256(d.SHA256)
				got, e := dst.casRead(sum)
				old, oe := source.casRead(sum)
				if e != nil || oe != nil || !bytes.Equal(got, old) {
					t.Fatal("exact actual destination piece", d.SHA256, e, oe)
				}
			}
			// Now publish the verified actual logical body as an ordinary object
			// and re-open it through native serving/deep verification.
			if e = dst.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := dst.beginOp()
			ing, e := dst.ingestStream(bytes.NewReader(joined), true, ingestOptions{size: int64(len(joined))})
			if e != nil {
				done()
				t.Fatal(e)
			}
			if _, e = dst.commitIngested("b", "object", ing, "application/octet-stream", nil, putCondition{}); e != nil {
				done()
				t.Fatal(e)
			}
			done()
			dstDir := dst.root
			if e = dst.Close(); e != nil {
				t.Fatal(e)
			}
			dst, e = OpenStore(dstDir)
			if e != nil {
				t.Fatal(e)
			}
			_, m, e := dst.headServed("b", "object")
			if e != nil {
				t.Fatal(e)
			}
			p, e := dst.readServedRange(m, 0, int64(len(joined)))
			if e != nil || !bytes.Equal(p, joined) {
				t.Fatal("exact destination root", e)
			}
			vr, e := dst.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal(e, vr.Issues)
			}
			dst.Close()
			t.Logf("owned_local_cut_fraction=%d native_resume_prefix=%t native_chunks=%d full_frame=%d source_fetches=%d source_response_bytes=%d wall=%v exact_destination=true", fraction, resume, len(want), total, fetches.Load(), read.Load(), wall)
		}
	}
}
