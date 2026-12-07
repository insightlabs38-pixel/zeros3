package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"testing"
)

type ma435Count struct {
	repSource
	sizes, reads int
}

func (s *ma435Count) Size(id [32]byte) (int64, error) { s.sizes++; return s.repSource.Size(id) }
func (s *ma435Count) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	s.reads++
	return s.repSource.ReadAt(id, p, off)
}
func ma435OldGet(c *repCall, id [32]byte) ([]byte, error) {
	n, e := c.env.Src.Size(id)
	if e != nil {
		return nil, e
	}
	if n < 0 || n > 32<<20 {
		return nil, errRepLimit
	}
	return c.get(id)
}
func ma435Whole(c *repCall, w io.Writer, get func(*repCall, [32]byte) ([]byte, error)) error {
	switch c.Rep.Kind {
	case repKindParquet:
		_, r, e := repSCparquetParse(c)
		if e != nil {
			return e
		}
		_, e = repPQdecodeRange(w, r, func(id repPQID) ([]byte, error) { return get(c, id) }, 0, r.Size, repStructuredParquetLimits())
		return e
	case repKindSST:
		_, r, e := repSCsstParse(c)
		if e != nil {
			return e
		}
		_, e = repSSdecodeParsedRange(w, r, func(id repSSID) ([]byte, error) { return get(c, id) }, 0, -1, repStructuredSSTLimits().norm())
		return e
	}
	return fmt.Errorf("unsupported fixture")
}

type ma435Dummy struct {
	requested int
	declared  int64
	data      []byte
	read      int
}

func (s *ma435Dummy) Size(id [32]byte) (int64, error) { s.requested++; return s.declared, nil }
func (s *ma435Dummy) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	s.read++
	n := copy(p, s.data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func TestMA435StructuredGetCount(t *testing.T) {
	for _, f := range ma434Cases(t) {
		t.Run(f.Name, func(t *testing.T) {
			c := ma434Call(t, f)
			if c.Rep.Kind != repKindParquet && c.Rep.Kind != repKindSST {
				return
			}
			var old [2]int
			for i, get := range []func(*repCall, [32]byte) ([]byte, error){ma435OldGet, (*repCall).structuredGet} {
				src := &ma435Count{repSource: c.env.Src}
				env := *c.env
				env.Src = src
				call := *c
				call.env = &env
				var out bytes.Buffer
				if e := ma435Whole(&call, &out, get); e != nil || !bytes.Equal(out.Bytes(), f.Input) {
					t.Fatal(e)
				}
				if i == 0 {
					old = [2]int{src.sizes, src.reads}
				} else {
					if src.sizes*2 != old[0] || src.reads != old[1] {
						t.Fatal("changed data I/O", src.sizes, src.reads, old)
					}
					t.Logf("MA435 bytes %d components %d size lookups %d -> %d", len(f.Input), src.reads, old[0], src.sizes)
				}
			}
		})
	}
	data := []byte("exact")
	h := sha256.Sum256(data)
	for _, spec := range []struct {
		size, declared int64
		data           []byte
		want           error
	}{
		{-1, 5, data, errRepLimit}, {(32 << 20) + 1, 5, data, errRepLimit}, {5, 4, data, errRepMismatch}, {5, 5, []byte("bad!!"), errRepMismatch}, {5, 5, data, nil},
	} {
		var oldReads int
		for i, get := range []func(*repCall, [32]byte) ([]byte, error){ma435OldGet, (*repCall).structuredGet} {
			src := &ma435Dummy{declared: spec.size, data: spec.data}
			c := &repCall{Rep: &repObject{Members: []repMember{{SHA: h, Role: repStored, Size: spec.declared}}}, env: &repEnv{Src: src, Limits: repProdLimits}}
			got, e := get(c, h)
			if !errors.Is(e, spec.want) || (e == nil && !bytes.Equal(got, data)) {
				t.Fatal(spec, i, e)
			}
			if i == 0 {
				oldReads = src.read
			} else if src.requested != 1 || src.read != oldReads {
				t.Fatal("changed fault or proof path", spec, src.requested, src.read, oldReads)
			}
		}
	}
}
