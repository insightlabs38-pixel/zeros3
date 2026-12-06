package main

import "fmt"

type ma98RefReader struct {
	b      []byte
	pos    int
	lim    repTCLimits
	depth  int
	values int
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// NewReader reads b from the start.
func ma98RefNew(b []byte, lim repTCLimits) *ma98RefReader {
	return &ma98RefReader{b: b, lim: lim.norm()}
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Pos is the number of bytes consumed so far.
func (r *ma98RefReader) Pos() int { return r.pos }

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Remaining is the number of unread bytes.
func (r *ma98RefReader) Remaining() int { return len(r.b) - r.pos }

// Port source: zeros3-z3/thriftcompactz3/compact.go
func (r *ma98RefReader) count() error {
	r.values++
	if r.values > r.lim.MaxValues {
		return fmt.Errorf("%w: more than %d values", repTCErrLimit, r.lim.MaxValues)
	}
	return nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
func (r *ma98RefReader) byte() (byte, error) {
	if r.pos >= len(r.b) {
		return 0, repTCErrShort
	}
	c := r.b[r.pos]
	r.pos++
	return c, nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
func (r *ma98RefReader) uvarint(maxBytes int) (uint64, error) {
	var v uint64
	for i := 0; i < maxBytes; i++ {
		c, err := r.byte()
		if err != nil {
			return 0, err
		}
		v |= uint64(c&0x7f) << (7 * uint(i))
		if c < 0x80 {
			if i == maxBytes-1 && maxBytes == 10 && c > 1 {
				return 0, repTCcorrupt("varint overflows 64 bits")
			}
			return v, nil
		}
	}
	return 0, repTCcorrupt("varint longer than %d bytes", maxBytes)
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
func ma98RefZ32(u uint64) int32 { return int32(uint32(u>>1) ^ -uint32(u&1)) }

// Port source: zeros3-z3/thriftcompactz3/compact.go
func ma98RefZ64(u uint64) int64 { return int64(u>>1) ^ -int64(u&1) }

// Port source: zeros3-z3/thriftcompactz3/compact.go
// I16 reads a zigzag i16 value.
func (r *ma98RefReader) I16() (int16, error) {
	u, err := r.uvarint(3)
	if err != nil {
		return 0, err
	}
	v := ma98RefZ32(u)
	if v < -1<<15 || v >= 1<<15 {
		return 0, repTCcorrupt("i16 out of range")
	}
	return int16(v), nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// I32 reads a zigzag i32 value.
func (r *ma98RefReader) I32() (int32, error) {
	u, err := r.uvarint(5)
	if err != nil {
		return 0, err
	}
	if u > 1<<32-1 {
		return 0, repTCcorrupt("i32 out of range")
	}
	return ma98RefZ32(u), nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// I64 reads a zigzag i64 value.
func (r *ma98RefReader) I64() (int64, error) {
	u, err := r.uvarint(10)
	if err != nil {
		return 0, err
	}
	return ma98RefZ64(u), nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Byte reads one raw byte value (Thrift i8).
func (r *ma98RefReader) Byte() (int8, error) {
	c, err := r.byte()
	return int8(c), err
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Binary reads a length-prefixed string/binary. The result aliases the buffer.
func (r *ma98RefReader) Binary() ([]byte, error) {
	n, err := r.uvarint(5)
	if err != nil {
		return nil, err
	}
	if n > uint64(r.lim.MaxBinary) {
		return nil, fmt.Errorf("%w: binary of %d bytes", repTCErrLimit, n)
	}
	if n > uint64(r.Remaining()) {
		return nil, repTCErrShort
	}
	b := r.b[r.pos : r.pos+int(n)]
	r.pos += int(n)
	return b, nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// ListHeader reads a list or set header: the element type and count. The count is
// checked against the bytes that remain (every element takes at least one byte), so a
// hostile count never reaches an allocation.
func (r *ma98RefReader) ListHeader() (repTCType, int, error) {
	h, err := r.byte()
	if err != nil {
		return 0, 0, err
	}
	n := uint64(h >> 4)
	if n == 15 {
		if n, err = r.uvarint(5); err != nil {
			return 0, 0, err
		}
	}
	et := repTCType(h & 0x0f)
	if !ma98RefValid(et) {
		return 0, 0, repTCcorrupt("list element type %d", et)
	}
	if n > uint64(r.lim.MaxContainer) {
		return 0, 0, fmt.Errorf("%w: list of %d elements", repTCErrLimit, n)
	}
	if n > uint64(r.Remaining()) {
		return 0, 0, fmt.Errorf("%w: %d elements in %d bytes", repTCErrShort, n, r.Remaining())
	}
	return et, int(n), nil
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
func ma98RefValid(t repTCType) bool { return t >= repTCBoolTrue && t <= repTCStruct }

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Bool reads one boolean list element (a single byte; 1 is true).
func (r *ma98RefReader) Bool() (bool, error) {
	c, err := r.byte()
	return c == 1, err
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Struct reads one struct. fn is called for every field with its id and type and must
// consume the field's value (with the typed readers, Skip, or a nested Struct); a
// handler that consumes nothing is an error. Boolean fields carry their value in the
// type (BoolTrue/BoolFalse) and consume no bytes. The number of fields, the nesting
// depth and the total number of values are bounded.
func (r *ma98RefReader) Struct(fn func(id int16, t repTCType) error) error {
	if r.depth >= r.lim.MaxDepth {
		return fmt.Errorf("%w: nesting deeper than %d", repTCErrLimit, r.lim.MaxDepth)
	}
	r.depth++
	defer func() { r.depth-- }()
	var id int16
	for n := 0; ; n++ {
		if n >= r.lim.MaxFields {
			return fmt.Errorf("%w: more than %d fields", repTCErrLimit, r.lim.MaxFields)
		}
		h, err := r.byte()
		if err != nil {
			return err
		}
		if h == 0 {
			return nil
		}
		t := repTCType(h & 0x0f)
		if d := int16(h >> 4); d != 0 {
			if int(id)+int(d) > 1<<15-1 {
				return repTCcorrupt("field id overflow")
			}
			id += d
		} else {
			v, err := r.I16()
			if err != nil {
				return err
			}
			id = v
		}
		if !ma98RefValid(t) {
			return repTCcorrupt("field %d has type %d", id, t)
		}
		if err := r.count(); err != nil {
			return err
		}
		before := r.pos
		if err := fn(id, t); err != nil {
			return err
		}
		if r.pos == before && t != repTCBoolTrue && t != repTCBoolFalse {
			return repTCcorrupt("field %d (type %d) was not consumed", id, t)
		}
	}
}

// Port source: zeros3-z3/thriftcompactz3/compact.go
// Skip consumes one value of type t.
func (r *ma98RefReader) Skip(t repTCType) error {
	if r.depth >= r.lim.MaxDepth {
		return fmt.Errorf("%w: nesting deeper than %d", repTCErrLimit, r.lim.MaxDepth)
	}
	if err := r.count(); err != nil {
		return err
	}
	switch t {
	case repTCBoolTrue, repTCBoolFalse:
		return nil
	case repTCByte:
		_, err := r.byte()
		return err
	case repTCI16, repTCI32, repTCI64:
		_, err := r.uvarint(10)
		return err
	case repTCDouble:
		if r.Remaining() < 8 {
			return repTCErrShort
		}
		r.pos += 8
		return nil
	case repTCBinary:
		_, err := r.Binary()
		return err
	case repTCList, repTCSet:
		et, n, err := r.ListHeader()
		if err != nil {
			return err
		}
		r.depth++
		defer func() { r.depth-- }()
		for i := 0; i < n; i++ {
			if et == repTCBoolTrue || et == repTCBoolFalse {
				if _, err := r.byte(); err != nil {
					return err
				}
				continue
			}
			if err := r.Skip(et); err != nil {
				return err
			}
		}
		return nil
	case repTCMap:
		n, err := r.uvarint(5)
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		if n > uint64(r.lim.MaxContainer) {
			return fmt.Errorf("%w: map of %d entries", repTCErrLimit, n)
		}
		if 2*n > uint64(r.Remaining()) {
			return fmt.Errorf("%w: %d entries in %d bytes", repTCErrShort, n, r.Remaining())
		}
		h, err := r.byte()
		if err != nil {
			return err
		}
		kt, vt := repTCType(h>>4), repTCType(h&0x0f)
		if !ma98RefValid(kt) || !ma98RefValid(vt) {
			return repTCcorrupt("map types %d,%d", kt, vt)
		}
		r.depth++
		defer func() { r.depth-- }()
		for i := uint64(0); i < n; i++ {
			for _, et := range [2]repTCType{kt, vt} {
				if et == repTCBoolTrue || et == repTCBoolFalse {
					if _, err := r.byte(); err != nil {
						return err
					}
				} else if err := r.Skip(et); err != nil {
					return err
				}
			}
		}
		return nil
	case repTCStruct:
		return r.Struct(func(_ int16, ft repTCType) error { return r.Skip(ft) })
	}
	return repTCcorrupt("type %d", t)
}
