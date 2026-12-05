from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()
def scope(s,a,b,f):
    i=s.index(a);j=s.index(b,i+len(a))
    return s[:i]+f(s[i:j])+s[j:]
def footer(f):
    a=f.index('\tvar m [8]byte')
    b=f.index('\tvar f repSSFooter',a)
    f=f[:a]+'''	// Known formats all fit in one short suffix. If a ReaderAt cannot
	// supply the larger suffix, retain the old magic-first retry semantics.
	var scratch [repSSversionedFooterLen]byte
	suffix := scratch[:min(size, repSSversionedFooterLen)]
	cached := repSSreadFull(r, suffix, size-int64(len(suffix))) == nil
	var magic uint64
	if cached {
		magic = binary.LittleEndian.Uint64(suffix[len(suffix)-8:])
	} else {
		var m [8]byte
		if err := repSSreadFull(r, m[:], size-8); err != nil {
			return repSSFooter{}, err
		}
		magic = binary.LittleEndian.Uint64(m[:])
	}
'''+f[b:]
    a='''		var b [repSSlegacyFooterLen]byte
		if err := repSSreadFull(r, b[:], size-repSSlegacyFooterLen); err != nil {
			return f, err
		}'''
    b='''		b := suffix[len(suffix)-repSSlegacyFooterLen:]
		if !cached {
			b = scratch[:repSSlegacyFooterLen]
			if err := repSSreadFull(r, b, size-repSSlegacyFooterLen); err != nil {
				return f, err
			}
		}'''
    assert a in f
    f=f.replace(a,b,1)
    a='''		var b [repSSversionedFooterLen]byte
		if err := repSSreadFull(r, b[:], size-repSSversionedFooterLen); err != nil {
			return f, err
		}'''
    b='''		b := scratch[:]
		if !cached {
			if err := repSSreadFull(r, b, size-repSSversionedFooterLen); err != nil {
				return f, err
			}
		}'''
    assert a in f
    return f.replace(a,b,1)
foot=scope(s,'func repSSReadFooter(', 'func repSSreadFull(',footer)
def split(f):
    f=f.replace('''	lim = lim.norm()
	if int64(len(b)) > lim.MaxRecipe {''','''	return repSSParseRecipeParts(b, nil, false, lim)
}

// The native bridge already owns the digest identities. A split parse validates
// the exact wire-equivalent total and digest count, without stitching a
// temporary copy of the immutable recipe and members together.
func repSSParseRecipeParts(b []byte, members []repMember, split bool, lim repSSLimits) (*repSSRecipe,error) {
	lim = lim.norm()
	if int64(len(b)) > lim.MaxRecipe || split && int64(len(members)) > (lim.MaxRecipe-int64(len(b)))/sha256.Size {''',1)
    a=f.index('\tn := rec.members()')
    f=f[:a]+'''	n := rec.members()
	if split {
		if r.pos != len(b) || len(members) != n {
			return nil, repSSrecipeErr("split recipe has %d trailing bytes or %d member identities; expected 0 and %d", len(b)-r.pos, len(members), n)
		}
		rec.Digests = make([]repSSID, n)
		for i := range members {
			rec.Digests[i] = members[i].SHA
		}
		return rec, nil
	}
'''+f[a+len('\tn := rec.members()\n'):]
    return f
split_source=scope(s,'func repSSParseRecipe(', 'func repSSreadTrailers(',split)
def bridge(f):
    a=f.index('\trec := make')
    b=f.index('\tif err != nil {',f.index('\tparsed, err',a))
    return f[:a]+'''	for i := range c.Rep.Members {
		if c.Rep.Members[i].Role != repStored {
			return nil, fmt.Errorf("%w: SST member %d is not a stored component", errRepCorrupt, i)
		}
	}
	parsed, err := repSSParseRecipeParts(c.Rep.Recipe, c.Rep.Members, true, repStructuredSSTLimits())
'''+f[b:]
split_source=scope(split_source,'func repSCsstRecipe(', 'func (repSCsstDecoder) Decode(',bridge)
def list_alloc(f):
    f=f.replace('''				prev := uint64(0)
''','''				if r.err == nil && nr > 0 {
					ex.Restarts = make([]uint32, 0, min(nr, 64))
				}
				prev := uint64(0)
''',1)
    f=f.replace('''				for k := uint32(0); k < bl.Entries && r.err == nil; k++ {
''','''				if r.err == nil && bl.Entries > 0 {
					ex.Shared = make([]uint32, 0, min(bl.Entries, 128))
				}
				for k := uint32(0); k < bl.Entries && r.err == nil; k++ {
''',1)
    f=f.replace('''		var sum uint64
		for i := uint64(0); i < ng''','''		if r.err == nil && ng > 0 {
			rec.Groups = make([]uint32, 0, min(ng, 256))
		}
		var sum uint64
		for i := uint64(0); i < ng''',1)
    return f
allocated=scope(s,'func repSSParseRecipe(', 'func repSSreadTrailers(',list_alloc)
for name,x in [('footer',foot),('split',split_source),('alloc',allocated)]:
    Path('tmp',name,'zeros3.go').write_text(x)

def add_meta_walk(f):
    a=f.index('\tlim = lim.norm()')
    f=f[:a]+'''	return repSSWalkBlockMode(b,lim,fn,nil,true)
}

type repSSMetaPiece struct {
	shared, start, keyEnd, valueEnd int
	restart bool
}

// Validates the same block grammar with optional layout, keys or metadata
// cursor. Metadata observers only receive offsets, never publish state.
func repSSWalkBlockMode(b []byte, lim repSSLimits, fn func(i int,key,val []byte) error, piece func(repSSMetaPiece), keepLayout bool) (*repSSLayout,error) {
'''+f[a:]
    f=f.replace('''	var key []byte
	pos, ri, nextRestart''','''	var key []byte
	prevLen := 0
	pos, ri, nextRestart''',1)
    f=f.replace('shared > uint64(len(key))','shared > uint64(prevLen)',1)
    f=f.replace('shared, len(key), pos','shared, prevLen, pos',1)
    f=f.replace('''			l.RestartIdx = append(l.RestartIdx, l.Entries)''','''			if keepLayout {
				l.RestartIdx = append(l.RestartIdx, l.Entries)
			}''',1)
    old='''		key = append(key[:shared], b[hdr:hdr+int(nonShared)]...)
		val := b[hdr+int(nonShared) : hdr+int(nonShared)+int(vlen)]
		l.Shared = append(l.Shared, int(shared))
		if fn != nil {
			if err := fn(l.Entries, key, val); err != nil {
				return nil, err
			}
		}
		l.Entries++
		pos = hdr + int(nonShared) + int(vlen)'''
    new='''		keyEnd := hdr + int(nonShared)
		valueEnd := keyEnd + int(vlen)
		prevLen = int(shared)+int(nonShared)
		if keepLayout {
			l.Shared = append(l.Shared, int(shared))
		}
		if fn != nil {
			key = append(key[:shared], b[hdr:keyEnd]...)
			if err := fn(l.Entries, key, b[keyEnd:valueEnd]); err != nil {
				return nil, err
			}
		}
		if piece != nil {
			piece(repSSMetaPiece{int(shared),hdr,keyEnd,valueEnd,isRestart})
		}
		l.Entries++
		pos = valueEnd'''
    assert old in f
    return f.replace(old,new,1)
meta=scope(s,'func repSSWalkBlock(', 'func (l *repSSLayout) derivesFrom(', add_meta_walk)
def meta_cb(f):
    a=f.index('\tvar lay *repSSLayout')
    b=f.index('\n}\n',a)
    return f[:a]+'''	// Retain validated offsets only; callbacks get no prefix observation
	// unless the entire metadata block passed structural validation.
	var pieces []repSSMetaPiece
	if _,err=repSSWalkBlockMode(dec,lim,nil,func(p repSSMetaPiece){pieces=append(pieces,p)},false);err!=nil{return err}
	var key []byte
	for _,p := range pieces {
		key = append(key[:p.shared], dec[p.start:p.keyEnd]...)
		if err := fn(key,dec[p.keyEnd:p.valueEnd],p.restart);err!=nil{return err}
	}
	return nil'''+f[b:]
meta=scope(meta,'func repSSwalkMeta(', 'func repSSOpen(', meta_cb)
Path('tmp/meta/zeros3.go').write_text(meta)

def trailer_rd(f):
    start=f.index('\tkinds := make([]byte')
    f=f[:start]+'''	runStart := r.pos
	var total uint64
	for i := uint64(0); i < nr && r.err == nil; i++ {
		r.take(1)
		run := r.uv(uint64(n))
		if r.err != nil {
			return nil
		}
		total += run
		if total > uint64(n) || run == 0 {
			r.fail("trailer run")
			return nil
		}
	}
	if r.err != nil {
		return nil
	}
	if total != uint64(n) {
		r.fail("trailer runs cover %d of %d records",total,n)
		return nil
	}
	// The kind runs are already verified. Rewalk their compact bytes
	// while assigning sequence numbers, instead of allocating n kinds.
	runs := r.b[runStart:r.pos]
	out := make([]uint64, 0, n)
	prev := int64(0)
	var left uint64
	var kind byte
	for i := 0; i < n && r.err == nil; i++ {
		if left == 0 {
			kind = runs[0]
			v,k:=binary.Uvarint(runs[1:])
			left = v
			runs = runs[1+k:]
		}
		left--
		z := r.uv(math.MaxUint64)
		d := int64(z>>1) ^ -int64(z&1)
		prev += d
		if prev < 0 || prev >= 1<<56 {
			r.fail("sequence number")
			return nil
		}
		out = append(out, uint64(prev)<<8|uint64(kind))
	}
	return out
}

'''
    return f
trail=scope(s,'func repSSreadTrailers(', 'func (r *repSSRecipe) members(',trailer_rd)
p=Path('tmp/trailers/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(trail)

# Native split parse held only for one decoder/expand call. No copy of
# immutable members is needed to look up each already declared digest.
x=split_source
i=x.index('type repSSRecipe struct {')
j=x.index('\n}',i)
x=x[:j]+'''\n\tborrowedMembers []repMember // only for the native split parser'''+x[j:]
i=x.index('func repSSParseRecipeParts(')
j=x.index('func repSSreadTrailers(',i)
f=x[i:j]
f=f.replace('''		rec.Digests = make([]repSSID, n)
		for i := range members {
			rec.Digests[i] = members[i].SHA
		}
		return rec, nil''','''		rec.borrowedMembers = members
		return rec, nil''',1)
x=x[:i]+f+x[j:]
i=x.index('func (r *repSSRecipe) members(')
x=x[:i]+'''func (r *repSSRecipe) digest(i int) repSSID {
	if r.borrowedMembers != nil {
		return r.borrowedMembers[i].SHA
	}
	return r.Digests[i]
}

func (r *repSSRecipe) digestCount() int {
	if r.borrowedMembers != nil {
		return len(r.borrowedMembers)
	}
	return len(r.Digests)
}

'''+x[i:]
x=x.replace('c.get(c.rec.Digests[g*c.S+s])','c.get(c.rec.digest(g*c.S+s))',1)
a=x.index('func repSSDecodeParsed(');b=x.index('// Port source: zeros3-z3/sstz3/doc.go',a)
f=x[a:b].replace('get(rec.Digests[bi])','get(rec.digest(bi))',1).replace('get(rec.Digests[len(rec.Digests)-1])','get(rec.digest(rec.digestCount()-1))',1)
x=x[:a]+f+x[b:]
a=x.index('func (r *repSSRecipe) Marshal(');b=x.index('func repSSappendTrailers(',a)
f=x[a:b]
old='''	for _, d := range r.Digests {
		b = append(b, d[:]...)
	}'''
new='''	for i:=0;i<r.digestCount();i++ {
		id:=r.digest(i)
		b = append(b, id[:]...)
	}'''
assert old in f
f=f.replace(old,new,1).replace('len(r.Digests) * 32','r.digestCount() * 32')
x=x[:a]+f+x[b:]
p=Path('tmp/borrow/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(x)

# CRC32C over one contiguous prefix is the same masked checksum of payload
# followed by the single compression-type byte; no trailer bytes are omitted.
def crc(f):
    old='crc32.Update(crc32.Checksum(b.Payload, repSScastagnoli), repSScastagnoli, b.Trailer[:1])'
    assert old in f
    return f.replace(old,'crc32.Checksum(buf[:h.Size+1], repSScastagnoli)',1)
fp=scope(foot,'func repSSReadBlock(', 'var repSScastagnoli',crc)
p=Path('tmp/footer-crc/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(fp)
