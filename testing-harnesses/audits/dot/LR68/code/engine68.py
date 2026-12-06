"""Generate an experimental CLR-only short-prefix engine patch."""
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
old="type repIXPrefixIndex struct {\n"
assert s.count(old)==1
s=s.replace(old,old+"\tclrWords *repIXCLWords\n",1)
where=s.index("// Port source: zeros3-z3/idxref/idxref.go\n// Collisions is the number")
s=s[:where]+'''// repIXCLWords supports a CLR-local immutable prefix set only. Keep
// the general full-identity path for DEX and for CLR wide/duplicate sets.
type repIXCLWords struct {
	keys, inverse []uint32
}

func (p *repIXPrefixIndex) compactCLR() bool {
	if len(p.ids) < 512 || p.k0 < 1 || p.k0 > 4 {
		return false
	}
	for _, w := range p.widths {
		if w < uint8(p.k0) || w > 4 {
			return false
		}
	}
	x := &repIXCLWords{keys: make([]uint32, len(p.ids)), inverse: make([]uint32, len(p.ids))}
	for rank, id := range p.order {
		x.keys[rank] = binary.BigEndian.Uint32(p.ids[id][:4])
		x.inverse[id] = uint32(rank)
	}
	p.clrWords = x
	p.ids = nil
	return true
}

func (p *repIXPrefixIndex) getCLRWord(b []byte) (uint32, []byte, error) {
	if len(b) < p.k0 {
		return 0, nil, repIXbad("reference stream truncated")
	}
	lo, hi := 0, len(p.order)
	if len(p.bucket) != 0 {
		j := int(b[0])
		lo, hi = int(p.bucket[j]), int(p.bucket[j+1])
	}
	var buf [4]byte
	copy(buf[:], b)
	word := binary.BigEndian.Uint32(buf[:])
	keys := p.clrWords.keys
	i := lo + sort.Search(hi-lo, func(i int) bool { return keys[lo+i] >= word })
	for j := max(lo, i-1); j <= i && j < hi; j++ {
		id := p.order[j]
		n := int(p.widths[id])
		if len(b) >= n && (keys[j]^word) >> uint(8*(4-n)) == 0 {
			return id, b[n:], nil
		}
	}
	// A failed word probe still distinguishes a missing key from an
	// unavailable next byte, exactly as the full-width decoder does.
	for n := p.k0; n <= 4; n++ {
		if n > len(b) {
			return 0, nil, repIXbad("reference stream truncated")
		}
		shift := uint(8*(4-n))
		v := word >> shift
		l := lo + sort.Search(hi-lo, func(i int) bool { return keys[lo+i] >> shift >= v })
		h := l + sort.Search(hi-l, func(i int) bool { return keys[l+i] >> shift > v })
		if h-l == 1 {
			return p.order[l], b[n:], nil
		}
		if l == h {
			break
		}
		lo, hi = l, h
	}
	return 0, nil, repIXbad("reference to an unknown identity")
}

''' + s[where:]
s=s.replace('func (p *repIXPrefixIndex) Len() int { return len(p.ids) }',
            'func (p *repIXPrefixIndex) Len() int { return len(p.widths) }',1)
old='''	if uint64(i) >= uint64(len(p.ids)) {
		return dst, repIXbad("reference %d outside table of %d", i, len(p.ids))
	}
	n := int(p.widths[i])'''
new='''	if uint64(i) >= uint64(len(p.widths)) {
		return dst, repIXbad("reference %d outside table of %d", i, len(p.widths))
	}
	n := int(p.widths[i])
	if c := p.clrWords; c != nil {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], c.keys[c.inverse[i]])
		return append(dst, b[:n]...), nil
	}'''
assert s.count(old)==1
s=s.replace(old,new,1)
old='func (p *repIXPrefixIndex) Get(b []byte) (uint32, []byte, error) {'
assert s.count(old)==1
s=s.replace(old,old+'''
	if p.clrWords != nil {
		return p.getCLRWord(b)
	}''',1)
i=s.index('func (c *repCLCtx) classIndex')
j=s.index("\n}\n",i)+3
blk=s[i:j]
old='return repIXBuildClassIndex(handles, ids, k, true)'
assert blk.count(old)==1
blk=blk.replace(old,'''ix := repIXBuildClassIndex(handles, ids, k, true)
	ix.pi.compactCLR()
	return ix''')
s=s[:i]+blk+s[j:]
Path(b).write_text(s)
