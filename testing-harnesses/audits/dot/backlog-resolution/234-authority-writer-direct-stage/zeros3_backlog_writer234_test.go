package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Forward the actual encoder's alignment events to the native planning
// writer. Retain only the stream and counters; no storage/policy change.
type writer234Trace struct {
	w                                            *authPieceWriter
	stream                                       bytes.Buffer
	writes, alignments, full, directBytes, bytes int64
}

func (p *writer234Trace) align(n int64) {
	p.alignments++
	p.w.align(n)
}
func (p *writer234Trace) Write(b []byte) (int, error) {
	p.writes++
	p.bytes += int64(len(b))
	remain := len(b)
	if fill := len(p.w.buf); fill > 0 {
		remain -= min(remain, xdPieceSize-fill)
	}
	full := remain / xdPieceSize
	p.full += int64(full)
	p.directBytes += int64(full * xdPieceSize)
	n, e := p.w.Write(b)
	p.stream.Write(b[:n])
	return n, e
}
func TestBacklogWriter234Widths(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_234_ROOT")
	for _, v := range []struct{ name, a, b string }{
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"gzip", "ext94/exact-image-cache/a1.ext4.gz", "ext94/exact-image-cache/a3.ext4.gz"},
		{"elf", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.1.0.elf"},
	} {
		t.Run(v.name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, v.a))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, v.b))
			if e != nil {
				t.Fatal(e)
			}
			ap, bp := dwDcore_mem(a), dwDcore_mem(b)
			wp := authWParams(2, int64(len(a)))
			idx, e := dwDcoreBuildWIndex(ap, int64(len(a)), wp.Anchor, wp.Workers, nil)
			if e != nil {
				t.Fatal(e)
			}
			for _, mode := range []string{"legacy", "segmented", "coded"} {
				p := wp
				if mode == "legacy" {
					p.Segment = 0
				}
				if mode == "coded" {
					p.Coded = true
				}
				w := &writer234Trace{w: &authPieceWriter{buf: make([]byte, 0, xdPieceSize)}}
				st, e := dwDcoreWEncode(w, bp, int64(len(b)), ap, int64(len(a)), idx, p)
				if e != nil {
					t.Fatal(e)
				}
				ps, e := w.w.finish()
				if e != nil {
					t.Fatal(e)
				}
				off := 0
				for _, x := range ps {
					n := int(x.Len)
					if n <= 0 || n > xdPieceSize || sha256.Sum256(w.stream.Bytes()[off:off+n]) != x.SHA {
						t.Fatal("piece identity")
					}
					off += n
				}
				if off != w.stream.Len() || int64(off) != w.bytes || int64(off) != st.RecordBytes {
					t.Fatal("stream length", off, st.RecordBytes)
				}
				w2 := &authPieceWriter{buf: make([]byte, 0, xdPieceSize)}
				st2, e := dwDcoreWEncode(w2, bp, int64(len(b)), ap, int64(len(a)), idx, p)
				if e != nil {
					t.Fatal(e)
				}
				ps2, e := w2.finish()
				if e != nil || !reflect.DeepEqual(ps, ps2) || st2.RecordBytes != st.RecordBytes {
					t.Fatal("native encoder sequence", e)
				}
				t.Logf("family=%s mode=%s base=%x target=%x bytes=%d writes=%d aligns=%d pieces=%d eligible_pieces=%d eligible_bytes=%d eligible_fraction=%.4f stream=%x", v.name, mode, sha256.Sum256(a), sha256.Sum256(b), w.bytes, w.writes, w.alignments, len(ps), w.full, w.directBytes, float64(w.directBytes)/float64(w.bytes), sha256.Sum256(w.stream.Bytes()))
			}
		})
	}
}
