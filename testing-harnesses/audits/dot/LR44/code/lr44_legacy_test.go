package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"reflect"
	"testing"
)

type l44CompatDigest [32]byte
type l44CompatSym repDFCLSym

func l44U8(data []byte, pos int) (byte, int, bool) {
	if pos >= len(data) || data[pos] < '0' || data[pos] > '9' {
		return 0, pos, false
	}
	at, v := pos, 0
	for ; pos < len(data) && data[pos] >= '0' && data[pos] <= '9'; pos++ {
		v = v*10 + int(data[pos]-'0')
		if v > 255 || pos-at >= 3 {
			return 0, pos, false
		}
	}
	if pos-at > 1 && data[at] == '0' {
		return 0, pos, false
	}
	return byte(v), pos, true
}
func (x *l44CompatDigest) UnmarshalJSON(data []byte) error {
	var out l44CompatDigest
	if len(data) >= 65 && data[0] == '[' {
		pos, ok := 1, true
		for j := range out {
			v, end, digit := l44U8(data, pos)
			want := byte(',')
			if j == 31 {
				want = ']'
			}
			if !digit || end >= len(data) || data[end] != want {
				ok = false
				break
			}
			out[j], pos = v, end+1
		}
		if ok && pos == len(data) {
			*x = out
			return nil
		}
	}
	// Preserve noncanonical spacing, optional array length, null, and
	// malformed-input behavior of the actual stdlib destination.
	return json.Unmarshal(data, (*[32]byte)(x))
}
func (x *l44CompatSym) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(data, []byte("{\"Sym\":")) {
		sym, end, ok := l44U8(data, len("{\"Sym\":"))
		if ok && bytes.HasPrefix(data[end:], []byte(",\"Extra\":")) {
			extra, i, ok := l44U8(data, end+len(",\"Extra\":"))
			if ok && i+1 == len(data) && data[i] == '}' {
				*x = l44CompatSym{Sym: sym, Extra: extra}
				return nil
			}
		}
	}
	return json.Unmarshal(data, (*repDFCLSym)(x))
}

type l44CompatHeader struct {
	repIRBlockMeta
	CLSyms []l44CompatSym
}
type l44CompatFrame struct {
	Start, End   int
	Header       l44CompatHeader
	Program, Sum l44CompatDigest
	Raw          bool
}
type l44CompatIndex struct {
	translateIndex
	Sources []l44CompatDigest
	Frames  []l44CompatFrame
	Root    l44CompatDigest
}

func l44LegacyDecode(wire []byte) (*deflateTranslatePlan, error) {
	if len(wire) < 5 || len(wire) > repDirectMax || wire[4] > translateRelativeMode {
		return nil, errDeflateTranslate
	}
	plain, e := xdInflate(wire[5:], 4<<20)
	if e != nil {
		return nil, e
	}
	var v l44CompatIndex
	if e := json.Unmarshal(plain, &v); e != nil {
		return nil, e
	}
	if len(v.Sources) > bitPatchMaxSourceRecords || len(v.Frames) > 4096 {
		return nil, errDeflateTranslate
	}
	p := &deflateTranslatePlan{baseOffset: int(binary.LittleEndian.Uint32(wire)), mode: wire[4], corrected: wire[4] == 1, index: v.translateIndex}
	p.index.Root = [32]byte(v.Root)
	p.index.Sources = make([][32]byte, len(v.Sources))
	for i, id := range v.Sources {
		p.index.Sources[i] = [32]byte(id)
	}
	p.index.Frames = make([]translateFrame, len(v.Frames))
	for i, f := range v.Frames {
		h := f.Header.repIRBlockMeta
		if f.Header.CLSyms != nil {
			h.CLSyms = make([]repDFCLSym, len(f.Header.CLSyms))
			for j, v := range f.Header.CLSyms {
				h.CLSyms[j] = repDFCLSym(v)
			}
		}
		p.index.Frames[i] = translateFrame{Start: f.Start, End: f.End, Header: h, Program: [32]byte(f.Program), Sum: [32]byte(f.Sum), Raw: f.Raw}
	}
	return l44ValidateTranslate(p)
}
func TestLR44Compatible(t *testing.T) {
	for _, name := range l44Cases {
		t.Run(name, func(t *testing.T) {
			x := l44Case(t, name)
			p, e := l44LegacyDecode(x.call.Rep.Recipe)
			m71OK(t, e)
			if !reflect.DeepEqual(p, x.plan) {
				t.Fatal("legacy parser did not preserve plan")
			}
		})
	}
	for _, src := range []string{"null", "[]", "[1]", " [ 1, 2, 3 ] ", "[1,256]", "[1,01]", "[1,2,3.4]", "[1,null, 2]", "[-1]"} {
		var a [32]byte
		var b l44CompatDigest
		e, f := json.Unmarshal([]byte(src), &a), json.Unmarshal([]byte(src), &b)
		if (e == nil) != (f == nil) || e == nil && a != [32]byte(b) {
			t.Fatalf("different digest semantics %s", src)
		}
	}
}
func BenchmarkLR44Compatible(b *testing.B) {
	for _, name := range []string{"many", "exact", "gofmt", "go-source"} {
		x := l44Case(b, name)
		for _, v := range []struct {
			name  string
			parse func([]byte) (*deflateTranslatePlan, error)
		}{{"stock", parseDeflateTranslate}, {"specialized", l44LegacyDecode}} {
			b.Run(name+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					p, e := v.parse(x.call.Rep.Recipe)
					m71OK(b, e)
					if p.index.Root != x.plan.index.Root {
						b.Fatal("root differs")
					}
				}
			})
		}
	}
}
