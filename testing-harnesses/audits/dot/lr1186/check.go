package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"
)

// A deterministic streaming generator for high-entropy distinct chunks.
// In repeat mode, use the fixed block instead of generating new bytes.
type lr1186Reader struct {
	state uint64
	rem   int64
	block []byte
	pos   int
}

func (r *lr1186Reader) Read(p []byte) (int, error) {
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

func TestLR1186PeerCompressibility(t *testing.T) {
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	server := httptest.NewUnstartedServer(srv)
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	cfg.Endpoint, cfg.HTTPClient = server.URL, server.Client()
	ctx, cancel := context.WithTimeout(t.Context(), 120*time.Second)
	defer cancel()
	s := srv.store
	keys := []string{"distinct", "repeat"}
	for j, key := range keys {
		size := int64(64 << 20)
		r := &lr1186Reader{state: 998991, rem: size}
		if j == 1 {
			r.block = genRandomBytes(98777, 128<<10)
		}
		func() {
			defer s.beginOp()()
			in, e := s.ingestStream(r, true, ingestOptions{size: size, overlapFlush: true})
			mustOK(t, e)
			_, e = s.commitIngested("b", key, in, "application/octet-stream", map[string]string{"key": key, "escape": "<&é\u2028"}, putCondition{})
			mustOK(t, e)
		}()
		q := url.Values{"bucket": {"b"}, "key": {key}}
		response, raw, e := cfg.signAndDo(ctx, http.MethodGet, zeros3SyncObjectPath+"?"+q.Encode(), nil, nil)
		mustOK(t, e)
		if response.StatusCode != 200 || response.ProtoMajor != 2 {
			t.Fatal("wrong signed issuer")
		}
		var desc syncObjectDescriptor
		mustOK(t, json.Unmarshal(raw, &desc))
		if desc.Key != key || desc.Size != size || len(desc.Chunks) < 400 {
			t.Fatal("wrong real object")
		}
		distinct := map[string]bool{}
		for _, c := range desc.Chunks {
			distinct[c.SHA256] = true
		}
		if key == "distinct" && len(distinct)*10 < len(desc.Chunks)*9 || key == "repeat" && len(distinct)*3 > len(desc.Chunks) {
			t.Fatalf("wrong distinct geometry %d / %d", len(distinct), len(desc.Chunks))
		}
		t.Logf("LR1186 key=%s refs=%d unique=%d", key, len(desc.Chunks), len(distinct))
		lr1186Measure(t, "v1-"+key, raw)
	}
	var req nativeBatchEnvelope[nativeBatchObject]
	req.Version = nativeBatchVersion
	for j := range 4 {
		key := keys[j%len(keys)]
		req.Items = append(req.Items, nativeBatchObject{Bucket: "b", Key: key})
	}
	body, e := json.Marshal(req)
	mustOK(t, e)
	r, data, e := cfg.signAndDo(ctx, http.MethodPost, nativeBatchDescribe, body, nil)
	mustOK(t, e)
	if r.StatusCode != 200 || r.ProtoMajor != 2 {
		t.Fatal("wrong batch")
	}
	var env nativeBatchEnvelope[nativeBatchItem]
	mustOK(t, json.Unmarshal(data, &env))
	if len(env.Items) != len(req.Items) {
		t.Fatal("wrong batch count")
	}
	lr1186Measure(t, "v3-mixed", data)
}
func lr1186Measure(t *testing.T, label string, plain []byte) {
	t.Helper()
	want := sha256.Sum256(plain)
	for _, level := range []int{gzip.HuffmanOnly, gzip.BestSpeed, gzip.DefaultCompression} {
		var b bytes.Buffer
		w, e := gzip.NewWriterLevel(&b, level)
		mustOK(t, e)
		var enc, dec []int64
		wire := 0
		dst := make([]byte, 0, len(plain)+512)
		for round := -1; round < 11; round++ {
			b.Reset()
			w.Reset(&b)
			start := time.Now()
			_, e = w.Write(plain)
			mustOK(t, e)
			mustOK(t, w.Close())
			writeNS := time.Since(start).Nanoseconds()
			if round != -1 && wire != b.Len() {
				t.Fatal("nondeterministic compressed size")
			}
			wire = b.Len()
			start = time.Now()
			r, e := gzip.NewReader(bytes.NewReader(b.Bytes()))
			mustOK(t, e)
			d := bytes.NewBuffer(dst[:0])
			_, e = d.ReadFrom(io.LimitReader(r, int64(len(plain))+1))
			mustOK(t, e)
			mustOK(t, r.Close())
			readNS := time.Since(start).Nanoseconds()
			if len(d.Bytes()) != len(plain) || sha256.Sum256(d.Bytes()) != want {
				t.Fatal("roundtrip not exact")
			}
			if round >= 0 {
				enc = append(enc, writeNS)
				dec = append(dec, readNS)
			}
		}
		slices.Sort(enc)
		slices.Sort(dec)
		n := enc[len(enc)/2] + dec[len(dec)/2]
		t.Logf("LR1186 case=%s level=%d plain=%d wire=%d enc_ns=%d dec_ns=%d serial_break_even_mbit=%s",
			label, level, len(plain), wire, enc[len(enc)/2], dec[len(dec)/2], fmt.Sprintf("%.2f", float64(len(plain)-wire)*8000/float64(n)))
	}
}
