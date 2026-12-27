package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type spoolRun2247 struct {
	w           io.Writer
	h           hash.Hash
	n           int64
	block       bytes.Buffer
	first, last []byte
	refs        []stateBlockRef
	ids         []uint64
	entries     int64
}

func newSpoolRun2247(w io.Writer) (*spoolRun2247, error) {
	x := &spoolRun2247{w: w, h: sha256.New()}
	return x, x.write([]byte(stateRunMagic))
}
func (w *spoolRun2247) write(b []byte) error {
	n, e := w.w.Write(b)
	if n > 0 {
		w.h.Write(b[:n])
		w.n += int64(n)
	}
	if e != nil {
		return e
	}
	if n != len(b) {
		return io.ErrShortWrite
	}
	return nil
}
func (w *spoolRun2247) add(k, v []byte) error {
	if len(k) == 0 || w.last != nil && bytes.Compare(k, w.last) <= 0 {
		return errStateRun
	}
	w.last = append(w.last[:0], k...)
	if w.block.Len() == 0 {
		w.first = bytes.Clone(k)
	}
	var n [binary.MaxVarintLen64]byte
	w.block.Write(n[:binary.PutUvarint(n[:], uint64(len(k)))])
	w.block.Write(k)
	w.block.Write(n[:binary.PutUvarint(n[:], uint64(len(v)))])
	w.block.Write(v)
	if k[0] == 'i' {
		w.ids = append(w.ids, streamHash(k[1:]))
	}
	w.entries++
	if w.block.Len() >= stateBlockBytes {
		return w.endBlock()
	}
	return nil
}
func (w *spoolRun2247) endBlock() error {
	if w.block.Len() == 0 {
		return nil
	}
	b := w.block.Bytes()
	w.refs = append(w.refs, stateBlockRef{off: w.n, size: int64(len(b)), sum: sha256.Sum256(b), first: w.first})
	if e := w.write(b); e != nil {
		return e
	}
	w.block.Reset()
	return nil
}
func (w *spoolRun2247) finish() (r stateRun, err error) {
	if e := w.endBlock(); e != nil {
		return r, e
	}
	if len(w.ids) > 0 {
		slices.Sort(w.ids)
		w.ids = slices.Compact(w.ids)
		set, ok := newStreamSet(w.ids, 1<<40)
		if !ok {
			return r, errStateRun
		}
		y := binary.AppendUvarint(nil, uint64(set.n))
		y = append(append(y, byte(set.p)), set.bits...)
		h := sha256.Sum256(y)
		r.SetAt, r.Set, r.IDs = w.n, hex.EncodeToString(h[:]), int64(len(w.ids))
		if e := w.write(y); e != nil {
			return r, e
		}
	}
	r.IndexAt = w.n
	x := binary.AppendUvarint(nil, uint64(len(w.refs)))
	for _, b := range w.refs {
		x = binary.AppendUvarint(x, uint64(b.size))
		x = append(x, b.sum[:]...)
		x = binary.AppendUvarint(x, uint64(len(b.first)))
		x = append(x, b.first...)
	}
	if e := w.write(x); e != nil {
		return r, e
	}
	isum := sha256.Sum256(x)
	r.Sum, r.Size, r.Index, r.Entries = hex.EncodeToString(w.h.Sum(nil)), w.n, hex.EncodeToString(isum[:]), w.entries
	return r, nil
}
func putSpoolRun2247(ctx context.Context, c *streamStateClient, r stateRun, in io.Reader) (int, error) {
	key := syncObjectPath(c.s.cfg.Bucket, c.runKey(r))
	cfg := c.s.cfg
	resp, data, e := cfg.signAndDo(ctx, http.MethodPost, key+"?uploads", nil, nil)
	if e != nil {
		return 0, e
	}
	if resp.StatusCode != http.StatusOK {
		return 0, nativeError(resp, data)
	}
	var init initiateMultipartUploadResult
	if e = xml.Unmarshal(data, &init); e != nil || init.UploadId == "" {
		return 0, fmt.Errorf("multipart initiation %v", e)
	}
	q := url.QueryEscape(init.UploadId)
	complete := false
	defer func() {
		if !complete {
			cfg.signAndDo(context.Background(), http.MethodDelete, key+"?uploadId="+q, nil, nil)
		}
	}()
	var parts []completedPartXML
	part := make([]byte, 8<<20)
	total := int64(0)
	h := sha256.New()
	for total < r.Size {
		b := part[:min(int64(len(part)), r.Size-total)]
		if _, e := io.ReadFull(in, b); e != nil {
			return len(parts), e
		}
		h.Write(b)
		resp, data, e := cfg.signAndDo(ctx, http.MethodPut, fmt.Sprintf("%s?partNumber=%d&uploadId=%s", key, len(parts)+1, q), b, nil)
		if e != nil {
			return len(parts), e
		}
		if resp.StatusCode != http.StatusOK {
			return len(parts), nativeError(resp, data)
		}
		tag := resp.Header.Get("ETag")
		if tag == "" {
			return len(parts), fmt.Errorf("missing part etag")
		}
		parts = append(parts, completedPartXML{PartNumber: len(parts) + 1, ETag: tag})
		total += int64(len(b))
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != r.Sum {
		return len(parts), errStateRun
	}
	var extra [1]byte
	if n, e := in.Read(extra[:]); n != 0 || e != io.EOF {
		return len(parts), fmt.Errorf("spool source length")
	}
	body, e := xml.Marshal(completeMultipartUploadXML{Part: parts})
	if e != nil {
		return len(parts), e
	}
	resp, data, e = cfg.signAndDo(ctx, http.MethodPost, key+"?uploadId="+q, body, nil)
	if e != nil {
		return len(parts), e
	}
	if resp.StatusCode != http.StatusOK {
		return len(parts), nativeError(resp, data)
	}
	var done completeMultipartUploadResult
	if e = xml.Unmarshal(data, &done); e != nil || done.Key != c.runKey(r) {
		return len(parts), fmt.Errorf("completion response %v", e)
	}
	complete = true
	return len(parts), nil
}

func putSignedSpool2258(ctx context.Context, c *streamStateClient, r stateRun, in io.Reader) (string, error) {
	cfg := c.s.cfg
	key := syncObjectPath(cfg.Bucket, c.runKey(r))
	req, e := http.NewRequestWithContext(ctx, http.MethodPut, strings.TrimRight(cfg.Endpoint, "/")+key, in)
	if e != nil {
		return "", e
	}
	req.ContentLength = r.Size
	if e = signSigV4Request(req, cfg.Creds, cfg.Region, r.Sum, time.Now()); e != nil {
		return "", e
	}
	resp, e := cfg.client().Do(req)
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	b, e := readPeerBody(resp, 64<<10)
	if e != nil {
		return "", e
	}
	if resp.StatusCode != http.StatusOK {
		return "", nativeError(resp, b)
	}
	return resp.Header.Get("ETag"), nil
}
func TestBacklogSignedSpool2258(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	if len(lines) < 300000 {
		t.Fatal("actual source")
	}
	fill := func(add func([]byte, []byte) error) {
		for i := 0; i < 300000; i++ {
			must(add([]byte(fmt.Sprintf("i%08d", i)), binary.AppendUvarint(nil, uint64(i))))
		}
		for i := 0; i < 300000; i++ {
			l := stateLatest{off: int64(i), time: int64(i), del: i%43 == 0, val: lines[i]}
			must(add([]byte(fmt.Sprintf("k%08d", i)), l.encode()))
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("spool2247"))
	cred := Credentials{AccessKeyID: "LOCAL2247", SecretAccessKey: "NativeSpoolState"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	sc, e := newStreamClient(cfg, "s3://spool2247/actual")
	must(e)
	c, e := newStreamStateClient(sc, "run")
	must(e)
	var old stateRun
	var stockTag string
	for rep := 0; rep < 2; rep++ {
		for j := 0; j < 3; j++ {
			arm := (rep + j) % 3
			t.Run(fmt.Sprintf("%d-%d", rep, arm), func(t *testing.T) {
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				peak := before.HeapAlloc
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					tk := time.NewTicker(time.Millisecond)
					defer tk.Stop()
					for {
						select {
						case <-stop:
							return
						case <-tk.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
					}
				}()
				start := time.Now()
				var r stateRun
				var data []byte
				var file *os.File
				if arm == 0 {
					w := newStateRunWriter()
					fill(w.add)
					data, r = w.finish()
				} else {
					file, e = os.CreateTemp(t.TempDir(), "run-*")
					must(e)
					defer file.Close()
					w, e := newSpoolRun2247(file)
					must(e)
					fill(w.add)
					r, e = w.finish()
					must(e)
				}
				elapsed := time.Since(start)
				close(stop)
				wg.Wait()
				runtime.ReadMemStats(&after)
				peak = max(peak, after.HeapAlloc)
				r.Written = 1
				if old.Sum == "" {
					old = r
				} else if r != old {
					t.Fatal("exact run row", r, old)
				}
				var parts int
				var tag string
				uploadStart := time.Now()
				if arm == 0 {
					must(c.putRun(ctx, data, r))
				} else {
					if _, e = file.Seek(0, 0); e != nil {
						t.Fatal(e)
					}
					if arm == 1 {
						parts, e = putSpoolRun2247(ctx, c, r, file)
						must(e)
						if parts < 2 {
							t.Fatal("not actual multipart")
						}
					} else {
						tag, e = putSignedSpool2258(ctx, c, r, file)
						must(e)
						if tag == "" {
							t.Fatal("no ETag")
						}
					}
				}
				uploadTime := time.Since(uploadStart)
				resp, _, e := cfg.signAndDo(ctx, http.MethodHead, syncObjectPath(cfg.Bucket, c.runKey(r)), nil, nil)
				must(e)
				if resp.StatusCode != 200 {
					t.Fatal("head", resp.StatusCode)
				}
				observed := resp.Header.Get("ETag")
				if arm == 0 {
					stockTag = observed
				}
				if arm == 2 && (tag != stockTag || observed != stockTag) {
					t.Fatal("single PUT identity", tag, stockTag, observed)
				}
				h := sha256.New()
				for at := int64(0); at < r.Size; {
					n := min(int64(1<<20), r.Size-at)
					b, _, ok, e := c.get(ctx, c.runKey(r), at, n)
					must(e)
					if !ok || int64(len(b)) != n {
						t.Fatal("native streamed output")
					}
					h.Write(b)
					at += n
				}
				if fmt.Sprintf("%x", h.Sum(nil)) != r.Sum {
					t.Fatal("recipient full run SHA")
				}
				b, _, _, e := c.get(ctx, c.runKey(r), r.IndexAt, r.Size-r.IndexAt)
				must(e)
				ix, e := parseStateRunIndex(r, b)
				must(e)
				if r.IDs > 0 {
					b, _, _, e = c.get(ctx, c.runKey(r), r.SetAt, r.IndexAt-r.SetAt)
					must(e)
					must(ix.parseSet(b))
				}
				t.Logf("actual arm=%d rep=%d entries=%d output=%d parts=%d peak_extra=%d alloc=%d writer_wall=%s upload=%s ETag=%s exact recipient SHA", arm, rep, r.Entries, r.Size, parts, peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed, uploadTime, observed)
			})
		}
	}
	// A short input must not leave a visible object or a live upload.
	bad := old
	bad.Written = 99
	if _, e = putSpoolRun2247(ctx, c, bad, bytes.NewReader([]byte("short"))); e == nil {
		t.Fatal("short source completed")
	}
	short := old
	short.Written = 100
	if _, e = putSignedSpool2258(ctx, c, short, bytes.NewReader([]byte("short"))); e == nil {
		t.Fatal("short signed single completed")
	}
	if _, _, ok, e := c.get(ctx, c.runKey(short), 0, -1); e != nil || ok {
		t.Fatal("short signed single visible", ok, e)
	}
	up, e := s.ListMultipartUploads("spool2247", "", "", "", "", 1000)
	must(e)
	if len(up.uploads) != 0 {
		t.Fatal("abandoned uploads", up)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
