package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
	"time"
)

func lr118GroupPrice(t *testing.T, family string, pages []lr118Page) {
	t.Helper()
	for _, limit := range []int{16 << 10, 64 << 10, 256 << 10} {
		var zipped bytes.Buffer
		w, e := flate.NewWriter(&zipped, flate.DefaultCompression)
		if e != nil {
			t.Fatal(e)
		}
		var raw []byte
		var pending []lr118Page
		keep, blocks, rawBytes, packedBytes := 0, 0, 0, 0
		var isolatedWire, isolatedDecoded int64
		var encNanos, decNanos int64
		flush := func() {
			if len(pending) == 0 {
				return
			}
			blocks++
			rawBytes += len(raw)
			zipped.Reset()
			w.Reset(&zipped)
			at := time.Now()
			if _, e = w.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			encNanos += time.Since(at).Nanoseconds()
			n := len(raw)
			if (zipped.Len()+8)*100 <= 95*len(raw) {
				n = zipped.Len() + 8
				keep++
				at = time.Now()
				r := flate.NewReader(bytes.NewReader(zipped.Bytes()))
				got, e := io.ReadAll(io.LimitReader(r, int64(max(limit, metaPageLimit))+1))
				r.Close()
				decNanos += time.Since(at).Nanoseconds()
				if e != nil || !bytes.Equal(got, raw) {
					t.Fatal("group bytes changed", e)
				}
				off := 0
				for _, p := range pending {
					if sha256.Sum256(got[off:off+len(p.data)]) != p.sum {
						t.Fatal("group page hash changed")
					}
					off += len(p.data)
				}
			}
			packedBytes += n
			isolatedWire += int64(n) * int64(len(pending))
			isolatedDecoded += int64(len(raw)) * int64(len(pending))
			raw = raw[:0]
			pending = pending[:0]
		}
		for _, p := range pages {
			if len(p.data) > limit {
				flush()
				raw = append(raw, p.data...)
				pending = append(pending, p)
				flush()
				continue
			}
			if len(raw)+len(p.data) > limit {
				flush()
			}
			raw = append(raw, p.data...)
			pending = append(pending, p)
		}
		flush()
		fmt.Printf("LR118GROUP %s %d %d %d %d %d %d %d %d %d %d\n", family, limit, len(pages), blocks, keep, rawBytes, packedBytes, isolatedWire, isolatedDecoded, encNanos, decNanos)
	}
}
