from pathlib import Path
import sys
src,dst,*flags=sys.argv[1:]
s=Path(src).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:100])
 s=s.replace(a,b)
if 'order' in flags:
 lo=s.index('func repDXcheckUnique(');hi=s.index('\n// Port source:',lo)
 f=s[lo:hi]
 old=f
 f='''func repDXcheckedOrder(sp repDXSpace, ids []repDXIdentity) ([]uint32, error) {
 order := make([]uint32, len(ids))
 for i := range order { order[i] = uint32(i) }
 slices.SortFunc(order, func(a,b uint32) int { return bytes.Compare(ids[a][:], ids[b][:]) })
 for i:=1; i<len(order); i++ {
  if ids[order[i-1]] == ids[order[i]] {
   return nil, fmt.Errorf("%w: duplicate %s identity (ambiguous)", repDXErrUnsupported, sp.String())
  }
 }
 return order, nil
}
'''
 # Existing non-encode callsites are preserved if a future integration adds any.
 s=s[:hi]+"\n"+f+s[hi:]
 old='''	for sp := repDXSpString; sp <= repDXSpMethod; sp++ {
		if err := repDXcheckUnique(sp, tb.ID[sp]); err != nil {
			return nil, err
		}
	}
	if cfg.Observe != nil {'''
 new='''	var orders [repDXnumSpaces][]uint32
	for sp := repDXSpString; sp <= repDXSpMethod; sp++ {
		orders[sp], err = repDXcheckedOrder(sp, tb.ID[sp])
		if err != nil {
			return nil, err
		}
	}
	if cfg.Observe != nil {'''
 sub(old,new)
 sub('pi[sp] = repIXNewPrefixIndex(tb.ID[sp], repDXspaceK0(k0, cfg.Auto, len(tb.ID[sp])))','pi[sp] = repIXPrefixFromOrder(tb.ID[sp], repDXspaceK0(k0, cfg.Auto, len(tb.ID[sp])), orders[sp])')
if 'geom' in flags:
 start=s.index('func repDXParse(');end=s.index('\n// Port source: zeros3-z3/dexz3/ident.go',start)
 part=s[start:end]
 orig=part
 part=part.replace('	// exact partition: each mapped section runs to the next one; the last (map) has a known extent\n','	// exact partition: each mapped section runs to the next one; the last (map) has a known extent\n	f.Spans = make([]repDXSpan, 0, len(f.Map))\n')
 part=part.replace('	var out []repDXSpan\n	var pos int64','	out := make([]repDXSpan, 0, len(f.Spans)+4)\n	var pos int64')
 part=part.replace('	// the data section must lie inside the file and contain every data item section\n	sort.SliceStable(f.Spans, func(i, j int) bool { return f.Spans[i].Off < f.Spans[j].Off })\n','	// The validated map order and in-place gap insertion already order spans.\n')
 assert part!=orig
 s=s[:start]+part+s[end:]
if 'hash' in flags:
 sub('out[i] = repDXhash(\'T\', S[v][:])','''var raw [33]byte
		raw[0] = 'T'
		copy(raw[1:], S[v][:])
		out[i] = sha256.Sum256(raw[:])''')
 sub("out[i] = repDXhash('F', T[c][:], T[ty][:], S[nm][:])","out[i] = repDXhashThree('F', T[c], T[ty], S[nm])")
 sub("out[i] = repDXhash('M', T[c][:], P[pr][:], S[nm][:])","out[i] = repDXhashThree('M', T[c], P[pr], S[nm])")
 sub('func repDXhash(tag byte, parts ...[]byte) repDXIdentity { return repIXHash(tag, parts...) }','''func repDXhash(tag byte, parts ...[]byte) repDXIdentity { return repIXHash(tag, parts...) }

func repDXhashThree(tag byte, a, b, c repDXIdentity) repDXIdentity {
 var raw [97]byte
 raw[0] = tag
 copy(raw[1:33], a[:])
 copy(raw[33:65], b[:])
 copy(raw[65:], c[:])
 return sha256.Sum256(raw[:])
}
''')
if 'memwin' in flags:
 start=s.index('func (x *repDXrd) get(');end=s.index('func repDXle16',start)
 part=s[start:end]
 part=part.replace('	if n > repDXwinSize {','''	win := repDXwinSize
	// Only an already materialized byte image with this exact declared size
	// can use a smaller read window without a different source I/O contract.
	if r, ok := x.r.(*bytes.Reader); ok && r.Size() == x.size {
		win = 256
	}
	if n > win {''')
 part=part.replace('w := int64(repDXwinSize)','w := int64(win)').replace('make([]byte, repDXwinSize)','make([]byte, win)')
 s=s[:start]+part+s[end:]

Path(dst).write_text(s)
