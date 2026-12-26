package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func fields(x ...tcField) *tcFields    { f := tcFields(x); return &f }
func ni(id int16, v int64) tcField     { return tcField{id, tcI32, v} }
func nl(id int16, v int64) tcField     { return tcField{id, tcI64, v} }
func nb(id int16, v []byte) tcField    { return tcField{id, tcBinary, v} }
func ns(id int16, v *tcFields) tcField { return tcField{id, tcStruct, v} }
func list(id int16, v *tcList) tcField { return tcField{id, tcListType, v} }
func enum(v ...int64) *tcList {
	l := &tcList{t: tcI32}
	for _, x := range v {
		l.items = append(l.items, x)
	}
	return l
}
func strs(v ...string) *tcList {
	l := &tcList{t: tcBinary}
	for _, x := range v {
		l.items = append(l.items, []byte(x))
	}
	return l
}
func page(kind int64, body []byte, detail tcField) []byte {
	h := fields(ni(1, kind), ni(2, int64(len(body))), ni(3, int64(len(body))), detail)
	return append(tcAppendFields(nil, h), body...)
}
func makeConstant(groups []int, name string, id, phys int64, optional, null bool, value []byte) ([]byte, int) {
	data := []byte("PAR1")
	var rs []*tcFields
	var total int64
	allPage := 0
	rep := int64(0)
	if optional {
		rep = 1
	}
	if null && !optional {
		panic("required null")
	}
	leaf := fields(ni(1, phys), ni(3, rep), nb(4, []byte(name)), ni(9, id))
	if phys == 6 {
		leaf.set(6, tcI32, int64(0))
	} // UTF8 converted type
	root := fields(nb(4, []byte("schema")), ni(5, 1))
	for _, n := range groups {
		if n <= 0 {
			panic("nonpositive row group")
		}
		start := len(data)
		dictOff := -1
		if !null {
			dictOff = len(data)
			raw := value
			if phys == 6 {
				raw = append(binary.LittleEndian.AppendUint32(nil, uint32(len(value))), value...)
			}
			data = append(data, page(2, raw, ns(7, fields(ni(1, 1), ni(2, 0))))...)
		}
		dataOff := len(data)
		var body []byte
		if optional {
			l := binary.AppendUvarint(nil, uint64(n)*2)
			if null {
				l = append(l, 0)
			} else {
				l = append(l, 1)
			}
			body = append(binary.LittleEndian.AppendUint32(nil, uint32(len(l))), l...)
		}
		enc := int64(0)
		if !null {
			enc = 8
			body = append(body, 1)
			body = binary.AppendUvarint(body, uint64(n)*2)
			body = append(body, 0)
		}
		data = append(data, page(0, body, ns(5, fields(ni(1, int64(n)), ni(2, enc), ni(3, 3), ni(4, 3))))...)
		size := int64(len(data) - start)
		allPage += int(size)
		var stats *tcFields
		if null {
			stats = fields(nl(3, int64(n)))
		} else {
			stats = fields(nl(3, 0), nb(5, value), nb(6, value))
		}
		encs := enum(0, 3)
		if !null {
			encs = enum(0, 3, 8)
		}
		md := fields(ni(1, phys), list(2, encs), list(3, strs(name)), ni(4, 0), nl(5, int64(n)), nl(6, size), nl(7, size), nl(9, int64(dataOff)), ns(12, stats))
		if dictOff >= 0 {
			md.set(11, tcI64, int64(dictOff))
		}
		cc := fields(nl(2, int64(start)), ns(3, md))
		rg := fields(list(1, tcListOf([]*tcFields{cc})), nl(2, size), nl(3, int64(n)), nl(5, int64(start)), nl(6, size))
		rs = append(rs, rg)
		total += int64(n)
	}
	footer := tcAppendFields(nil, fields(ni(1, 1), list(2, tcListOf([]*tcFields{root, leaf})), nl(3, total), list(4, tcListOf(rs)), nb(6, []byte("ZeroS3 independent constant column reference")), list(7, tcListOf([]*tcFields{fields(ns(1, fields()))}))))
	data = append(data, footer...)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(footer)))
	data = append(data, "PAR1"...)
	return data, allPage
}
func main() {
	dir := os.Args[1]
	raw, e := os.ReadFile(filepath.Join(dir, "geometry.json"))
	if e != nil {
		panic(e)
	}
	var geom struct{ Groups []int }
	if e = json.Unmarshal(raw, &geom); e != nil {
		panic(e)
	}
	type row struct {
		Name                   string
		Bytes, PageBytes, Rows int
	}
	var out []row
	for _, x := range []struct {
		name           string
		id, phys       int64
		optional, null bool
		value          []byte
		groups         []int
	}{
		{"required-text", 1, 6, false, false, []byte("default-β"), geom.Groups},
		{"optional-text", 1, 6, true, false, []byte("default-β"), geom.Groups},
		{"optional-null-text", 1, 6, true, true, nil, geom.Groups},
		{"required-int", 4, 2, false, false, binary.LittleEndian.AppendUint64(nil, uint64(42)), geom.Groups},
		{"optional-null-int", 4, 2, true, true, nil, geom.Groups},
		{"controlled-million-text", 1, 6, true, false, []byte("default-β"), []int{1 << 20}},
	} {
		b, p := makeConstant(x.groups, "default_current", x.id, x.phys, x.optional, x.null, x.value)
		if e = os.WriteFile(filepath.Join(dir, x.name+".parquet"), b, 0600); e != nil {
			panic(e)
		}
		n := 0
		for _, v := range x.groups {
			n += v
		}
		out = append(out, row{x.name, len(b), p, n})
		fmt.Printf("%s rows=%d pages=%d whole=%d\n", x.name, n, p, len(b))
	}
	b, e := json.MarshalIndent(out, "", "  ")
	if e != nil {
		panic(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "receipt.json"), b, 0600); e != nil {
		panic(e)
	}
}
