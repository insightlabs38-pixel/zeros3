package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func corpus77(t testing.TB, path, profile string) *case125 {
	t.Helper()
	input, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	s := &Store{root: t.TempDir(), packTrace: &packTrace{}}
	t.Cleanup(s.fds.close)
	m := new(servedManifest)
	var body []byte
	seen := map[[32]byte]bool{}
	var buffer bytes.Buffer
	fw, e := flate.NewWriter(&buffer, flate.BestSpeed)
	if e != nil {
		t.Fatal(e)
	}
	c := newPackCompressor()
	c.blockLog = 15
	limit := min(len(input), 8<<20)
	for start, pack := 0, 0; start < limit; pack++ {
		f, e := os.CreateTemp(s.root, "corpus77-*.pack")
		if e != nil {
			t.Fatal(e)
		}
		b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
		var hdr [packHeaderSize]byte
		putPackHeader(hdr[:])
		b.w.Write(hdr[:])
		for i := 0; i < 28 && start < limit; i++ {
			width := []int{64 << 10, 128 << 10, 96 << 10}[i%3]
			x := input[start:min(limit, start+width)]
			start += len(x)
			h := sha256.Sum256(x)
			if seen[h] {
				continue
			}
			seen[h] = true
			codec := packCodecRaw
			y := x
			if profile == "native" || profile == "mixed" && i%4 == 0 {
				if v, ok := c.encodeNative(x); ok {
					y = v
					codec = packCodecNative
				}
			} else if profile != "mixed" || i%4 != 1 {
				buffer.Reset()
				fw.Reset(&buffer)
				if _, e = fw.Write(x); e != nil {
					t.Fatal(e)
				}
				if e = fw.Close(); e != nil {
					t.Fatal(e)
				}
				if buffer.Len() < len(x) {
					y = buffer.Bytes()
					codec = packCodecDeflate
				}
			}
			b.addEncoded(h, len(x), y, codec)
			body = append(body, x...)
			m.ends = append(m.ends, int64(len(body)))
			m.sums = append(m.sums, h[:]...)
		}
		file, rows, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		st, e := os.Stat(file)
		if e != nil {
			t.Fatal(e)
		}
		info := newPackInfo(fmt.Sprintf("panel-%d", pack), file, st.Size(), rows)
		info.tier = tierHot
		next, e := s.packSnap().withPack(info, rows)
		if e != nil {
			t.Fatal(e)
		}
		s.packSt.Store(next)
	}
	m.man.TotalLength = int64(len(body))
	return &case125{s, m, body}
}

func read77(f *case125, lo, hi int64, verify bool) error {
	demand := &lr77Wide
	if hi-lo < (64 << 10) {
		demand = &lr77Points
	}
	demand.Add(1)
	defer demand.Add(-1)
	p := f.s.newStreamReader(f.m, byteRange{lo, hi})
	defer p.close()
	n := lo
	for {
		x, e := p.next()
		if e == io.EOF {
			break
		}
		if e != nil || len(x) == 0 || n+int64(len(x)) > hi+1 {
			return fmt.Errorf("offset %d: %v", n, e)
		}
		if verify && !bytes.Equal(x, f.body[n:n+int64(len(x))]) {
			return fmt.Errorf("bytes at %d", n)
		}
		n += int64(len(x))
	}
	if n != hi+1 {
		return fmt.Errorf("short: %d/%d", n, hi+1)
	}
	return nil
}

func TestLR77Panel(t *testing.T) {
	paths := os.Getenv("LR77_INPUTS")
	if paths == "" {
		t.Skip("set LR77_INPUTS")
	}
	config125(t, 8<<20)
	for _, path := range strings.Split(paths, ":") {
		for _, profile := range []string{"deflate", "native", "mixed"} {
			f := corpus77(t, path, profile)
			for _, sessions := range []int{1, 3} {
				// Two first-byte probes run against one or three wide readers.
				// Only one wide request claims the pipe; others exercise serial fallback.
				pipeMinRange = 2 << 20
				gate := make(chan struct{})
				point := make([]int64, 48)
				var wg sync.WaitGroup
				start := time.Now()
				rb, bb := f.s.packTrace.ReadAts.Load(), f.s.packTrace.StoredBytes.Load()
				hb, gb, db := lr77Runs.Load(), lr77Grants.Load(), lr77Decoded.Load()
				for k := range sessions {
					wg.Go(func() {
						<-gate
						for i := range 5 {
							if e := read77(f, int64(137*k), int64(len(f.body))-int64(219*i)-1, true); e != nil {
								t.Error(e)
								return
							}
						}
					})
				}
				for k := range 2 {
					wg.Go(func() {
						<-gate
						for i := range 24 {
							off := int64((k*324327 + i*83717) % (len(f.body) - 4096))
							s := time.Now()
							e := read77(f, off, off+4095, true)
							point[k*24+i] = time.Since(s).Nanoseconds()
							if e != nil {
								t.Error(e)
								return
							}
							time.Sleep(100 * time.Microsecond)
						}
					})
				}
				close(gate)
				wg.Wait()
				elapsed := time.Since(start).Nanoseconds()
				sort.Slice(point, func(i, j int) bool { return point[i] < point[j] })
				fmt.Printf("PANEL\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", lr77Mode, filepath.Base(path), profile, sessions, elapsed, point[23], point[45], point[47], f.s.packTrace.ReadAts.Load()-rb, f.s.packTrace.StoredBytes.Load()-bb, lr77Runs.Load()-hb, lr77Grants.Load()-gb, lr77Decoded.Load()-db)
			}
		}
	}
}
