package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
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
type lr1188Reader struct {
	state uint64
	rem   int64
	block []byte
	pos   int
}

func (r *lr1188Reader) Read(p []byte) (int, error) {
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

func lr1188CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestLR1188PacedPeerTransport(t *testing.T) {
	srv, _, cfg, closeOne := newSnapshotTestServer(t, "b")
	defer closeOne()
	ctx, cancel := context.WithTimeout(t.Context(), 120*time.Second)
	defer cancel()
	s := srv.store
	for _, key := range []string{"distinct", "repeat"} {
		func() {
			defer s.beginOp()()
			size := int64(64 << 20)
			r := &lr1188Reader{state: 23470407, rem: size}
			if key == "repeat" {
				r.block = genRandomBytes(985688, 128<<10)
			}
			in, e := s.ingestStream(r, true, ingestOptions{size: size, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, in, "application/octet-stream", map[string]string{"test": "<&é\u2028"}, putCondition{})
			mustOK(t, e)
		}()
	}
	var mode, mbps, written atomic.Int64
	type gzOut struct {
		b bytes.Buffer
		w *gzip.Writer
	}
	pool := sync.Pool{New: func() any {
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
			out.Header()[name] = slicesCloneLR1188(values)
		}
		payload := snap.Body.Bytes()
		arm, rate := mode.Load(), mbps.Load()
		if snap.Code == http.StatusOK {
			switch arm {
			case 1:
				out.Header().Del("Content-Length")
			case 2:
				if !bytes.Contains([]byte(r.Header.Get("Accept-Encoding")), []byte("gzip")) {
					out.WriteHeader(500)
					return
				}
				x := pool.Get().(*gzOut)
				defer pool.Put(x)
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
	req, e := json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version: nativeBatchVersion, Items: []nativeBatchObject{
		{Bucket: "b", Key: "distinct"}, {Bucket: "b", Key: "repeat"}, {Bucket: "b", Key: "distinct"}, {Bucket: "b", Key: "repeat"},
	}})
	mustOK(t, e)
	r, stock, e := cfg.signAndDo(ctx, http.MethodPost, nativeBatchDescribe, req, nil)
	mustOK(t, e)
	if r.StatusCode != 200 || len(stock) < 200<<10 {
		t.Fatal("bad native stock fixture")
	}
	want := sha256.Sum256(stock)
	for _, rate := range []int64{100, 1000} {
		mbps.Store(rate)
		for round := -1; round < 4; round++ {
			for k := range 4 {
				arm := (round + k + 4) % 4
				m := int64(arm)
				if arm == 3 {
					m = 0
				}
				mode.Store(m)
				written.Store(0)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, start := lr1188CPU(t), time.Now()
				res, raw, e := paced.signAndDo(ctx, http.MethodPost, nativeBatchDescribe, req, nil)
				wall := time.Since(start).Nanoseconds()
				cpu = lr1188CPU(t) - cpu
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if res.StatusCode != 200 || res.ProtoMajor != 2 || sha256.Sum256(raw) != want {
					t.Fatal("signed wire bytes differ after decoding")
				}
				wire := written.Load()
				if m == 0 && (res.ContentLength != int64(len(stock)) || wire != int64(len(stock)) || res.Uncompressed) ||
					m == 1 && (res.ContentLength != -1 || wire != int64(len(stock)) || res.Uncompressed) ||
					m == 2 && (res.ContentLength != -1 || wire >= int64(len(stock)) || !res.Uncompressed) {
					t.Fatalf("unexpected HTTP receiver shape arm=%d len=%d wire=%d auto=%t", arm, res.ContentLength, wire, res.Uncompressed)
				}
				if round >= 0 {
					t.Logf("LR1188 rate=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d", rate, round, arm, wire, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		}
	}
}
func slicesCloneLR1188(v []string) []string { return append([]string(nil), v...) }
