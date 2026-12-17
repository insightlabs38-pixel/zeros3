package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// A deterministic streaming generator for high-entropy distinct chunks.
// In repeat mode, use the fixed block instead of generating new bytes.
type lr1194Reader struct {
	state uint64
	rem   int64
	block []byte
	pos   int
}

func (r *lr1194Reader) Read(p []byte) (int, error) {
	if r.rem == 0 {
		return 0, io.EOF
	}
	n := int(min(r.rem, int64(len(p))))
	if len(r.block) != 0 {
		for j := 0; j < n; {
			k := copy(p[j:n], r.block[r.pos:])
			j += k
			r.pos = (r.pos + k) % len(r.block)
		}
	} else {
		for j := 0; j < n; {
			r.state ^= r.state << 13
			r.state ^= r.state >> 7
			r.state ^= r.state << 17
			var word [8]byte
			binary.LittleEndian.PutUint64(word[:], r.state)
			j += copy(p[j:n], word[:])
		}
	}
	r.rem -= int64(n)
	return n, nil
}

func lr1194CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestLR1194PacedPeerTransport(t *testing.T) {
	srv, _, cfg, closeOne := newSnapshotTestServer(t, "b")
	defer closeOne()
	ctx, cancel := context.WithTimeout(t.Context(), 120*time.Second)
	defer cancel()
	s := srv.store
	keys := []string{"one", "two", "three"}
	for i, key := range keys {
		func() {
			defer s.beginOp()()
			size := int64(64 << 20)
			if i == 1 {
				size = 32 << 20
			}
			reader := &lr1194Reader{state: uint64(995384 + 97103*i), rem: size}
			put, e := s.ingestStream(reader, true, ingestOptions{size: size, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, put, "application/octet-stream", map[string]string{"test": "<&é\u2028"}, putCondition{})
			mustOK(t, e)
		}()
	}
	var mode, mbps, written atomic.Int64
	type gzOut struct {
		b bytes.Buffer
		w *gzip.Writer
	}
	var poolCreates atomic.Int64
	var locked sync.Mutex
	held := &gzOut{}
	held.w, _ = gzip.NewWriterLevel(&held.b, gzip.BestSpeed)
	pool := sync.Pool{New: func() any {
		poolCreates.Add(1)
		x := &gzOut{}
		x.w, _ = gzip.NewWriterLevel(&x.b, gzip.BestSpeed)
		return x
	}}
	rr := http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		if r.URL.Path != nativeBatchDescribe {
			srv.ServeHTTP(out, r)
			return
		}
		snap := httptest.NewRecorder()
		// Real signed validation and description before codec/meter. Both
		// candidate and control pay the same authorized batch capture cost.
		srv.ServeHTTP(snap, r)
		for name, values := range snap.Header() {
			out.Header()[name] = slicesCloneLR1194(values)
		}
		payload := snap.Body.Bytes()
		arm, rate := mode.Load(), mbps.Load()
		if snap.Code == http.StatusOK {
			switch arm {
			case 1:
				out.Header().Del("Content-Length")
			case 2, 3:
				if !bytes.Contains([]byte(r.Header.Get("Accept-Encoding")), []byte("gzip")) {
					out.WriteHeader(500)
					return
				}
				var x *gzOut
				if arm == 2 {
					x = pool.Get().(*gzOut)
					defer pool.Put(x)
				} else {
					locked.Lock()
					defer locked.Unlock()
					x = held
				}
				x.b.Reset()
				x.w.Reset(&x.b)
				if _, e := x.w.Write(payload); e != nil {
					out.WriteHeader(500)
					return
				}
				if e := x.w.Close(); e != nil {
					out.WriteHeader(500)
					return
				}
				payload = x.b.Bytes()
				out.Header().Set("Content-Encoding", "gzip")
				out.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			default:
				out.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			}
		}
		written.Add(int64(len(payload)))
		out.WriteHeader(snap.Code)
		if arm == 1 {
			if f, ok := out.(http.Flusher); ok {
				f.Flush()
			}
		}
		start := time.Now()
		for sent := 0; sent < len(payload); {
			after := min(len(payload), sent+(16<<10))
			limit := start.Add(time.Duration(int64(after) * 8000 / max(rate, 1)))
			if rest := time.Until(limit); rest > 0 {
				time.Sleep(rest)
			}
			n, e := out.Write(payload[sent:after])
			if e != nil || n != after-sent {
				return
			}
			sent = after
		}
	})
	h2 := httptest.NewUnstartedServer(rr)
	h2.EnableHTTP2 = true
	h2.StartTLS()
	defer h2.Close()
	paced := cfg
	paced.Endpoint, paced.HTTPClient = h2.URL, h2.Client()
	items := make([]nativeBatchObject, len(keys))
	for i, k := range keys {
		items[i] = nativeBatchObject{Bucket: "b", Key: k}
	}
	req, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: items})
	mustOK(t, e)
	r, stock, e := cfg.signAndDo(ctx, http.MethodPost, nativeBatchDescribe, req, nil)
	mustOK(t, e)
	if r.StatusCode != 200 || len(stock) < 200<<10 {
		t.Fatal("bad native stock fixture")
	}
	var parsed nativeBatchEnvelope[nativeBatchItem]
	mustOK(t, json.Unmarshal(stock, &parsed))
	if len(parsed.Items) != len(keys) {
		t.Fatal("wrong disjoint fixture count")
	}
	seen := map[string]bool{}
	total := 0
	for i, it := range parsed.Items {
		var item syncObjectDescriptor
		mustOK(t, json.Unmarshal(it.Body, &item))
		if it.Status != 200 || item.Key != keys[i] {
			t.Fatal("wrong disjoint fixture key")
		}
		for _, ref := range item.Chunks {
			seen[ref.SHA256] = true
			total++
		}
	}
	if total == 0 || len(seen)*100 < total*97 {
		t.Fatalf("digest references not disjoint: %d / %d", len(seen), total)
	}
	t.Logf("LR1194 disjoint=%d refs=%d body=%d", len(seen), total, len(stock))
	want := sha256.Sum256(stock)
	for _, rate := range []int64{100, 400, 1000} {
		mbps.Store(rate)
		for round := -1; round < 4; round++ {
			for k := range 5 {
				arm := (round + k + 5) % 5
				m := int64(arm)
				if arm == 4 {
					m = 0
				}
				mode.Store(m)
				written.Store(0)
				starts := poolCreates.Load()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, start := lr1194CPU(t), time.Now()
				res, raw, e := paced.signAndDo(ctx, http.MethodPost, nativeBatchDescribe, req, nil)
				wall := time.Since(start).Nanoseconds()
				cpu = lr1194CPU(t) - cpu
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if res.StatusCode != 200 || res.ProtoMajor != 2 || sha256.Sum256(raw) != want {
					t.Fatal("signed wire bytes differ after decoding")
				}
				wire := written.Load()
				if m == 0 && (res.ContentLength != int64(len(stock)) || wire != int64(len(stock)) || res.Uncompressed) ||
					m == 1 && (res.ContentLength != -1 || wire != int64(len(stock)) || res.Uncompressed) ||
					(m == 2 || m == 3) && (res.ContentLength != -1 || wire >= int64(len(stock)) || !res.Uncompressed) {
					t.Fatalf("unexpected HTTP receiver shape arm=%d len=%d wire=%d auto=%t", arm, res.ContentLength, wire, res.Uncompressed)
				}
				if round >= 0 {
					t.Logf("LR1194 rate=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d writer_new=%d", rate, round, arm, wire, b.TotalAlloc-a.TotalAlloc, cpu, wall, poolCreates.Load()-starts)
				}
			}
		}
	}
	for arm := range 4 {
		mode.Store(int64(arm))
		written.Store(0)
		res, raw, e := paced.signAndDoLimit(ctx, http.MethodPost, nativeBatchDescribe, req, nil, int64(len(stock)-1))
		if !errors.Is(e, errPeerResponseTooLarge) || res != nil || raw != nil {
			t.Fatalf("reader cap changed in arm %d: %v", arm, e)
		}
	}
}
func slicesCloneLR1194(v []string) []string { return append([]string(nil), v...) }
