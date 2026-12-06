package main

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func lr124ReadBody(t *testing.T, shape string) []byte {
	t.Helper()
	if shape == "zero" {
		return make([]byte, 32<<20)
	}
	if shape == "sparse" {
		b, e := os.ReadFile(os.Getenv("LR124_SPARSE"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	f, e := os.Open(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	b, e := io.ReadAll(g)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestLR124PackedAdjacentRepeats(t *testing.T) {
	for _, shape := range []string{"zero", "sparse", "curl-tar"} {
		t.Run(shape, func(t *testing.T) {
			b := lr124ReadBody(t, shape)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("read"); e != nil {
				t.Fatal(e)
			}
			prev := directPackMinBytes
			directPackMinBytes = 1 << 60
			_, e = s.PutObject("read", "obj", b, "application/octet-stream", nil)
			directPackMinBytes = prev
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = compactStore(dir, compactOptions{TargetBytes: 16 << 20, MinBytes: 128 << 10, Compress: false, Layout: layoutLocality}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			h, e := s.objFind("read", "obj")
			if e != nil || h == nil {
				t.Fatal(e)
			}
			m, e := s.loadServedManifest(h.manifestUUID, h.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			for _, partial := range []bool{false, true} {
				start, end := int64(0), int64(len(b)-1)
				if partial {
					start, end = 333, int64(len(b))-147
				}
				digest := sha256.Sum256(b[start : end+1])
				reps := 6
				if os.Getenv("LR124_SHORT") == "1" {
					reps = 1
				}
				for rep := range reps {
					for step := range 3 {
						mode := (rep + step) % 3
						lr124RunMode = mode
						s.pipeStreams.Add(1)
						p := s.newPipeReader(m, byteRange{start: start, end: end})
						whole := sha256.New()
						var span int64
						at := time.Now()
						for {
							out, e := p.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								p.close()
								t.Fatal(e)
							}
							whole.Write(out)
							span += int64(len(out))
						}
						ns := time.Since(at).Nanoseconds()
						var got [32]byte
						whole.Sum(got[:0])
						p.close()
						if got != digest || span != end-start+1 || p.inflight != 0 || s.pipeStreams.Load() != 0 {
							t.Fatal("range or ownership changed")
						}
						fmt.Printf("LR124PACK %s %t %d %d %d %d %d\n", shape, partial, rep, mode, m.chunkCount(), p.lr124Started.Load(), ns)
					}
				}
			}
		})
	}
}
