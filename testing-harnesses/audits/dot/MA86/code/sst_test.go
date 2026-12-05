package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma86Input struct {
	*bytes.Reader
	calls, n int64
}

func (r *ma86Input) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.Reader.ReadAt(p, off)
	r.calls++
	r.n += int64(n)
	return n, e
}
func ma86Tables(t testing.TB) []string {
	t.Helper()
	fs, e := filepath.Glob(filepath.Join(os.Getenv("MA86_ASSETS"), "*.sst"))
	if e != nil || len(fs) < 5 {
		t.Fatalf("fixture inventory: %d %v", len(fs), e)
	}
	return fs
}

type ma86Encoded struct {
	recipe             []byte
	blobs              map[repSSID][]byte
	st                 repSSStats
	getCalls, getBytes int64
	in                 ma86Input
}

func ma86Encode(data []byte, f repSSForm) (*ma86Encoded, error) {
	z := &ma86Encoded{blobs: map[repSSID][]byte{}, in: ma86Input{Reader: bytes.NewReader(data)}}
	r, _, st, e := repSSEncode(&z.in, int64(len(data)), repSSOptions{Form: f}, func(_ string, id repSSID, b []byte) error {
		if sha256.Sum256(b) != id {
			return errors.New("incorrect component SHA")
		}
		z.blobs[id] = bytes.Clone(b)
		return nil
	})
	z.recipe, z.st = r, st
	return z, e
}
func (z *ma86Encoded) get(id repSSID) ([]byte, error) {
	p, ok := z.blobs[id]
	if !ok {
		return nil, fmt.Errorf("missing %x", id)
	}
	z.getCalls++
	z.getBytes += int64(len(p))
	return p, nil
}

type requested struct{ off, n int64 }

func ma86Queries(r *repSSRecipe) []requested {
	x := []requested{{0, 0}, {0, 1}, {0, r.Size}, {r.Size / 2, 4096}, {max(0, r.Size-4096), 4096}, {r.Size, 0}, {max(0, r.Size-64), -1}}
	pos := int64(0)
	for i, b := range r.Blocks {
		end := pos + int64(b.CSize) + repSStrailerLen
		if i < 5 || i%137 == 0 || i == len(r.Blocks)-1 {
			x = append(x, requested{max(0, pos-3), 13}, requested{max(0, end-7), 13})
		}
		pos = end
	}
	return append(x, requested{max(0, pos-7), 31}, requested{pos, min(4096, r.TailLen)})
}
func TestMA86SST(t *testing.T) {
	accepted := 0
	uncompressed, zstd := int64(0), int64(0)
	for _, p := range ma86Tables(t) {
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, form := range []repSSForm{repSSFormBlocks, repSSFormUKV, repSSFormFull} {
			label := fmt.Sprintf("%s/form%d", filepath.Base(p), form)
			t.Run(label, func(t *testing.T) {
				x, e := ma86Encode(data, form)
				if e != nil {
					if !errors.Is(e, repSSErrUnsupported) {
						t.Fatalf("encode: %v", e)
					}
					t.Logf("unsupported %s %v", label, e)
					return
				}
				accepted++
				uncompressed += int64(x.st.CompBlocks[repSSCompNone&7])
				zstd += int64(x.st.CompBlocks[repSSCompZstd&7])
				r, e := repSSParseRecipe(x.recipe, repSSLimits{})
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				for _, rq := range ma86Queries(r) {
					var out bytes.Buffer
					st, e := repSSDecodeRange(&out, x.recipe, x.get, rq.off, rq.n, repSSLimits{})
					if e != nil {
						t.Fatalf("range %d/%d: %v", rq.off, rq.n, e)
					}
					to := int64(len(data))
					if rq.n >= 0 {
						to = min(to, rq.off+rq.n)
					}
					if !bytes.Equal(out.Bytes(), data[rq.off:to]) {
						t.Fatalf("range %d/%d changed bytes", rq.off, rq.n)
					}
					fmt.Fprintf(h, "%d/%d:%d,%d,%d,%d;", rq.off, rq.n, st.Blocks, st.Components, st.Records, st.Bytes)
				}
				var n int
				for _, v := range x.blobs {
					n += len(v)
				}
				t.Logf("wire %s size=%d recipe=%x groups=%d blocks=%d components=%d n=%d reads=%d bytes=%d query=%x", label, len(data), sha256.Sum256(x.recipe), x.st.Groups, x.st.Blocks, len(x.blobs), n, x.getCalls, x.getBytes, h.Sum(nil))
				t.Logf("encode %s calls=%d bytes=%d zstd=%d plain=%d", label, x.in.calls, x.in.n, x.st.CompBlocks[repSSCompZstd&7], x.st.CompBlocks[repSSCompNone&7])
			})
		}
	}
	if accepted < 5 || zstd == 0 {
		t.Fatalf("insufficient native mix %d / %d", accepted, zstd)
	}
	t.Logf("accepted=%d plain-blocks=%d zstd-blocks=%d", accepted, uncompressed, zstd)
}
func TestMA86Prefix(t *testing.T) {
	x := []byte(strings.Repeat("project:path/part/same/", 500))
	for n := 0; n < 4096; n++ {
		y := bytes.Clone(x)
		y[n] ^= 1
		if got := repSScommonPrefix(x, y); got != n || repSScommonPrefix(x[:n], y) != n {
			t.Fatalf("prefix %d returned %d", n, got)
		}
	}
}

type ma86Short struct{}

func (ma86Short) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }
func TestMA86Short(t *testing.T) {
	if os.Getenv("MA86_STRICT") != "yes" {
		t.Skip("requires exact Writer check candidate")
	}
	for _, name := range ma86Tables(t) {
		if !strings.Contains(name, "plain") && !strings.Contains(name, "zstd") {
			continue
		}
		in, e := os.ReadFile(name)
		if e != nil {
			t.Fatal(e)
		}
		c, e := ma86Encode(in, repSSFormBlocks)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range []requested{{0, 17}, {int64(len(in)) - 19, 19}} {
			if _, e = repSSDecodeRange(ma86Short{}, c.recipe, c.get, q.off, q.n, repSSLimits{}); !errors.Is(e, io.ErrShortWrite) {
				t.Fatalf("%s short %v: %v", name, q, e)
			}
		}
	}
}

func BenchmarkMA86(b *testing.B) {
	for _, path := range ma86Tables(b) {
		base := filepath.Base(path)
		if !strings.Contains(base, "go-plain-1") && !strings.Contains(base, "sqlite-zstd-1") && !strings.Contains(base, "rocksdb_lz4_small") && !strings.Contains(base, "pebble-zstd.sst") {
			continue
		}
		data, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(base+"/encode-blocks", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := ma86Encode(data, repSSFormBlocks); e != nil {
					b.Fatal(e)
				}
			}
		})
		x, e := ma86Encode(data, repSSFormUKV)
		if e != nil {
			b.Fatalf("encode %s: %v", base, e)
		}
		lim := repSSLimits{}
		for _, row := range []struct {
			name   string
			off, n int64
		}{{"head4k", 0, 4096}, {"late4k", max(0, int64(len(data))*4/5-4096), 4096}, {"tail32", max(0, int64(len(data))-32), 32}, {"whole", 0, -1}} {
			b.Run(base+"/"+row.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := repSSDecodeRange(io.Discard, x.recipe, x.get, row.off, row.n, lim); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
