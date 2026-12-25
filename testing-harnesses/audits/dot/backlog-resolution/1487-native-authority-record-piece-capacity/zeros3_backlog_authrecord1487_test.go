package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAuthRecordNative1487(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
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
	for _, n := range []int{1, 8, 64, 512, 4096, 8192} {
		// Native exact committed pin body over distinct source-derived 4KiB pieces.
		body := make([]byte, n*4096)
		sink := s.newComponentSink()
		var pieces []authPiece
		for i := 0; i < n; i++ {
			p := body[i*4096 : (i+1)*4096]
			off := (i*97771 + n*37) % (len(raw) - 4096)
			copy(p, raw[off:off+4096])
			binary.LittleEndian.PutUint32(p, uint32(i))
			h := sha256.Sum256(p)
			if e = sink.add(h, p); e != nil {
				t.Fatal(e)
			}
			pieces = append(pieces, authPiece{SHA: h, Len: 4096})
		}
		if e = sink.Flush(); e != nil {
			t.Fatal(e)
		}
		sink.Abort()
		r := &authRecord{SHA: sha256.Sum256(body), Size: int64(len(body)), Gen: 1, Form: authFormPin, Pieces: pieces}
		ps := s.newAuthProofSet()
		_, _, e = ps.prove(context.Background(), r, nil, 0, nil)
		ps.close()
		if e != nil {
			t.Fatal(e)
		}
		if e = s.authPublish(r); e != nil {
			t.Fatal(e)
		}
		active, e := s.authLoad(r.SHA)
		if e != nil || active == nil {
			t.Fatal(e)
		}
		wire, e := active.marshal()
		if e != nil {
			t.Fatal(e)
		}
		for rep := 0; rep < 6; rep++ {
			for _, cand := range []bool{rep%2 == 1, rep%2 == 0} {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				var got *authRecord
				for j := 0; j < 32; j++ {
					if cand {
						got, e = unmarshalAuthRecord(wire)
					} else {
						got, e = stockAuthRecord1487(wire)
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&m1)
				out, e := got.marshal()
				if e != nil || !bytes.Equal(out, wire) {
					t.Fatal("wire mismatch", e)
				}
				// Explicit scratch ownership of complete parsed fields after caller overwrite.
				owned := append([]byte(nil), wire...)
				x, e := unmarshalAuthRecord(owned)
				if e != nil {
					t.Fatal(e)
				}
				clear(owned)
				out, e = x.marshal()
				if e != nil || !bytes.Equal(out, wire) {
					t.Fatal("borrowed wire", e)
				}
				t.Logf("authrecord1487 rows=%d frame=%d candidate=%t rep=%d ms=%.3f alloc=%d", n, len(wire), cand, rep, float64(elapsed.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
		// Real full closure input/output, not direct serialized fixtures.
		var buf bytes.Buffer
		if e = s.ExportAuthorityClosure(r.SHA, &buf); e != nil {
			t.Fatal(e)
		}
		target, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = target.ImportAuthorityClosure(bytes.NewReader(buf.Bytes())); e != nil {
			t.Fatal(e)
		}
		ctx := target.newAuthCtx()
		b, _, e := ctx.body(r.SHA, r.Size, 1)
		if e != nil {
			t.Fatal(e)
		}
		out := make([]byte, len(body))
		k, e := b.ReadAt(out, 0)
		ctx.close()
		if e != nil || k != len(out) || !bytes.Equal(out, body) {
			t.Fatal("full closure read", k, e)
		}
		v, e := target.Verify(true)
		if e != nil || !v.OK() {
			t.Fatalf("target verify %+v %v", v, e)
		}
		target.Close()
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("source verify %+v %v", v, e)
	}
	fmt.Println("native exact full closure and owned parse passed")
}
