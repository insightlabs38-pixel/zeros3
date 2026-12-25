package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type zRun1503 struct {
	gap, n int
	v      byte
}
type zRef1503 struct {
	h [32]byte
	n int
}

func zFilter1503(b []byte, threshold int) ([]byte, []zRun1503) {
	if threshold == 0 {
		return b, nil
	}
	out := make([]byte, 0, len(b))
	var runs []zRun1503
	prev, last := 0, 0
	for i := 0; i < len(b); {
		j := i + 1
		for j < len(b) && b[j] == b[i] {
			j++
		}
		if j-i >= threshold {
			out = append(out, b[last:i]...)
			runs = append(runs, zRun1503{i - prev, j - i, b[i]})
			prev, last = j, j
		}
		i = j
	}
	out = append(out, b[last:]...)
	return out, runs
}
func zPutRefs1503(b *packBuilder, seen map[[32]byte]bool, data []byte) ([]zRef1503, error) {
	c := newCDCChunker(bytes.NewReader(data))
	var out []zRef1503
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		h := sha256.Sum256(p)
		out = append(out, zRef1503{h, len(p)})
		if !seen[h] {
			b.Add(h, p)
			seen[h] = true
		}
	}
	return out, nil
}
func zAppendRefs1503(b []byte, refs []zRef1503) []byte {
	b = binary.AppendUvarint(b, uint64(len(refs)))
	for _, r := range refs {
		b = append(b, r.h[:]...)
		b = binary.AppendUvarint(b, uint64(r.n))
	}
	return b
}

type zParse1503 struct {
	b   []byte
	at  int
	err error
}

func (p *zParse1503) take(n int) []byte {
	if n < 0 || n > len(p.b)-p.at || p.err != nil {
		p.err = fmt.Errorf("short reference")
		return nil
	}
	b := p.b[p.at : p.at+n]
	p.at += n
	return b
}
func (p *zParse1503) uv() int {
	if p.err != nil {
		return 0
	}
	v, n := binary.Uvarint(p.b[p.at:])
	if n <= 0 || v > 1<<31-1 {
		p.err = fmt.Errorf("varint")
		return 0
	}
	p.at += n
	return int(v)
}
func (p *zParse1503) refs() []zRef1503 {
	n := p.uv()
	if n > (len(p.b)-p.at)/33 {
		p.err = fmt.Errorf("count")
		return nil
	}
	out := make([]zRef1503, 0, n)
	for i := 0; i < n; i++ {
		var h [32]byte
		copy(h[:], p.take(32))
		v := p.uv()
		if v < 1 {
			p.err = fmt.Errorf("length")
			return nil
		}
		out = append(out, zRef1503{h, v})
	}
	return out
}
func zReadRefs1503(s *Store, refs []zRef1503) ([]byte, error) {
	var out []byte
	for _, r := range refs {
		p, e := s.casRead(r.h)
		if e != nil || len(p) != r.n || sha256.Sum256(p) != r.h {
			return nil, fmt.Errorf("native component %v", e)
		}
		out = append(out, p...)
	}
	return out, nil
}
func TestBacklogZeroExtract1503(t *testing.T) {
	var goHist, tools [][]byte
	for _, p := range []string{"/tmp/zs-base179/zeros3.go", "/tmp/zs-base183/zeros3.go", "/tmp/zs-base187/zeros3.go", os.Getenv("ZEROS3_DF191_SOURCE")} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		goHist = append(goHist, b)
		t.Logf("pin %s bytes=%d sha=%x", p, len(b), sha256.Sum256(b))
	}
	gr := os.Getenv("ZEROS3_1503_GOROOT")
	for _, p := range []string{filepath.Join(gr, "bin/go"), filepath.Join(gr, "bin/gofmt"), filepath.Join(gr, "pkg/tool/linux_amd64/compile")} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		tools = append(tools, b)
		t.Logf("pin %s bytes=%d sha=%x", p, len(b), sha256.Sum256(b))
	}
	// Explicit control: alternating real bytes with separate arbitrary repeated
	// fills. This is not characterized as a real external dataset.
	var control [][]byte
	for v := 0; v < 2; v++ {
		b := make([]byte, 8<<20)
		for i := 0; i < len(b); i += 8192 {
			off := (i*13 + v*17) % (len(goHist[v]) - 4096)
			copy(b[i:i+4096], goHist[v][off:off+4096])
			for j := i + 4096; j < i+8192; j++ {
				b[j] = byte((i/8192)%3) * 127
			}
		}
		control = append(control, b)
	}
	for _, family := range []struct {
		label string
		objs  [][]byte
	}{{"go-history", goHist}, {"go-tools", tools}, {"controlled", control}} {
		for _, compress := range []bool{false, true} {
			for _, threshold := range []int{0, 8, 32, 64, 256} {
				t.Run(fmt.Sprintf("%s-%t-%d", family.label, compress, threshold), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					b, e := s.newPackBuilderAs(tierWarm, newBlockCompressor(compress, 16), 4096, false)
					if e != nil {
						t.Fatal(e)
					}
					defer b.Abort()
					seen := map[[32]byte]bool{}
					var roots [][32]byte
					var orig, filtered, meta, runCount int
					at := time.Now()
					for _, src := range family.objs {
						f, runs := zFilter1503(src, threshold)
						orig += len(src)
						filtered += len(f)
						runCount += len(runs)
						refs, e := zPutRefs1503(b, seen, f)
						if e != nil {
							t.Fatal(e)
						}
						m := []byte("ZR1503")
						m = binary.AppendUvarint(m, uint64(len(src)))
						m = binary.AppendUvarint(m, uint64(len(f)))
						sha := sha256.Sum256(src)
						m = append(m, sha[:]...)
						m = zAppendRefs1503(m, refs)
						m = binary.AppendUvarint(m, uint64(len(runs)))
						for _, r := range runs {
							m = binary.AppendUvarint(m, uint64(r.gap))
							m = binary.AppendUvarint(m, uint64(r.n))
							m = append(m, r.v)
						}
						mr, e := zPutRefs1503(b, seen, m)
						if e != nil {
							t.Fatal(e)
						}
						top := zAppendRefs1503([]byte("ZT1503"), mr)
						if len(top) > maxPackedChunkBytes {
							t.Fatal("top root too large")
						}
						h := sha256.Sum256(top)
						if !seen[h] {
							b.Add(h, top)
							seen[h] = true
						}
						roots = append(roots, h)
						meta += len(m) + len(top)
					}
					path, ents, e := b.Finish()
					if e != nil {
						t.Fatal(e)
					}
					info, e := s.publishPack(tierWarm, path, ents)
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at)
					at = time.Now()
					for j, h := range roots {
						top, e := s.casRead(h)
						if e != nil || sha256.Sum256(top) != h {
							t.Fatal("root", e)
						}
						p := &zParse1503{b: top}
						if string(p.take(6)) != "ZT1503" {
							t.Fatal("top magic")
						}
						mr := p.refs()
						if p.err != nil || p.at != len(top) {
							t.Fatal("top bounds", p.err)
						}
						m, e := zReadRefs1503(s, mr)
						if e != nil {
							t.Fatal(e)
						}
						p = &zParse1503{b: m}
						if string(p.take(6)) != "ZR1503" {
							t.Fatal("meta magic")
						}
						origLen, fLen := p.uv(), p.uv()
						var sha [32]byte
						copy(sha[:], p.take(32))
						refs := p.refs()
						f, e := zReadRefs1503(s, refs)
						if e != nil || len(f) != fLen {
							t.Fatal("filtered", e)
						}
						n := p.uv()
						var out []byte
						fAt := 0
						for i := 0; i < n; i++ {
							gap, n := p.uv(), p.uv()
							v := p.take(1)
							if p.err != nil || gap > len(f)-fAt || n > origLen-len(out)-gap || n < 1 {
								t.Fatal("run geometry")
							}
							out = append(out, f[fAt:fAt+gap]...)
							fAt += gap
							out = append(out, bytes.Repeat(v, n)...)
						}
						out = append(out, f[fAt:]...)
						if p.err != nil || p.at != len(m) || len(out) != origLen || sha256.Sum256(out) != sha || !bytes.Equal(out, family.objs[j]) {
							t.Fatal("exact restored byte body", p.err)
						}
					}
					decode := time.Since(at)
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native pack deep", e, v.Issues)
					}
					t.Logf("zeroextract1503 family=%s compress=%t threshold=%d original=%d filtered=%d runs=%d metadata=%d records=%d native_pack=%d ingest_ms=%.2f reconstruct_ms=%.2f", family.label, compress, threshold, orig, filtered, runCount, meta, len(ents), info.size, float64(elapsed.Microseconds())/1e3, float64(decode.Microseconds())/1e3)
				})
			}
		}
	}
}
