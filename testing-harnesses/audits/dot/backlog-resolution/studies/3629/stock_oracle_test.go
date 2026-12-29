package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

type l44JSFrame struct {
	Start, End   int
	Raw          bool
	Program, Sum []byte
	Meta         *repIRBlockMeta `json:",omitempty"`
}
type l44JSON struct {
	BaseSize, Size, HeaderLen, DeflateLen int
	Sources                               [][]byte
	SourceSizes                           []int
	SourceTables                          []translateSourceBlock
	Frames                                []l44JSFrame
	Header, Trailer                       []byte
	Root                                  []byte
	Tail, Pad                             uint8
}

func l44JSBytes(p *deflateTranslatePlan) ([]byte, error) {
	i := &p.index
	x := l44JSON{BaseSize: i.BaseSize, Size: i.Size, HeaderLen: i.HeaderLen, DeflateLen: i.DeflateLen, SourceSizes: i.SourceSizes, SourceTables: i.SourceTables, Header: i.Header, Trailer: i.Trailer, Root: i.Root[:], Tail: i.Tail, Pad: i.Pad,
		Sources: make([][]byte, 0, len(i.Sources)), Frames: make([]l44JSFrame, 0, len(i.Frames))}
	for j := range i.Sources {
		x.Sources = append(x.Sources, i.Sources[j][:])
	}
	for j := range i.Frames {
		f := &i.Frames[j]
		row := l44JSFrame{Start: f.Start, End: f.End, Program: f.Program[:], Raw: f.Raw}
		if f.Program != f.Sum {
			row.Sum = f.Sum[:]
		}
		if !reflect.DeepEqual(f.Header, repIRBlockMeta{}) {
			row.Meta = &f.Header
		}
		x.Frames = append(x.Frames, row)
	}
	return json.Marshal(x)
}
func l44ParseJS(p *deflateTranslatePlan, data []byte) error {
	var x l44JSON
	if e := json.Unmarshal(data, &x); e != nil {
		return e
	}
	if len(x.Root) != 32 {
		return errDeflateTranslate
	}
	p.index = translateIndex{BaseSize: x.BaseSize, Size: x.Size, HeaderLen: x.HeaderLen, DeflateLen: x.DeflateLen, SourceSizes: x.SourceSizes, SourceTables: x.SourceTables,
		Header: x.Header, Trailer: x.Trailer, Root: [32]byte(x.Root), Tail: x.Tail, Pad: x.Pad, Sources: make([][32]byte, 0, len(x.Sources)), Frames: make([]translateFrame, 0, len(x.Frames))}
	for _, id := range x.Sources {
		if len(id) != 32 {
			return errDeflateTranslate
		}
		p.index.Sources = append(p.index.Sources, [32]byte(id))
	}
	for _, f := range x.Frames {
		if len(f.Program) != 32 || f.Sum != nil && len(f.Sum) != 32 {
			return errDeflateTranslate
		}
		row := translateFrame{Start: f.Start, End: f.End, Raw: f.Raw, Program: [32]byte(f.Program), Sum: [32]byte(f.Program)}
		if f.Sum != nil {
			row.Sum = [32]byte(f.Sum)
		}
		if f.Meta != nil {
			row.Header = *f.Meta
		}
		p.index.Frames = append(p.index.Frames, row)
	}
	return nil
}

func l44U(dst []byte, x int) []byte { return binary.AppendUvarint(dst, uint64(x)) }
func l44Blob(dst, data []byte) []byte {
	if data == nil {
		return append(dst, 0)
	}
	dst = l44U(dst, len(data)+1)
	return append(dst, data...)
}
func l44Flags(x ...bool) byte {
	var f byte
	for i, v := range x {
		if v {
			f |= 1 << i
		}
	}
	return f
}

func l44Meta(dst []byte, m repIRBlockMeta) []byte {
	dst = append(dst, l44Flags(m.Final, m.Pred, m.AutoPad), byte(m.Kind), m.PadBits, m.PadLen, m.HLIT, m.HDIST, m.HCLEN)
	dst = l44U(dst, m.StoredLen)
	dst = append(dst, m.CLLens[:]...)
	if m.CLSyms == nil {
		return append(dst, 0)
	}
	dst = l44U(dst, len(m.CLSyms)+1)
	for _, v := range m.CLSyms {
		dst = append(dst, v.Sym, v.Extra)
	}
	return dst
}
func l44Packed(p *deflateTranslatePlan, dict bool) []byte {
	i := &p.index
	dst := make([]byte, 0, 64*len(i.Frames)+32*len(i.Sources))
	for _, v := range []int{i.BaseSize, i.Size, i.HeaderLen, i.DeflateLen, len(i.Sources), len(i.Frames)} {
		dst = l44U(dst, v)
	}
	dst = append(dst, i.Root[:]...)
	dst = append(dst, i.Tail, i.Pad)
	dst = l44Blob(dst, i.Header)
	dst = l44Blob(dst, i.Trailer)
	for j, id := range i.Sources {
		dst = append(dst, id[:]...)
		dst = l44U(dst, i.SourceSizes[j])
	}
	tCount := 0
	if i.SourceTables != nil {
		tCount = len(i.SourceTables) + 1
	}
	dst = l44U(dst, tCount)
	tableAtoms := map[string]int{}
	for _, v := range i.SourceTables {
		t := l44Blob(nil, v.Lit)
		t = l44Blob(t, v.Dist)
		if dict {
			key := string(t)
			if id, ok := tableAtoms[key]; ok {
				dst = l44U(dst, id+1)
				continue
			}
			tableAtoms[key] = len(tableAtoms)
			dst = append(dst, 0)
		}
		dst = append(dst, t...)
	}
	return l44PackedRows(dst, i.Frames, dict)
}

func l44PackedRows(dst []byte, frames []translateFrame, dict bool) []byte {
	headerAtoms := map[string]int{}
	for _, f := range frames {
		meta := !reflect.DeepEqual(f.Header, repIRBlockMeta{})
		alias := f.Program == f.Sum
		dst = append(dst, l44Flags(f.Raw, alias, meta))
		dst = l44U(dst, f.End-f.Start)
		dst = append(dst, f.Program[:]...)
		if !alias {
			dst = append(dst, f.Sum[:]...)
		}
		if !meta {
			continue
		}
		n := f.Header.NTokens
		m := f.Header
		m.NTokens = 0
		dst = l44U(dst, n)
		if dict {
			key := string(l44Meta(nil, m))
			if id, ok := headerAtoms[key]; ok {
				dst = l44U(dst, id+1)
				continue
			}
			headerAtoms[key] = len(headerAtoms)
			dst = append(dst, 0)
		}
		dst = l44Meta(dst, m)
	}
	return dst
}

type l44Reader struct {
	b   []byte
	err bool
}

func (r *l44Reader) take(n int) []byte {
	if r.err || n < 0 || n > len(r.b) {
		r.err = true
		return nil
	}
	p := r.b[:n]
	r.b = r.b[n:]
	return p
}
func (r *l44Reader) u(max int) int {
	if r.err {
		return 0
	}
	v, n := binary.Uvarint(r.b)
	if n <= 0 || v > uint64(max) {
		r.err = true
		return 0
	}
	r.b = r.b[n:]
	return int(v)
}
func (r *l44Reader) octet() byte {
	b := r.take(1)
	if len(b) < 1 {
		return 0
	}
	return b[0]
}
func (r *l44Reader) blob(max int) []byte {
	n := r.u(max + 1)
	if n == 0 {
		return nil
	}
	return slices.Clone(r.take(n - 1))
}
func (r *l44Reader) digest() (id [32]byte) { copy(id[:], r.take(32)); return id }
func (r *l44Reader) meta() repIRBlockMeta {
	flags := r.octet()
	if flags > 7 {
		r.err = true
	}
	out := repIRBlockMeta{Final: flags&1 != 0, Pred: flags&2 != 0, AutoPad: flags&4 != 0,
		Kind: repDFBlockKind(r.octet()), PadBits: r.octet(), PadLen: r.octet(), HLIT: r.octet(), HDIST: r.octet(), HCLEN: r.octet()}
	out.StoredLen = r.u(bitPatchMaxObject)
	copy(out.CLLens[:], r.take(19))
	n := r.u(321)
	if n != 0 {
		out.CLSyms = make([]repDFCLSym, n-1)
		for j := range out.CLSyms {
			out.CLSyms[j] = repDFCLSym{Sym: r.octet(), Extra: r.octet()}
		}
	}
	return out
}
func l44ParsePacked(p *deflateTranslatePlan, data []byte, dict bool) error {
	r := l44Reader{b: data}
	i := &p.index
	i.BaseSize, i.Size, i.HeaderLen, i.DeflateLen = r.u(bitPatchMaxObject), r.u(bitPatchMaxObject), r.u(bitPatchMaxObject), r.u(bitPatchMaxObject)
	s, n := r.u(bitPatchMaxSourceRecords), r.u(4096)
	i.Root = r.digest()
	i.Tail, i.Pad = r.octet(), r.octet()
	i.Header, i.Trailer = r.blob(bitPatchMaxObject), r.blob(8)
	if r.err || s > len(r.b)/33 {
		return errDeflateTranslate
	}
	i.Sources = make([][32]byte, s)
	i.SourceSizes = make([]int, s)
	for j := range i.Sources {
		i.Sources[j] = r.digest()
		i.SourceSizes[j] = r.u(repDirectMax)
	}
	tCount := r.u(4097)
	if tCount > 0 {
		i.SourceTables = make([]translateSourceBlock, tCount-1)
		var atoms []translateSourceBlock
		for j := range i.SourceTables {
			if dict {
				id := r.u(len(atoms))
				if id > 0 {
					i.SourceTables[j] = atoms[id-1]
					continue
				}
			}
			row := translateSourceBlock{Lit: r.blob(288), Dist: r.blob(32)}
			i.SourceTables[j] = row
			if dict {
				atoms = append(atoms, row)
			}
		}
	}
	frames, _, err := l44ParseRows(&r, n, 0, i.DeflateLen*8, dict)
	i.Frames = frames
	return err
}

func l44ParseRows(r *l44Reader, n, at, limit int, dict bool) ([]translateFrame, int, error) {
	if r.err || n > len(r.b)/34 {
		return nil, at, errDeflateTranslate
	}
	frames := make([]translateFrame, n)
	var headerAtoms []repIRBlockMeta
	for j := range frames {
		flags := r.octet()
		if flags > 7 {
			r.err = true
		}
		width := r.u(translateMaxFrameBits)
		if width < 1 || width > limit-at {
			return nil, at, errDeflateTranslate
		}
		f := translateFrame{Start: at, End: at + width, Raw: flags&1 != 0, Program: r.digest()}
		f.Sum = f.Program
		if flags&2 == 0 {
			f.Sum = r.digest()
		}
		if flags&4 != 0 {
			n := r.u(1 << 20)
			id := 0
			if dict {
				id = r.u(len(headerAtoms))
			}
			if id == 0 {
				f.Header = r.meta()
				if dict {
					headerAtoms = append(headerAtoms, f.Header)
				}
			} else {
				f.Header = headerAtoms[id-1]
			}
			f.Header.NTokens = n
		}
		frames[j] = f
		at += width
	}
	if r.err || len(r.b) != 0 {
		return nil, at, errDeflateTranslate
	}
	return frames, at, nil
}

func l44Encode(p *deflateTranslatePlan, form string, compress bool) (wire, plain []byte, err error) {
	var kind byte
	switch form {
	case "json64":
		kind = 1
		plain, err = l44JSBytes(p)
	case "packed":
		kind = 2
		plain = l44Packed(p, false)
	case "dictionary":
		kind = 3
		plain = l44Packed(p, true)
	default:
		panic(form)
	}
	if err != nil {
		return
	}
	wire = binary.LittleEndian.AppendUint32(nil, uint32(p.baseOffset))
	wire = append(wire, p.mode, kind, l44Flags(compress))
	payload := plain
	if compress {
		payload = xdDeflate(plain, packPriceLevel)
	}
	return append(wire, payload...), plain, nil
}

func l44Decode(wire []byte) (*deflateTranslatePlan, error) {
	if len(wire) < 9 || len(wire) > repDirectMax || wire[4] > translateRelativeMode || wire[6] > 1 {
		return nil, errDeflateTranslate
	}
	p := &deflateTranslatePlan{baseOffset: int(binary.LittleEndian.Uint32(wire)), mode: wire[4], corrected: wire[4] == 1}
	body := wire[7:]
	var e error
	if wire[6] == 1 {
		body, e = xdInflate(body, 4<<20)
		if e != nil {
			return nil, e
		}
	}
	if len(body) > 4<<20 {
		return nil, errDeflateTranslate
	}
	switch wire[5] {
	case 1:
		e = l44ParseJS(p, body)
	case 2:
		e = l44ParsePacked(p, body, false)
	case 3:
		e = l44ParsePacked(p, body, true)
	default:
		e = errDeflateTranslate
	}
	if e != nil {
		return nil, e
	}
	return l44ValidateTranslate(p)
}

// Native physical pack only: no production alternate recipe admission,
// namespace writes, or changed feature gates.
func l44NativePack3629(t *testing.T, target []byte, closure []repMember, compactBody []byte, data map[[32]byte][]byte, compact, legacy []byte, legacyErr error) {
	t.Helper()
	type metrics struct {
		Logical, Allocated int64
		Files              int
	}
	stage := func(body, recipe []byte, alt bool) metrics {
		root := t.TempDir()
		s, e := OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.newPackBuilder(tierHot, newCompressor(true), len(closure)+1)
		if e != nil {
			t.Fatal(e)
		}
		defer b.Abort()
		seen := map[[32]byte]bool{}
		add := func(p []byte) [32]byte {
			id := sha256.Sum256(p)
			if !seen[id] {
				seen[id] = true
				b.Add(id, p)
			}
			return id
		}
		for _, m := range closure {
			p, ok := data[m.SHA]
			if !ok || add(p) != m.SHA {
				t.Fatal("actual native immutable member")
			}
		}
		id := add(body)
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.publishPack(tierHot, path, entries); e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		got, e := s.casRead(id)
		if e != nil || !bytes.Equal(got, body) || sha256.Sum256(got) != id {
			t.Fatal("native representation readback", e)
		}
		rec, e := unmarshalRep(got, repProdLimits)
		if e != nil || !bytes.Equal(rec.Recipe, recipe) {
			t.Fatal("native parsed direct recipe", e)
		}
		var plan *deflateTranslatePlan
		if alt {
			plan, e = l44Decode(rec.Recipe)
		} else {
			plan, e = parseDeflateTranslate(rec.Recipe)
		}
		if e != nil {
			t.Fatal(e)
		}
		fetch := func(id [32]byte) ([]byte, error) {
			p, e := s.casRead(id)
			if e != nil {
				return nil, e
			}
			if sha256.Sum256(p) != id {
				return nil, fmt.Errorf("physical member identity")
			}
			return p, nil
		}
		out, _, e := plan.read(0, len(target), len(rec.Recipe), fetch)
		if e != nil || !bytes.Equal(out, target) {
			t.Fatal("native physical whole", e)
		}
		for _, off := range []int{0, len(target) / 2, max(0, len(target)-128)} {
			n := min(128, len(target)-off)
			q, _, e := plan.read(off, n, len(rec.Recipe), fetch)
			if e != nil || !bytes.Equal(q, target[off:off+n]) {
				t.Fatal("native physical selected", e)
			}
		}
		var m metrics
		e = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(path, packFileSuffix) {
				return nil
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			m.Files++
			m.Logical += info.Size()
			if st, ok := info.Sys().(*syscall.Stat_t); ok {
				m.Allocated += st.Blocks * 512
			} else {
				m.Allocated += info.Size()
			}
			return nil
		})
		if e != nil || m.Files == 0 {
			t.Fatal("native pack accounting", e, m)
		}
		return m
	}
	next := stage(compactBody, compact, true)
	if legacyErr != nil {
		t.Logf("actual native compact direct only pack=%+v", next)
		return
	}
	stock := repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: closure, Recipe: legacy}
	body, e := stock.marshal()
	if e != nil {
		t.Fatal(e)
	}
	if len(body) > repDirectMax {
		t.Logf("actual native compact direct only (legacy complete cap) pack=%+v", next)
		return
	}
	old := stage(body, legacy, false)
	t.Logf("actual native same membership pack legacy=%+v compact=%+v", old, next)
}
