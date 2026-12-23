package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func row133Wrap(raw []byte, offset, w int, fields []int, c *packCompressor) []byte {
	if w < 1 || w > 128 || len(fields) < 1 {
		return nil
	}
	prefix := min((w-offset%w)%w, len(raw))
	nr := (len(raw) - prefix) / w
	if nr < 128 {
		return nil
	}
	end := prefix + nr*w
	h := sha256.Sum256(raw)
	out := []byte("RW133")
	out = binary.AppendUvarint(out, uint64(len(raw)))
	out = binary.AppendUvarint(out, uint64(w))
	out = binary.AppendUvarint(out, uint64(prefix))
	out = binary.AppendUvarint(out, uint64(len(fields)))
	out = append(out, h[:]...)
	for _, n := range fields {
		out = binary.AppendUvarint(out, uint64(n))
	}
	out = append(out, raw[:prefix]...)
	out = append(out, raw[end:]...)
	for _, p := range rows122Split(raw[prefix:end], w, fields) {
		h := sha256.Sum256(p)
		z, codec := c.encode(p)
		out = append(out, codec)
		out = binary.AppendUvarint(out, uint64(len(z)))
		out = append(out, h[:]...)
		out = append(out, z...)
	}
	return out
}
func row133Unwrap(z []byte) ([]byte, error) {
	bad := fmt.Errorf("row wrapper invalid")
	if len(z) < 5 || string(z[:5]) != "RW133" {
		return nil, bad
	}
	z = z[5:]
	get := func() (int, bool) {
		n, k := binary.Uvarint(z)
		if k <= 0 || n > maxPackedChunkBytes {
			return 0, false
		}
		z = z[k:]
		return int(n), true
	}
	size, ok := get()
	if !ok || size < 1 {
		return nil, bad
	}
	w, ok := get()
	if !ok || w < 1 || w > 128 {
		return nil, bad
	}
	prefix, ok := get()
	if !ok || prefix >= w || prefix >= size {
		return nil, bad
	}
	nf, ok := get()
	if !ok || nf < 1 || nf > w || len(z) < 32 {
		return nil, bad
	}
	var want [32]byte
	copy(want[:], z[:32])
	z = z[32:]
	fields := make([]int, nf)
	var sum int
	for i := range fields {
		n, ok := get()
		if !ok || n < 1 || n > w-sum {
			return nil, bad
		}
		sum += n
		fields[i] = n
	}
	if sum != w {
		return nil, bad
	}
	rows := (size - prefix) / w
	tail := size - prefix - rows*w
	if rows < 1 || len(z) < prefix+tail {
		return nil, bad
	}
	front := bytes.Clone(z[:prefix])
	back := bytes.Clone(z[prefix : prefix+tail])
	z = z[prefix+tail:]
	var parts [][]byte
	for _, f := range fields {
		if len(z) < 1 {
			return nil, bad
		}
		codec := z[0]
		z = z[1:]
		if codec != packCodecRaw && codec != packCodecDeflate && codec != packCodecStatic && codec != packCodecNum {
			return nil, bad
		}
		n, ok := get()
		if !ok || len(z) < 32 || n > len(z)-32 {
			return nil, bad
		}
		var h [32]byte
		copy(h[:], z[:32])
		z = z[32:]
		p, e := decodePackPayload(codec, z[:n], uint32(rows*f), h, nil)
		if e != nil {
			return nil, e
		}
		z = z[n:]
		parts = append(parts, p)
	}
	if len(z) != 0 {
		return nil, bad
	}
	row := rows122Join(parts, w, fields, rows*w)
	if len(row) != rows*w {
		return nil, bad
	}
	out := append(front, row...)
	out = append(out, back...)
	if len(out) != size || sha256.Sum256(out) != want {
		return nil, bad
	}
	return out, nil
}

type row133Ref struct {
	orig, stored [32]byte
	n            int
	wrap         bool
}

func row133Pack(t *testing.T, s *Store, raw []byte, w int, fields []int, trial bool) {
	t.Helper()
	c := newPackCompressor()
	c.static = true
	c.num = true
	wc := newPackCompressor()
	wc.static = true
	wc.num = true
	b, e := s.newPackBuilder(tierHot, c, 128)
	if e != nil {
		t.Fatal(e)
	}
	ch := newCDCChunker(bytes.NewReader(raw))
	defer ch.release()
	var refs []row133Ref
	seen := map[[32]byte]bool{}
	nwrap, off := 0, 0
	at, cpu := time.Now(), heat93CPU()
	for {
		q, e := ch.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		orig := sha256.Sum256(q)
		r := row133Ref{orig: orig, stored: orig, n: len(q)}
		candidate, codec := c.encode(q)
		var wrap []byte
		if trial && w > 0 {
			wrap = row133Wrap(q, off, w, fields, wc)
		}
		// Charge extra original->wrapper ID and flag. Preserve exact ordinary
		// representation unless the self-contained wrapper materially pays.
		if len(wrap) > 0 && len(wrap)+33 < len(candidate)*97/100 {
			r.stored = sha256.Sum256(wrap)
			r.wrap = true
			nwrap++
			if !seen[r.stored] {
				b.addEncoded(r.stored, len(wrap), wrap, packCodecRaw)
				seen[r.stored] = true
			}
		} else if !seen[orig] {
			b.addEncoded(orig, len(q), candidate, codec)
			seen[orig] = true
		}
		off += len(q)
		refs = append(refs, r)
	}
	if off != len(raw) {
		t.Fatal("CDC source length")
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	encCPU, encWall := heat93CPU()-cpu, time.Since(at)
	info, es, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	entries := map[[32]byte]packEntry{}
	for _, v := range es {
		entries[v.sha] = v
	}
	st := &packState{packs: []packInfo{info}}
	whole := sha256.Sum256(raw)
	dir := append([]byte("RD133"), whole[:]...)
	dir = binary.AppendUvarint(dir, uint64(len(raw)))
	dir = binary.AppendUvarint(dir, uint64(len(refs)))
	for _, r := range refs {
		dir = append(dir, r.orig[:]...)
		dir = binary.AppendUvarint(dir, uint64(r.n))
		if r.wrap {
			dir = append(dir, 1)
			dir = append(dir, r.stored[:]...)
		} else {
			dir = append(dir, 0)
		}
	}
	// Parse the actual persisted ordered directory; decode wrappers only
	// from verified native pack payloads and check all original digests.
	d := dir[5:]
	if !bytes.Equal(d[:32], whole[:]) {
		t.Fatal("root")
	}
	d = d[32:]
	get := func() int {
		n, k := binary.Uvarint(d)
		if k <= 0 {
			t.Fatal("directory integer")
		}
		d = d[k:]
		return int(n)
	}
	if get() != len(raw) || get() != len(refs) {
		t.Fatal("directory shape")
	}
	for i := range refs {
		r := &refs[i]
		if !bytes.Equal(d[:32], r.orig[:]) {
			t.Fatal("directory original")
		}
		d = d[32:]
		if get() != r.n {
			t.Fatal("directory length")
		}
		wrap := d[0] != 0
		d = d[1:]
		if wrap != r.wrap {
			t.Fatal("directory codec")
		}
		if wrap {
			if !bytes.Equal(d[:32], r.stored[:]) {
				t.Fatal("directory stored")
			}
			d = d[32:]
		}
	}
	if len(d) != 0 {
		t.Fatal("directory trailing")
	}
	read := func(i int) []byte {
		r := refs[i]
		p, ok := entries[r.stored]
		if !ok {
			t.Fatal("missing physical record")
		}
		q, e := st.readPacked(r.stored, packLoc{pack: 0, tier: tierHot, codec: p.codec, logical: p.logical, stored: p.stored, off: p.off})
		if e != nil {
			t.Fatal(e)
		}
		if r.wrap {
			q, e = row133Unwrap(q)
			if e != nil {
				t.Fatal(e)
			}
		}
		if len(q) != r.n || sha256.Sum256(q) != r.orig {
			t.Fatal("exact original record")
		}
		return q
	}
	at, cpu = time.Now(), heat93CPU()
	h := sha256.New()
	off = 0
	for i := range refs {
		q := read(i)
		if !bytes.Equal(raw[off:off+len(q)], q) {
			t.Fatal("whole actual")
		}
		off += len(q)
		h.Write(q)
	}
	if !bytes.Equal(h.Sum(nil), whole[:]) {
		t.Fatal("whole hash")
	}
	proofCPU := heat93CPU() - cpu
	rng := rand.New(rand.NewPCG(133, 2))
	at, cpu = time.Now(), heat93CPU()
	for range 32 {
		i := rng.IntN(len(refs))
		q := read(i)
		k := min(4096, len(q))
		a := rng.IntN(len(q) - k + 1)
		off := 0
		for j := 0; j < i; j++ {
			off += refs[j].n
		}
		if !bytes.Equal(q[a:a+k], raw[off+a:off+a+k]) {
			t.Fatal("exact range")
		}
	}
	t.Logf("trial=%v records=%d wrappers=%d pack=%d directory=%d total=%d encodeCPU=%s encodeWall=%s verifyCPU=%s rangeCPU=%s whole=%x", trial, len(refs), nwrap, info.size, len(dir), info.size+int64(len(dir)), encCPU, encWall, proofCPU, heat93CPU()-cpu, whole)
}
func TestBacklogRowRecord133(t *testing.T) {
	root := os.Getenv("ZEROS3_ROWS122_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*.bin"))
	if e != nil || len(files) < 3 {
		t.Fatal(e)
	}
	sort.Strings(files)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			data, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			w := 0
			var f []int
			if len(data) >= 64<<10 {
				w = rows122Infer(data)
				if w != rows122Infer(data[len(data)/2:]) {
					w = 0
				}
				if w > 0 {
					at, cpu := time.Now(), heat93CPU()
					f = rows124DP(rows124Sample(data, w, 0, 1), rows124Sample(data, w, 1, 3), w)
					t.Logf("stride=%d fields=%v analysisCPU=%s wall=%s", w, f, heat93CPU()-cpu, time.Since(at))
				}
			}
			row133Pack(t, s, data, w, f, false)
			row133Pack(t, s, data, w, f, true)
		})
	}
}

func TestBacklogRowRecord133Controls(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	wheel, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheel) == 0 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, p := range []string{filepath.Join(root, "arrays108", "fixtures", "ersst-sst-hold-4-180.bin"), filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt"), wheel[0]} {
		t.Run(filepath.Base(p), func(t *testing.T) {
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			b = b[:min(len(b), 1<<20)]
			w := rows122Infer(b)
			if w != rows122Infer(b[len(b)/2:]) {
				w = 0
			}
			var f []int
			if w > 0 {
				f = rows124DP(rows124Sample(b, w, 0, 1), rows124Sample(b, w, 1, 3), w)
			}
			row133Pack(t, s, b, w, f, false)
			row133Pack(t, s, b, w, f, true)
		})
	}
	t.Run("uniform", func(t *testing.T) {
		b := make([]byte, 1<<20)
		r := rand.New(rand.NewPCG(133, 9))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		w := rows122Infer(b)
		if w != rows122Infer(b[len(b)/2:]) {
			w = 0
		}
		var f []int
		if w > 0 {
			f = rows124DP(rows124Sample(b, w, 0, 1), rows124Sample(b, w, 1, 3), w)
		}
		row133Pack(t, s, b, w, f, false)
		row133Pack(t, s, b, w, f, true)
	})
}
