package main

import (
	"encoding/binary"
	"slices"
)

type tcFields []tcField
type tcField struct {
	id int16
	t  byte
	v  any
}
type tcList struct {
	t     byte
	items []any
}

const (
	tcTrue, tcFalse, tcI32, tcI64, tcDouble, tcBinary, tcListType, tcStruct = 1, 2, 5, 6, 7, 8, 9, 12
)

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
