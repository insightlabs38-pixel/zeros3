package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma82Frame struct{ p, v string }

func ma82Read(t testing.TB, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA82_FRAMES"), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma82Frames(t testing.TB) []ma82Frame {
	var z []ma82Frame
	for _, r := range strings.Split(strings.TrimSpace(string(ma82Read(t, "manifest.tsv"))), "\n") {
		a := strings.Split(r, "\t")
		if a[0] == "frame" {
			z = append(z, ma82Frame{a[1], a[2]})
		}
	}
	return z
}
func TestMA82Frames(t *testing.T) {
	x := ma82Frames(t)
	check := func(name string, source, body []byte) {
		p, rec, s, e := hcLz4z3AnalyzeFrames(source, hcLz4z3Limits{})
		if e != nil || !bytes.Equal(p, body) {
			t.Fatalf("%s analyze %v", name, e)
		}
		var v bytes.Buffer
		if e = hcLz4z3ReplayFrames(&v, rec, bytes.NewReader(p), hcLz4z3Limits{}); e != nil || !bytes.Equal(v.Bytes(), source) {
			t.Fatalf("%s replay %v", name, e)
		}
		fmt.Printf("receipt\t%s\t%d\t%d\t%d\t%x\n", name, s.Frames, s.Blocks, s.Linked, sha256.Sum256(rec))
	}
	for _, f := range x {
		check(f.v, ma82Read(t, f.v), ma82Read(t, f.p))
	}
	// Independent and dependent frames in a common public decoder output buffer.
	var mixed, plain []byte
	for _, k := range []int{0, 1, len(x) - 1, 2} {
		f := x[k]
		mixed = binary.LittleEndian.AppendUint32(mixed, 0x184d2a53)
		mixed = binary.LittleEndian.AppendUint32(mixed, 5)
		mixed = append(mixed, []byte("audit")...)
		mixed = append(mixed, ma82Read(t, f.v)...)
		plain = append(plain, ma82Read(t, f.p)...)
	}
	mixed = append(mixed, []byte("trailing opaque bytes")...)
	check("concatenated", mixed, plain)
}
func TestMA82FrameBlocksAndHistory(t *testing.T) {
	n, linked, matchChecks := 0, 0, 0
	for _, x := range ma82Frames(t) {
		p, v := ma82Read(t, x.p), ma82Read(t, x.v)
		d, e := hcLz4z3_parseDescriptor(v)
		if e != nil {
			t.Fatal(e)
		}
		off, pos := 0, d.hl
		for {
			rawSize := binary.LittleEndian.Uint32(v[pos:])
			pos += 4
			if rawSize == 0 {
				break
			}
			m := int(rawSize & 0x7fffffff)
			src := v[pos : pos+m]
			pos += m
			if d.bcks {
				pos += 4
			}
			if rawSize>>31 == 1 {
				off += m
				continue
			}
			var hist []byte
			if !d.indep {
				hist = p[max(0, off-hcLz4z3_maxOff):off]
				linked++
			}
			got, seq, e := hcLz4z3DecodeH(src, hist, -1, hcLz4z3Limits{})
			if e != nil || !bytes.Equal(got, p[off:off+len(got)]) {
				t.Fatalf("%s offset %d %v", x.v, off, e)
			}
			body := p[off : off+len(got)]
			exact, e := hcLz4z3BuildH(hist, body, seq)
			if e != nil || !bytes.Equal(src, exact) {
				t.Fatalf("%s exact block %v", x.v, e)
			}
			if len(seq) > 1 {
				copyBody := bytes.Clone(body)
				first := seq[0]
				copyBody[first.Lit] ^= 0x80
				if _, e := hcLz4z3BuildH(hist, copyBody, seq); e == nil {
					t.Fatalf("%s accepted wrong match bytes", x.v)
				}
				matchChecks++
			}
			n++
			off += len(got)
		}
		if off != len(p) {
			t.Fatal("frame totals", x.v, off, len(p))
		}
	}
	fmt.Printf("matched frame blocks=%d linked=%d wrong-match controls=%d\n", n, linked, matchChecks)
}
func TestMA82StoredBlockCheckSum(t *testing.T) {
	// Wire from a valid external reference frame remains exact under known varied stream reads.
	for _, n := range []string{"checker.ind.b4.frame.lz4", "checker.link.b5.frame.lz4"} {
		v := ma82Read(t, n)
		d, rec, _, e := hcLz4z3AnalyzeFrames(v, hcLz4z3Limits{})
		if e != nil {
			t.Fatal(e)
		}
		for _, capRead := range []int{1, 7, 8191, 65537} {
			var out bytes.Buffer
			r := &ma82TinyReader{bytes.NewReader(d), capRead}
			if e = hcLz4z3ReplayFrames(&out, rec, r, hcLz4z3Limits{}); e != nil || !bytes.Equal(out.Bytes(), v) {
				t.Fatalf("%s read cap %d %v", n, capRead, e)
			}
		}
	}
}

type ma82TinyReader struct {
	r io.Reader
	n int
}

func (r *ma82TinyReader) Read(b []byte) (int, error) { return r.r.Read(b[:min(r.n, len(b))]) }
func BenchmarkMA82Frames(b *testing.B) {
	for _, name := range []string{"checker.ind.b4.frame.lz4", "checker.link.b4.frame.lz4", "checker.ind.b5.frame.lz4", "checker.link.b5.frame.lz4", "machine.ind.b4.frame.lz4"} {
		src := ma82Read(b, name)
		p, rec, _, e := hcLz4z3AnalyzeFrames(src, hcLz4z3Limits{})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name+"/analyze", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(p)))
			for i := 0; i < b.N; i++ {
				_, _, _, e := hcLz4z3AnalyzeFrames(src, hcLz4z3Limits{})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(name+"/replay", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(p)))
			for i := 0; i < b.N; i++ {
				if e := hcLz4z3ReplayFrames(io.Discard, rec, bytes.NewReader(p), hcLz4z3Limits{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
