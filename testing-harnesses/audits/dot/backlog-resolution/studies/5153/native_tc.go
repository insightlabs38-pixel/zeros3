package main
import("encoding/binary";"errors";"slices")
func tcZigzag(v uint64) int64 { return int64(v>>1) ^ -int64(v&1) }

// tcVarint reads an unsigned varint: its value and length, 0 when b ends inside
// it, -1 when it is longer than ten bytes.
func tcVarint(b []byte) (uint64, int) {
	var v uint64
	for i := 0; i < len(b); i++ {
		if i == 10 {
			return 0, -1
		}
		v |= uint64(b[i]&0x7f) << (7 * i)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}


// tcFields is a Thrift compact struct as it was read; tcList a list or set.
type (
	tcFields []tcField
	tcField  struct {
		id int16
		t  byte
		v  any // bool, int64, []byte (binary; a double's eight bytes), *tcList, *tcFields
	}
	tcList struct {
		t     byte
		items []any
	}
)

const (
	tcTrue, tcFalse, tcI32, tcI64, tcDouble, tcBinary, tcListType, tcStruct = 1, 2, 5, 6, 7, 8, 9, 12

	pqFooterMax = 64 << 20
)

var errPQProject = errors.New("parquet: cannot make this projection")

type tcReader struct {
	b    []byte
	err  error
	n    int // values read
	most int // that may be; 0: any number
}

func (r *tcReader) fail() {
	if r.err == nil {
		r.err = errors.New("parquet: damaged footer")
	}
	r.b = nil
}

func (r *tcReader) byte() byte {
	if len(r.b) == 0 {
		r.fail()
		return 0
	}
	c := r.b[0]
	r.b = r.b[1:]
	return c
}

func (r *tcReader) take(n uint64) []byte {
	if n > uint64(len(r.b)) {
		r.fail()
		return nil
	}
	p := r.b[:n:n]
	r.b = r.b[n:]
	return p
}

func (r *tcReader) varint() uint64 {
	v, n := tcVarint(r.b)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.b = r.b[n:]
	return v
}

func (r *tcReader) fields(depth int) *tcFields {
	var out tcFields
	last := int16(0)
	for r.err == nil {
		c := r.byte()
		if c == 0 {
			break
		}
		if d := int16(c >> 4); d != 0 {
			last += d
		} else {
			last = int16(tcZigzag(r.varint()))
		}
		out = append(out, tcField{last, c & 15, r.value(c&15, depth, false)})
	}
	return &out
}

func (r *tcReader) value(t byte, depth int, item bool) any {
	if r.n++; depth > 24 || r.most > 0 && r.n > r.most {
		r.fail()
		return nil
	}
	switch t {
	case tcTrue, tcFalse:
		if item {
			return r.byte() == tcTrue
		}
		return t == tcTrue
	case 3:
		return int64(int8(r.byte()))
	case 4, tcI32, tcI64:
		return tcZigzag(r.varint())
	case tcDouble:
		return r.take(8)
	case tcBinary:
		return r.take(r.varint())
	case tcListType, 10:
		c := r.byte()
		n := uint64(c >> 4)
		if n == 15 {
			n = r.varint()
		}
		if n > uint64(len(r.b)) {
			r.fail()
			return nil
		}
		l := &tcList{t: c & 15}
		for ; n > 0 && r.err == nil; n-- {
			l.items = append(l.items, r.value(l.t, depth+1, true))
		}
		return l
	case tcStruct:
		return r.fields(depth + 1)
	}
	r.fail()
	return nil
}

func tcAppendInt(b []byte, v int64) []byte {
	return binary.AppendUvarint(b, uint64(v<<1)^uint64(v>>63))
}

func tcAppendFields(b []byte, f *tcFields) []byte {
	last := int16(0)
	for _, x := range *f {
		t := x.t
		if v, ok := x.v.(bool); ok {
			if t = tcFalse; v {
				t = tcTrue
			}
		}
		if d := x.id - last; d > 0 && d <= 15 {
			b = append(b, byte(d)<<4|t)
		} else {
			b = tcAppendInt(append(b, t), int64(x.id))
		}
		if last = x.id; t > tcFalse {
			b = tcAppendValue(b, t, x.v)
		}
	}
	return append(b, 0)
}

func tcAppendValue(b []byte, t byte, v any) []byte {
	switch v := v.(type) {
	case bool: // of a list
		if v {
			return append(b, tcTrue)
		}
		return append(b, tcFalse)
	case int64:
		if t == 3 {
			return append(b, byte(v))
		}
		return tcAppendInt(b, v)
	case []byte:
		if t == tcBinary {
			b = binary.AppendUvarint(b, uint64(len(v)))
		}
		return append(b, v...)
	case *tcList:
		if len(v.items) < 15 {
			b = append(b, byte(len(v.items))<<4|v.t)
		} else {
			b = binary.AppendUvarint(append(b, 0xf0|v.t), uint64(len(v.items)))
		}
		for _, x := range v.items {
			b = tcAppendValue(b, v.t, x)
		}
		return b
	case *tcFields:
		return tcAppendFields(b, v)
	}
	return b
}

func (f *tcFields) index(id int16) int {
	return slices.IndexFunc(*f, func(x tcField) bool { return x.id == id })
}

func tcGet[T any](f *tcFields, id int16) (v T, ok bool) {
	if i := f.index(id); i >= 0 {
		v, ok = (*f)[i].v.(T)
	}
	return v, ok
}

func (f *tcFields) set(id int16, t byte, v any) {
	if i := f.index(id); i >= 0 {
		(*f)[i].t, (*f)[i].v = t, v
		return
	}
	i := 0
	for i < len(*f) && (*f)[i].id < id {
		i++
	}
	*f = slices.Insert(*f, i, tcField{id, t, v})
}

func (f *tcFields) drop(id int16) {
	if i := f.index(id); i >= 0 {
		*f = slices.Delete(*f, i, i+1)
	}
}

func tcStructs(l *tcList) (out []*tcFields, ok bool) {
	if l == nil {
		return nil, false
	}
	for _, x := range l.items {
		f, ok := x.(*tcFields)
		if !ok {
			return nil, false
		}
		out = append(out, f)
	}
	return out, true
}

func tcListOf(items []*tcFields) *tcList {
	l := &tcList{t: tcStruct}
	for _, x := range items {
		l.items = append(l.items, x)
	}
	return l
}

