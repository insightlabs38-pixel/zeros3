package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeBulkRetainedFrame1771(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := OpenStore(t.TempDir())
	ok(e)
	defer source.Close()
	dest, e := OpenStore(t.TempDir())
	ok(e)
	defer dest.Close()
	ok(source.CreateBucket("fixture"))
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	var descs []syncChunkDescriptor
	seen := map[string]bool{}
	for i := range 192 {
		off := i * 32768
		length := 4096 + (i%8)*4096
		_, e = source.PutObject("fixture", fmt.Sprintf("key-%03d", i), src[off:off+length], "", nil)
		ok(e)
		_, m, e := source.HeadObject("fixture", fmt.Sprintf("key-%03d", i))
		ok(e)
		for _, c := range m.Chunks {
			if !seen[c.SHA256] {
				seen[c.SHA256] = true
				descs = append(descs, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
			}
		}
	}
	if len(descs) < 64 {
		t.Fatal("too few native chunks", len(descs))
	}
	batches := planBulkBatches(descs, bulkPolicyFor())
	batch := batches[0]
	size := bulkFrameSize(bulkKindData, batch)
	creds := Credentials{AccessKeyID: "OWNED1771", SecretAccessKey: "LocalBulkRelayReference"}
	a := httptest.NewServer(NewServer(source, creds, "us-east-1"))
	defer a.Close()
	b := httptest.NewServer(NewServer(dest, creds, "us-east-1"))
	defer b.Close()
	ac := syncClientConfig{Endpoint: a.URL, Creds: creds, Region: "us-east-1"}
	bc := syncClientConfig{Endpoint: b.URL, Creds: creds, Region: "us-east-1"}
	var first bytes.Buffer
	ok(fetchBulkChunksStock1771(t.Context(), ac, batch, nil, &first))
	frame := bytes.Clone(first.Bytes())
	if int64(len(frame)) != size {
		t.Fatal(len(frame), size)
	}
	type errClass struct{ framing, digest, tooLarge, short bool }
	class := func(e error) errClass {
		return errClass{errors.Is(e, errBulkFraming), errors.Is(e, errBulkDigest), errors.Is(e, errBulkTooLarge), errors.Is(e, io.ErrUnexpectedEOF)}
	}
	corruption := bytes.Clone(frame)
	corruption[bulkHeaderLen+bulkDescLen] ^= 1
	trailing := append(bytes.Clone(frame), 1)
	swapped := append([]syncChunkDescriptor(nil), batch...)
	swapped[0], swapped[1] = swapped[1], swapped[0]
	for _, x := range []struct {
		name  string
		data  []byte
		want  []syncChunkDescriptor
		valid bool
	}{
		{"valid", frame, batch, true}, {"short-header", frame[:7], batch, false}, {"short-descriptor", frame[:bulkHeaderLen+5], batch, false}, {"short-payload", frame[:len(frame)-1], batch, false}, {"digest", corruption, batch, false}, {"trailing", trailing, batch, false}, {"order", frame, swapped, false},
	} {
		k1, k2 := bytes.NewBuffer(make([]byte, 0, len(frame)+1)), bytes.NewBuffer(make([]byte, 0, len(frame)+1))
		e1 := readBulkDataStock1771(io.TeeReader(bytes.NewReader(x.data), k1), x.want, nil)
		e2 := readBulkDataInto(bytes.NewReader(x.data), x.want, nil, k2)
		if (e1 == nil) != x.valid || (e2 == nil) != x.valid || class(e1) != class(e2) || !bytes.Equal(k1.Bytes(), k2.Bytes()) {
			t.Fatal(x.name, e1, e2, k1.Len(), k2.Len())
		}
	}
	var emitBuf bytes.Buffer
	emitted := 0
	ok(readBulkDataInto(bytes.NewReader(frame), batch, func(i int, p []byte) error {
		sum := sha256.Sum256(p)
		if hex.EncodeToString(sum[:]) != batch[i].SHA256 {
			t.Fatal("emit")
		}
		emitted++
		return nil
	}, &emitBuf))
	if emitted != len(batch) || !bytes.Equal(emitBuf.Bytes(), frame) {
		t.Fatal("emit fallback")
	}
	for trial := range 3 {
		for _, owned := range []bool{trial%2 == 0, trial%2 != 0} {
			keep := bytes.NewBuffer(make([]byte, 0, bulkFrameCap()))
			runtime.GC()
			var m, n runtime.MemStats
			runtime.ReadMemStats(&m)
			start := time.Now()
			if owned {
				ok(readBulkDataInto(bytes.NewReader(frame), batch, nil, keep))
			} else {
				ok(readBulkDataStock1771(io.TeeReader(bytes.NewReader(frame), keep), batch, nil))
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&n)
			if !bytes.Equal(keep.Bytes(), frame) {
				t.Fatal("raw frame")
			}
			t.Logf("bulk1771 mode=parse trial=%d owned=%t records=%d bytes=%d ns=%d alloc=%d", trial, owned, len(batch), size, elapsed.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
			keep.Reset()
			runtime.GC()
			runtime.ReadMemStats(&m)
			start = time.Now()
			if owned {
				ok(fetchBulkChunks(t.Context(), ac, batch, nil, keep))
			} else {
				ok(fetchBulkChunksStock1771(t.Context(), ac, batch, nil, keep))
			}
			elapsed = time.Since(start)
			runtime.ReadMemStats(&n)
			if !bytes.Equal(keep.Bytes(), frame) {
				t.Fatal("signed frame")
			}
			t.Logf("bulk1771 mode=signed trial=%d owned=%t records=%d bytes=%d ns=%d alloc=%d", trial, owned, len(batch), size, elapsed.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
		}
	}
	// Real native relay on all batches, then independently verify every
	// destination payload. Existing signed upload's transport wait still owns
	// the complete pooled frame until it is safe to release.
	ok(relayBulkChunks(t.Context(), 2, ac, bc, bulkPolicyFor(), descs, "owned local"))
	for _, d := range descs {
		sum, e := decodeHexSHA256(d.SHA256)
		ok(e)
		x, e := source.casRead(sum)
		ok(e)
		y, e := dest.casRead(sum)
		ok(e)
		if !bytes.Equal(x, y) || int64(len(y)) != d.Length {
			t.Fatal(d)
		}
	}
	for _, s := range []*Store{source, dest} {
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
}
func fetchBulkChunksStock1771(ctx context.Context, cfg syncClientConfig, descs []syncChunkDescriptor, emit func(i int, data []byte) error, keep *bytes.Buffer) error {
	req, err := encodeBulkDescriptors(bulkKindFetch, descs)
	if err != nil {
		return err
	}
	resp, err := cfg.signAndDoStream(ctx, http.MethodPost, zeros3BulkFetchPath, req, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return fmt.Errorf("bulk fetch request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bulkStatusError("bulk fetch", resp)
	}
	var body io.Reader = resp.Body
	if keep != nil {
		body = io.TeeReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), keep)
	}
	return readBulkDataStock1771(body, descs, emit)
}

// readBulkData checks that a bulk fetch's frame holds exactly descs and passes each chunk to emit.
func readBulkDataStock1771(body io.Reader, descs []syncChunkDescriptor, emit func(i int, data []byte) error) error {
	br, err := newBulkReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), bulkKindData, bulkBatchLimits)
	if err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	if int(br.left) != len(descs) || br.total != uint64(bulkDescriptorBytes(descs)) {
		return bulkFramingError("bulk fetch response does not describe the requested %d chunks", len(descs))
	}
	scratch := make([]byte, maxSyncChunkBytes)
	for i, d := range descs {
		rec, err := br.next(scratch)
		if err != nil {
			if err == io.EOF {
				err = bulkFramingError("response ended after %d of %d chunks", i, len(descs))
			}
			return fmt.Errorf("bulk fetch response: %w", err)
		}
		if hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {
			return bulkFramingError("bulk fetch response record %d is not the requested chunk %s", i, d.SHA256)
		}
		if emit != nil {
			if err := emit(i, rec.payload); err != nil {
				return err
			}
		}
	}
	if err := br.finish(); err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	return nil
}
