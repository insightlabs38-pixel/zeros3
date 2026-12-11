package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma1506Pack(t *testing.T, body []byte, kind string) (*os.File, int64, string) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	b, e := s.newPackBuilder(tierCold, nil, 64)
	mustOK(t, e)
	for at, j := 0, 0; at < len(body); j++ {
		n := 72<<10 + j%9*9123
		if kind == "tiny" {
			n = 4096 + j%11*356
		}
		end := min(at+n, len(body))
		v := body[at:end]
		at = end
		b.addEncoded(sha256.Sum256(v), len(v), v, packCodecRaw)
	}
	path, _, e := b.Finish()
	mustOK(t, e)
	mustOK(t, s.Close())
	h, e := os.Open(path)
	mustOK(t, e)
	info, e := h.Stat()
	mustOK(t, e)
	return h, info.Size(), hex.EncodeToString(b.sum[:])
}
func TestMA1506RawCoReadReleaseHoldout(t *testing.T) {
	dir := os.Getenv("MA1506_WORKSPACE")
	for _, x := range []struct{ tag, path, kind string }{
		{"curl", "lr430/inputs/curl-8.14.1.tar.gz", "large"},
		{"nginx", "lr430/inputs/nginx-1.28.0.tar.gz", "large"},
		{"jq", "lr442/inputs/jq-1.8.1.tar.gz", "large"},
		{"jq", "lr442/inputs/jq-1.8.1.tar.gz", "tiny"},
	} {
		file, e := os.ReadFile(filepath.Join(dir, x.path))
		mustOK(t, e)
		f, size, id := ma1506Pack(t, file, x.kind)
		ma1506Enable = false
		expected, e := buildRemoteReadIndex(f, size, id, 16379)
		mustOK(t, e)
		for pair := 0; pair < 7; pair++ {
			for j := 0; j < 2; j++ {
				mode := (pair + j) % 2
				ma1506Enable = mode != 0
				ma1506Selections = 0
				_, e := io.Copy(io.Discard, io.NewSectionReader(f, 0, size))
				mustOK(t, e)
				runtime.GC()
				m := ma1502Meter{from: f}
				c := ma1504CPU(t)
				tm := time.Now()
				got, e := buildRemoteReadIndex(&m, size, id, 16379)
				wall, cpu := time.Since(tm).Nanoseconds(), ma1504CPU(t)-c
				if e != nil || !bytes.Equal(got, expected) {
					t.Fatal("verified index differs", x, e)
				}
				if (ma1506Selections != 0) != (mode == 1 && x.kind == "large") {
					t.Fatal("unexpected guard result", x, mode, size, ma1506Selections)
				}
				t.Logf("MA1506 exact fixture=%s-%s sha=%s pair=%d arm=%d selected=%d wall_ns=%d cpu_ns=%d bytes=%d calls=%d wire=%d",
					x.tag, x.kind, fmt.Sprintf("%x", sha256.Sum256(file)), pair, mode, ma1506Selections, wall, cpu, m.bytes, m.calls, len(got))
			}
		}
		mustOK(t, f.Close())
	}
	ma1506Enable = false
}
