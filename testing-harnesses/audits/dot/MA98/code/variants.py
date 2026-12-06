from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:3]); opts=set(sys.argv[3:]);s=base.read_text()
def edit(fn,a,b):
 global s
 begin=s.index('func '+fn+'(')
 end=s.find('\n// Port source:',begin+1)
 if end<0 or fn=='(r *repTCReader) Skip':
  end=s.index('\n// ---- Q10 DRAFT',begin)
 part=s[begin:end]
 assert part.count(a)==1,(fn,a,part.count(a))
 s=s[:begin]+part.replace(a,b)+s[end:]
if "first" in opts:
 edit('(r *repTCReader) uvarint','''var v uint64
	for i := 0; i < maxBytes; i++ {''','''if maxBytes > 0 && r.pos < len(r.b) {
		a := r.b[r.pos]
		if a < 0x80 {
			r.pos++
			return uint64(a), nil
		}
		if maxBytes >= 2 && len(r.b)-r.pos >= 2 {
			b := r.b[r.pos+1]
			if b < 0x80 {
				r.pos += 2
				return uint64(a&0x7f) | uint64(b)<<7, nil
			}
		}
	}
	var v uint64
	for i := 0; i < maxBytes; i++ {''')
if "varword" in opts:
 assert "first" in opts
 edit('(r *repTCReader) uvarint','''}
	var v uint64
	for i := 0; i < maxBytes; i++ {''','''}
	// Complete short sequences can be decoded with a bounded view. Leave
	// incomplete/overflow sequences to the original position-aware loop.
	if r.Remaining() >= 8 && maxBytes >= 8 {
		term := ^binary.LittleEndian.Uint64(r.b[r.pos:]) & 0x8080808080808080
		if term != 0 {
			k := bits.TrailingZeros64(term)/8 + 1
			v, _ := binary.Uvarint(r.b[r.pos:r.pos+k])
			r.pos += k
			return v, nil
		}
	}
	var v uint64
	for i := 0; i < maxBytes; i++ {''')
if "fixed" in opts:
 edit('(r *repTCReader) Skip','''r.depth++
		defer func() { r.depth-- }()
		for i := 0; i < n; i++ {''','''r.depth++
		defer func() { r.depth-- }()
		if r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		for i := 0; i < n; i++ {''')
 edit('(r *repTCReader) Skip','''r.depth++
		defer func() { r.depth-- }()
		for i := uint64(0); i < n; i++ {''','''r.depth++
		defer func() { r.depth-- }()
		if r.repSkipFixed(int(n), kt, vt) {
			return nil
		}
		for i := uint64(0); i < n; i++ {''')
 at=s.index('\n// ---- Q10 DRAFT',s.index('func (r *repTCReader) Skip('))
 s=s[:at]+'''
// repSkipFixed skips only complete batches whose state transitions cannot fail.
// On a short buffer, depth or value limit, the scalar path preserves the first
// failing element, error priority and consumed position.
func (r *repTCReader) repSkipFixed(n int, a, b repTCType) bool {
	width, vals := 0, 0
	for _, t := range [2]repTCType{a, b} {
		switch t {
		case repTCStop:
		case repTCBoolTrue, repTCBoolFalse:
			width++
		case repTCByte:
			width++
			vals++
		case repTCDouble:
			width += 8
			vals++
		default:
			return false
		}
	}
	if width==0 || n > r.Remaining()/width {
		return false
	}
	if vals != 0 && (r.depth >= r.lim.MaxDepth || n > (r.lim.MaxValues-r.values)/vals) {
		return false
	}
	r.pos += n*width
	r.values += n*vals
	return true
}
'''+s[at:]
if "shortwords" in opts:
 assert "fixed" in opts
 edit('(r *repTCReader) Skip','''if r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		for i := 0; i < n; i++ {''','''if r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		for i := 0; i < n; i++ {
			if i+8 <= n && r.repSkipSmallVarints(et) {
				i += 7
				continue
			}''')
 at=s.index('\n// ---- Q10 DRAFT',s.index('func (r *repTCReader) repSkipFixed('))
 s=s[:at]+'''
// Eight terminal low bytes spell eight single-byte values. Never skip a
// continuation-started, short or budget-bound group.
func (r *repTCReader) repSkipSmallVarints(t repTCType) bool {
	switch t {
	case repTCI16, repTCI32, repTCI64:
	default:
		return false
	}
	if r.depth >= r.lim.MaxDepth || r.lim.MaxValues-r.values < 8 || r.Remaining() < 8 {
		return false
	}
	if binary.LittleEndian.Uint64(r.b[r.pos:])&0x8080808080808080 != 0 {
		return false
	}
	r.pos += 8
	r.values += 8
	return true
}
'''+s[at:]
if "struct" in opts:
 edit('(r *repTCReader) Struct','''func (r *repTCReader) Struct(fn func(id int16, t repTCType) error) error {
	if r.depth''','''func (r *repTCReader) Struct(fn func(id int16, t repTCType) error) error {
	return r.repStruct(fn, false)
}
func (r *repTCReader) repStruct(fn func(id int16, t repTCType) error, skip bool) error {
	if r.depth''')
 edit('(r *repTCReader) repStruct','''if err := fn(id, t); err != nil {
			return err
		}''','''if skip {
			if err := r.Skip(t); err != nil {
				return err
			}
		} else if err := fn(id, t); err != nil {
			return err
		}''')
 edit('(r *repTCReader) Skip','''return r.Struct(func(_ int16, ft repTCType) error { return r.Skip(ft) })''','''return r.repStruct(nil, true)''')
out.write_text(s)
if "gate" in opts:
 assert "shortwords" in opts
 edit('(r *repTCReader) Skip','''if r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		for i := 0; i < n; i++ {
			if i+8 <= n && r.repSkipSmallVarints(et) {''','''if n>=16 && r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		// Fast-skip is a win on a terminal-byte cluster, not an
		// unconditional per-item call on typical short metadata lists.
		words := n>=32 && et>=repTCI16 && et<=repTCI64 && r.Remaining()>=8 &&
			binary.LittleEndian.Uint64(r.b[r.pos:])&0x8080808080808080==0
		for i := 0; i < n; i++ {
			if words && i+8 <= n && r.repSkipSmallVarints(et) {''')
 edit('(r *repTCReader) Skip','''if r.repSkipFixed(int(n), kt, vt) {''','''if n>=16 && r.repSkipFixed(int(n), kt, vt) {''')
 out.write_text(s)
if "inline" in opts:
 assert "first" not in opts
 edit('(r *repTCReader) uvarint','''func (r *repTCReader) uvarint(maxBytes int) (uint64, error) {
	var v uint64''','''func (r *repTCReader) uvarint(maxBytes int) (uint64, error) {
	if maxBytes > 0 && r.pos < len(r.b) && r.b[r.pos] < 0x80 {
		v:=r.b[r.pos]
		r.pos++
		return uint64(v), nil
	}
	return r.repVarintSlow(maxBytes)
}
func (r *repTCReader) repVarintSlow(maxBytes int) (uint64,error) {
	var v uint64''')
 out.write_text(s)
if "prefix" in opts:
 assert "fixed" in opts and "shortwords" not in opts
 edit('(r *repTCReader) Skip','''if r.repSkipFixed(n, et, repTCStop) {
			return nil
		}
		for i := 0; i < n; i++ {''','''i := 0
		if n >= 16 {
			if r.repSkipFixed(n, et, repTCStop) {
				return nil
			}
			if et>=repTCI16 && et<=repTCI64 {
				i=r.repSkipTerminalPrefix(n)
			}
		}
		for ; i < n; i++ {''')
 edit('(r *repTCReader) Skip','''if r.repSkipFixed(int(n), kt, vt) {''','''if n>=16 && r.repSkipFixed(int(n), kt, vt) {''')
 at=s.index('\n// ---- Q10 DRAFT',s.index('func (r *repTCReader) repSkipFixed('))
 s=s[:at]+'''
// A terminal byte is an entire varint when encountered at a value boundary.
// Skip complete words before the first continuation. Scalar handling resumes
// at the same command boundary with the same remaining budget.
func (r *repTCReader) repSkipTerminalPrefix(n int) int {
	if r.depth>=r.lim.MaxDepth {
		return 0
	}
	lim:=min(n,r.Remaining(),r.lim.MaxValues-r.values)
	i:=0
	for i+8<=lim {
		if binary.LittleEndian.Uint64(r.b[r.pos+i:])&0x8080808080808080!=0 {
			break
		}
		i+=8
	}
	r.pos+=i
	r.values+=i
	return i
}
'''+s[at:]
 out.write_text(s)
if "outline" in opts:
 assert "prefix" in opts
 edit('(r *repTCReader) Skip','''if n >= 16 {
			if r.repSkipFixed(n, et, repTCStop) {
				return nil
			}
			if et>=repTCI16 && et<=repTCI64 {
				i=r.repSkipTerminalPrefix(n)
			}
		}''','''if n >= 16 {
			i=r.repSkipLargeList(n,et)
		}''')
 at=s.index('\n// ---- Q10 DRAFT',s.index('func (r *repTCReader) repSkipFixed('))
 s=s[:at]+'''
// Keep uncommon large collections out of the ordinary short-field body.
func (r *repTCReader) repSkipLargeList(n int, t repTCType) int {
	switch t {
	case repTCBoolTrue, repTCBoolFalse, repTCByte, repTCDouble:
		if r.repSkipFixed(n,t,repTCStop) {return n}
	case repTCI16, repTCI32, repTCI64:
		return r.repSkipTerminalPrefix(n)
	}
	return 0
}
'''+s[at:]
 out.write_text(s)
