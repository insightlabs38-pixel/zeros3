package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

type stockGGReader1884 struct {
	r     io.ReaderAt
	pos   int64
	limit int64
	buf   []byte
	bpos  int64 // file offset of buf[0]
}

// Port source: zeros3-z3/ggufz3/gguf.go
func (b *stockGGReader1884) need(n int64) ([]byte, error) {
	if n < 0 || n > b.limit-b.pos {
		return nil, fmt.Errorf("%w: read of %d bytes at %d runs past the %d-byte bound", repGGErrFormat, n, b.pos, b.limit)
	}
	if b.pos < b.bpos || b.pos+n > b.bpos+int64(len(b.buf)) {
		want := max(n, 1<<20)
		want = min(want, b.limit-b.pos)
		nb := make([]byte, want)
		got, err := b.r.ReadAt(nb, b.pos)
		if int64(got) < n {
			if err == nil || err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return nil, fmt.Errorf("%w: %v", repGGErrFormat, err)
		}
		b.buf, b.bpos = nb[:got], b.pos
	}
	s := b.buf[b.pos-b.bpos : b.pos-b.bpos+n]
	b.pos += n
	return s, nil
}

// Port source: zeros3-z3/ggufz3/gguf.go
func (b *stockGGReader1884) u32() (uint32, error) {
	s, err := b.need(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(s), nil
}

// Port source: zeros3-z3/ggufz3/gguf.go
func (b *stockGGReader1884) u64() (uint64, error) {
	s, err := b.need(8)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(s), nil
}

// Port source: zeros3-z3/ggufz3/gguf.go
func (b *stockGGReader1884) str(max int64) (string, error) {
	n, err := b.u64()
	if err != nil {
		return "", err
	}
	if n > uint64(max) {
		return "", fmt.Errorf("%w: string of %d bytes", repGGErrLimit, n)
	}
	s, err := b.need(int64(n))
	return string(s), err
}

// Port source: zeros3-z3/ggufz3/gguf.go
// skipString advances over a string and returns its length, keeping up to keep bytes.
func (b *stockGGReader1884) skipString(lim repGGLimits, keep int) (string, error) {
	n, err := b.u64()
	if err != nil {
		return "", err
	}
	if n > uint64(lim.MaxString) {
		return "", fmt.Errorf("%w: string of %d bytes", repGGErrLimit, n)
	}
	if int64(n) > b.limit-b.pos {
		return "", fmt.Errorf("%w: string of %d bytes past the bound", repGGErrFormat, n)
	}
	if int(n) <= keep {
		s, err := b.need(int64(n))
		return string(s), err
	}
	b.pos += int64(n)
	return "", nil
}

// Port source: zeros3-z3/ggufz3/gguf.go
// value consumes one value of type t; scalars fill kv.Uint, strings kv.Str, arrays kv.ElemType/Count.
func (b *stockGGReader1884) value(t uint32, kv *repGGKV, lim repGGLimits, depth int) error {
	if n, ok := repGGscalarSize[t]; ok {
		s, err := b.need(n)
		if err != nil {
			return err
		}
		if depth == 0 {
			var buf [8]byte
			copy(buf[:], s)
			kv.Uint = binary.LittleEndian.Uint64(buf[:])
		}
		return nil
	}
	switch t {
	case repGGTString:
		s, err := b.skipString(lim, 256)
		if depth == 0 {
			kv.Str = s
		}
		return err
	case repGGTArray:
		if depth >= lim.MaxDepth {
			return fmt.Errorf("%w: array nesting", repGGErrLimit)
		}
		et, err := b.u32()
		if err != nil {
			return err
		}
		cnt, err := b.u64()
		if err != nil {
			return err
		}
		if depth == 0 {
			kv.ElemType, kv.Count = et, cnt
		}
		if n, ok := repGGscalarSize[et]; ok {
			// the count must fit the remaining bound before anything is walked or allocated
			if cnt > uint64(math.MaxInt64)/uint64(n) || int64(cnt)*n > b.limit-b.pos {
				return fmt.Errorf("%w: array of %d x %d bytes past the bound", repGGErrFormat, cnt, n)
			}
			b.pos += int64(cnt) * n
			return nil
		}
		if et != repGGTString && et != repGGTArray {
			return fmt.Errorf("%w: array element type %d", repGGErrFormat, et)
		}
		// every string/array element costs at least 8 bytes
		if cnt > uint64(b.limit-b.pos)/8 {
			return fmt.Errorf("%w: array of %d elements past the bound", repGGErrFormat, cnt)
		}
		var scratch repGGKV
		for i := uint64(0); i < cnt; i++ {
			if err := b.value(et, &scratch, lim, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("%w: value type %d", repGGErrFormat, t)
}

// Port source: zeros3-z3/ggufz3/gguf.go
// Parse reads the structure of a GGUF file of the given size. It reads only the header
// (bounded by Limits.MaxMeta), never tensor payloads.
func stockGGParse1884(r io.ReaderAt, size int64, lim repGGLimits) (*repGGFile, error) {
	lim = lim.norm()
	if size < 24 {
		return nil, fmt.Errorf("%w: %d bytes", repGGErrFormat, size)
	}
	b := &stockGGReader1884{r: r, limit: min(size, lim.MaxMeta)}
	m, err := b.need(4)
	if err != nil || string(m) != "GGUF" {
		return nil, fmt.Errorf("%w: bad magic", repGGErrFormat)
	}
	f := &repGGFile{Size: size, Alignment: 32}
	if f.Version, err = b.u32(); err != nil {
		return nil, err
	}
	if f.Version != 2 && f.Version != 3 {
		return nil, fmt.Errorf("%w: GGUF version %d", repGGErrUnsupported, f.Version)
	}
	nt, err := b.u64()
	if err != nil {
		return nil, err
	}
	nkv, err := b.u64()
	if err != nil {
		return nil, err
	}
	if nt > uint64(lim.MaxTensors) || nkv > uint64(lim.MaxKV) {
		return nil, fmt.Errorf("%w: %d tensors, %d key/values", repGGErrLimit, nt, nkv)
	}
	// every entry costs at least 12 bytes, so the counts are checked against the bound
	// before anything is allocated
	if nkv > uint64(b.limit-b.pos)/12 || nt > uint64(b.limit-b.pos)/24 {
		return nil, fmt.Errorf("%w: counts exceed the header bound", repGGErrFormat)
	}
	f.KVs = make([]repGGKV, 0, nkv)
	seen := make(map[string]bool, nkv)
	for i := uint64(0); i < nkv; i++ {
		var kv repGGKV
		kv.Off = b.pos
		if kv.Key, err = b.str(1 << 12); err != nil {
			return nil, err
		}
		if kv.Key == "" || seen[kv.Key] {
			return nil, fmt.Errorf("%w: empty or duplicate key %q", repGGErrFormat, kv.Key)
		}
		seen[kv.Key] = true
		if kv.Type, err = b.u32(); err != nil {
			return nil, err
		}
		if err = b.value(kv.Type, &kv, lim, 0); err != nil {
			return nil, err
		}
		kv.End = b.pos
		f.KVs = append(f.KVs, kv)
	}
	if kv, ok := f.Lookup("general.alignment"); ok {
		if kv.Type != repGGTUint32 || kv.Uint == 0 || kv.Uint&(kv.Uint-1) != 0 || kv.Uint > 1<<20 {
			return nil, fmt.Errorf("%w: general.alignment %d", repGGErrFormat, kv.Uint)
		}
		f.Alignment = int64(kv.Uint)
	}
	f.Tensors = make([]repGGTensor, 0, nt)
	names := make(map[string]bool, nt)
	for i := uint64(0); i < nt; i++ {
		t := repGGTensor{Index: int(i)}
		if t.Name, err = b.str(1 << 12); err != nil {
			return nil, err
		}
		if names[t.Name] {
			return nil, fmt.Errorf("%w: duplicate tensor name %q", repGGErrFormat, t.Name)
		}
		names[t.Name] = true
		nd, err := b.u32()
		if err != nil {
			return nil, err
		}
		if nd == 0 || nd > 4 {
			return nil, fmt.Errorf("%w: %d dimensions", repGGErrFormat, nd)
		}
		t.Dims = make([]uint64, nd)
		for j := range t.Dims {
			if t.Dims[j], err = b.u64(); err != nil {
				return nil, err
			}
		}
		if t.Type, err = b.u32(); err != nil {
			return nil, err
		}
		if t.RelOffset, err = b.u64(); err != nil {
			return nil, err
		}
		f.Tensors = append(f.Tensors, t)
	}
	f.InfoEnd = b.pos
	f.DataStart = (f.InfoEnd + f.Alignment - 1) / f.Alignment * f.Alignment
	if f.DataStart > size || f.DataStart < f.InfoEnd {
		return nil, fmt.Errorf("%w: data area starts at %d, file has %d bytes", repGGErrFormat, f.DataStart, size)
	}
	f.DataEnd = f.DataStart
	for i := range f.Tensors {
		t := &f.Tensors[i]
		n, err := repGGNBytes(t.Type, t.Dims)
		if err != nil {
			return nil, fmt.Errorf("tensor %q: %w", t.Name, err)
		}
		if t.RelOffset%uint64(f.Alignment) != 0 || t.RelOffset > uint64(size-f.DataStart) || uint64(n) > uint64(size-f.DataStart)-t.RelOffset {
			return nil, fmt.Errorf("%w: tensor %q [%d,+%d) is unaligned or outside the %d-byte data area", repGGErrFormat, t.Name, t.RelOffset, n, size-f.DataStart)
		}
		t.Begin = f.DataStart + int64(t.RelOffset)
		t.End = t.Begin + n
		f.DataEnd = max(f.DataEnd, t.End)
	}
	f.Order = make([]int, len(f.Tensors))
	for i := range f.Order {
		f.Order[i] = i
	}
	sort.SliceStable(f.Order, func(a, c int) bool { return f.Tensors[f.Order[a]].Begin < f.Tensors[f.Order[c]].Begin })
	for k := 1; k < len(f.Order); k++ {
		p, c := &f.Tensors[f.Order[k-1]], &f.Tensors[f.Order[k]]
		if p.Size() > 0 && c.Size() > 0 && p.End > c.Begin {
			return nil, fmt.Errorf("%w: tensors %q and %q overlap", repGGErrFormat, p.Name, c.Name)
		}
	}
	return f, nil
}
