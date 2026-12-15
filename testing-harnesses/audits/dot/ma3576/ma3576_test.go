package main

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3576StraightLineScratch(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3576PrefixScratch = false }()
	for _, shape := range []string{"loose", "raw", "compressed"} {
		t.Run(shape, func(t *testing.T) {
			if shape != "loose" {
				setDirectPack(t, 1<<20, 1<<20, shape == "compressed")
			}
			s, _ := dpOpenStore(t)
			body := genRandomBytes(93192, 7<<20)
			if shape == "compressed" {
				for off := 0; off+4096 <= len(body); off += 4096 {
					for j := 1024; j < 4096; j += 1024 {
						copy(body[off+j:off+j+1024], body[off:off+1024])
					}
				}
			}
			const key = "prefix-test"
			id, e := s.CreateMultipartUpload("b", key, "application/octet-stream", nil)
			mustOK(t, e)
			_, e = s.UploadPart("b", key, id, 1, body)
			mustOK(t, e)
			s.prefixWG.Wait()
			s.mu.Lock()
			up := s.uploads[id]
			part := up.parts[1]
			s.mu.Unlock()
			want := sha256.Sum256(body)
			feed := func(chunk int, enabled bool) {
				h := &packHandles{fds: &s.fds, scratch: enabled}
				defer h.close()
				mr := &multipartReader{s: s, h: h, parts: []*multipartPart{part}}
				state := sha256.New()
				buf := make([]byte, chunk)
				var size int
				for {
					n, e := mr.Read(buf)
					if n > 0 {
						state.Write(buf[:n])
						size += n
					}
					if e == io.EOF {
						break
					}
					mustOK(t, e)
					if n == 0 {
						t.Fatal("reader stalled")
					}
				}
				if size != len(body) || !bytes.Equal(state.Sum(nil), want[:]) {
					t.Fatal("assembled byte stream differs")
				}
			}
			prefix := func(enabled bool) {
				ma3576PrefixScratch = enabled
				pf := &mpPrefix{running: true, done: make(chan struct{})}
				s.mu.Lock()
				up.prefix = pf
				s.mu.Unlock()
				select {
				case prefixSlots <- struct{}{}:
				default:
					t.Fatal("prefix worker slot unavailable")
				}
				s.prefixWG.Add(1)
				s.runPrefix(up, pf, part, pf.gen, nil)
				if pf.running || len(pf.parts) != 1 || pf.parts[0] != part || len(pf.states) != 1 {
					t.Fatal("wrong completed prefix state")
				}
				state := sha256.New()
				mustOK(t, state.(encoding.BinaryUnmarshaler).UnmarshalBinary(pf.states[0]))
				if !bytes.Equal(state.Sum(nil), want[:]) {
					t.Fatal("prefix proof lost bytes")
				}
			}
			pairs := 5
			if os.Getenv("MA3576_RACE") == "1" {
				pairs = 1
			}
			for _, kind := range []string{"reader", "prefix"} {
				for r := 0; r < pairs; r++ {
					seq := []int{0, 1, 2}
					if r%2 != 0 {
						seq = []int{2, 1, 0}
					}
					for _, mode := range seq {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						if kind == "reader" {
							feed(8191, mode == 1)
						} else {
							prefix(mode == 1)
						}
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						t.Logf("MA3576 price shape=%s kind=%s r=%d mode=%d ns=%d alloc=%d refs=%d", shape, kind, r, mode, ns, b.TotalAlloc-a.TotalAlloc, len(part.chunks))
					}
				}
			}
			feed(17, true)
			if shape != "loose" {
				comp := 0
				raw := 0
				for _, r := range part.chunks {
					h, e := decodeHexSHA256(r.SHA256)
					mustOK(t, e)
					if loc, ok := s.packLookup(h); ok {
						if loc.codec == packCodecRaw {
							raw++
						} else {
							comp++
						}
					}
				}
				if shape == "raw" && raw == 0 || shape == "compressed" && comp == 0 {
					t.Fatal(fmt.Sprintf("fixture has raw=%d compressed=%d", raw, comp))
				}
			}
		})
	}
	t.Log("MA3576 exact: serial reader and complete prefix-state SHA across loose and packed records")
}
