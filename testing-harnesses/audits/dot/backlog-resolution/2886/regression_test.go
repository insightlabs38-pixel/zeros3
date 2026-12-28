package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sort"
	"testing"
)

type bgBlock2886 struct{ c, u, n, size int64 }
type bgRead2886 struct {
	r     io.ReaderAt
	n     int64
	count int
}

func (r *bgRead2886) read(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || n > 65536 {
		return nil, fmt.Errorf("span")
	}
	b := make([]byte, n)
	got, e := r.r.ReadAt(b, off)
	r.n += int64(got)
	r.count++
	if int64(got) != n {
		return nil, io.ErrUnexpectedEOF
	}
	if e != nil && e != io.EOF {
		return nil, e
	}
	return b, nil
}
func bgDecode2886(raw []byte) ([]byte, error) {
	br := bytes.NewReader(raw)
	z, e := gzip.NewReader(br)
	if e != nil {
		return nil, e
	}
	z.Multistream(false)
	p, e := io.ReadAll(io.LimitReader(z, 65537))
	ce := z.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if len(p) > 65536 || br.Len() != 0 {
		return nil, fmt.Errorf("BGZF extent")
	}
	return p, nil
}
func bgBuild2886(r *bgRead2886, size int64, want [32]byte) ([]bgBlock2886, int64, error) {
	var out []bgBlock2886
	h := sha256.New()
	var u int64
	for c := int64(0); c < size; {
		head, e := r.read(c, 12)
		if e != nil {
			return nil, 0, e
		}
		if !bytes.Equal(head[:3], []byte{31, 139, 8}) || head[3]&4 == 0 {
			return nil, 0, fmt.Errorf("BC header")
		}
		xl := int64(binary.LittleEndian.Uint16(head[10:12]))
		if xl < 6 || xl > 65536-20 || xl > size-c-12 {
			return nil, 0, fmt.Errorf("BC extra")
		}
		extra, e := r.read(c+12, xl)
		if e != nil {
			return nil, 0, e
		}
		m := int64(0)
		for k := 0; k < len(extra); {
			if k+4 > len(extra) {
				return nil, 0, fmt.Errorf("extra field")
			}
			nn := int(binary.LittleEndian.Uint16(extra[k+2 : k+4]))
			if nn > len(extra)-k-4 {
				return nil, 0, fmt.Errorf("extra size")
			}
			if string(extra[k:k+2]) == "BC" {
				if nn != 2 || m != 0 {
					return nil, 0, fmt.Errorf("BC count")
				}
				m = int64(binary.LittleEndian.Uint16(extra[k+4:k+6])) + 1
			}
			k += 4 + nn
		}
		if m < 12+xl+8 || m > 65536 || m > size-c {
			return nil, 0, fmt.Errorf("block size")
		}
		b, e := r.read(c, m)
		if e != nil {
			return nil, 0, e
		}
		p, e := bgDecode2886(b)
		if e != nil {
			return nil, 0, e
		}
		h.Write(b)
		out = append(out, bgBlock2886{c, u, int64(len(p)), m})
		u += int64(len(p))
		c += m
	}
	if !bytes.Equal(h.Sum(nil), want[:]) {
		return nil, 0, fmt.Errorf("source commitment")
	}
	return out, u, nil
}
func bgGZI2886(b []bgBlock2886) []byte {
	n := len(b) - 1
	if n < 0 {
		n = 0
	}
	out := make([]byte, 8+16*n)
	binary.LittleEndian.PutUint64(out, uint64(n))
	for i := 1; i < len(b); i++ {
		binary.LittleEndian.PutUint64(out[8+(i-1)*16:], uint64(b[i].c))
		binary.LittleEndian.PutUint64(out[16+(i-1)*16:], uint64(b[i].u))
	}
	return out
}
func bgRange2886(r *bgRead2886, blocks []bgBlock2886, total, off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > total || n > total-off {
		return nil, fmt.Errorf("range")
	}
	out := make([]byte, 0, n)
	if n == 0 {
		return out, nil
	}
	i := sort.Search(len(blocks), func(i int) bool { return blocks[i].u+blocks[i].n > off })
	for ; i < len(blocks) && int64(len(out)) < n; i++ {
		b := blocks[i]
		if b.n == 0 {
			continue
		}
		raw, e := r.read(b.c, b.size)
		if e != nil {
			return nil, e
		}
		p, e := bgDecode2886(raw)
		if e != nil {
			return nil, e
		}
		if int64(len(p)) != b.n {
			return nil, fmt.Errorf("decoded size")
		}
		lo := max(off-b.u, 0)
		hi := min(n-int64(len(out))+lo, b.n)
		out = append(out, p[lo:hi]...)
	}
	if int64(len(out)) != n {
		return nil, io.ErrUnexpectedEOF
	}
	return out, nil
}
func TestBacklogActualNativeBGZFIndex2886(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("bgzf"))
	paths := []string{"/workspace/scratch/59970b1bf780/zs-gzi2885/bgziptest.txt.gz", "/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam"}
	for j, path := range paths {
		raw, e := os.ReadFile(path)
		must(e)
		z, e := gzip.NewReader(bytes.NewReader(raw))
		must(e)
		oracle, e := io.ReadAll(z)
		must(e)
		must(z.Close())
		sha := sha256.Sum256(raw)
		node, e := s.PutObject("bgzf", fmt.Sprint(j), raw, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
		must(e)
		rd := s.newManifestReaderAt(m)
		r := &bgRead2886{r: rd}
		bs, total, e := bgBuild2886(r, int64(len(raw)), sha)
		must(e)
		if total != int64(len(oracle)) {
			t.Fatal("exact decoded length")
		}
		index := bgGZI2886(bs)
		if j == 0 {
			v, e := os.ReadFile(path + ".gzi")
			must(e)
			if !bytes.Equal(index, v) {
				t.Fatalf("GZI external bytes %x != %x", index, v)
			}
		}
		// Every block start/end plus random multi-block selections; full stream control.
		rng := rand.New(rand.NewSource(2886))
		var queries [][2]int64
		for _, b := range bs {
			for _, off := range []int64{b.u, max(0, b.u-1), min(total, b.u+1)} {
				queries = append(queries, [2]int64{off, min(total-off, 4096)})
			}
		}
		for i := 0; i < 128; i++ {
			off := rng.Int63n(total + 1)
			queries = append(queries, [2]int64{off, min(total-off, rng.Int63n(8193))})
		}
		buildBytes := r.n
		r.n = 0
		r.count = 0
		var counts []int64
		for _, q := range queries {
			before := r.n
			got, e := bgRange2886(r, bs, total, q[0], q[1])
			must(e)
			if !bytes.Equal(got, oracle[q[0]:q[0]+q[1]]) {
				t.Fatal(q)
			}
			counts = append(counts, r.n-before)
		}
		sort.Slice(counts, func(i, j int) bool { return counts[i] < counts[j] })
		got, e := bgRange2886(r, bs, total, 0, total)
		must(e)
		if !bytes.Equal(got, oracle) {
			t.Fatal("whole")
		}
		t.Logf("actual fixture=%d blocks=%d index=%d raw=%d decoded=%d build logical=%d query count=%d median selected logical=%d max selected=%d exact GZI producer=%v", j, len(bs), len(index), len(raw), total, buildBytes, len(queries), counts[len(counts)/2], counts[len(counts)-1], j == 0)
		rd.close()
	}
}
