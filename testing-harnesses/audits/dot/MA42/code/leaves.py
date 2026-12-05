"""Resolve leaves by streamed object identity; keep bytes for possible parents."""
from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
if mode in ('leaf-full','leaf-delta','leaf-all'):
 repl('''register := func(i int, t repGTObjType, payload []byte, depth int) error {
		e := &p.Entries[i]
		e.Type, e.RSize, e.Depth = t, int64(len(payload)), depth
		e.ID = repGTObjectID(p.Algo, t, payload)''','''registerID := func(i int, t repGTObjType, size int64, id, payload []byte, depth int) error {
		e := &p.Entries[i]
		e.Type, e.RSize, e.Depth, e.ID = t, size, depth, id''')
 repl('''	for _, r := range roots {
		e := &p.Entries[r]
		pl, err := p.Inflate(r)''','''	register := func(i int, t repGTObjType, payload []byte, depth int) error {
		return registerID(i, t, int64(len(payload)), repGTObjectID(p.Algo, t, payload), payload, depth)
	}
	for _, r := range roots {
		e := &p.Entries[r]
		pl, err := p.Inflate(r)''')
if mode in ('leaf-full','leaf-all'):
 repl('''		pl, err := p.Inflate(r)
		if err != nil''','''		// An unresolved earlier/later REF child can name a root by its
		// computed identity, so do not discard bytes while any REF waits.
		if len(refWait) == 0 && len(ofsKids[r]) == 0 {
			t := repGTObjType(e.Kind)
			h := p.Algo.New()
			h.Write(repGTCanonHeader(t, e.Size))
			if err := p.InflateTo(r, h); err != nil {
				return st, err
			}
			st.Inflated += e.Size
			st.Full++
			if err := registerID(r, t, e.Size, h.Sum(nil), nil, 0); err != nil {
				return st, err
			}
			continue
		}
		pl, err := p.Inflate(r)
		if err != nil''')
if mode in ('leaf-delta','leaf-all'):
 # Same emit/check sequence, with one explicit consumer per emitted span.
 a=s.index('func repGTApplyDelta(')
 b=s.index('// Port source: zeros3-z3/gitz3/gitz3.go',a)
 fragment=s[a:b]
 assert fragment.count('out := make([]byte, 0, tgt)')==1
 stream=fragment.replace('func repGTApplyDelta(base, d []byte, maxOut int64) ([]byte, error) {','func repGTDeltaID(a repGTAlgo, t repGTObjType, base, d []byte, maxOut int64) ([]byte, error) {')
 stream=stream.replace('out := make([]byte, 0, tgt)','''h := a.New()
	h.Write(repGTCanonHeader(t, int64(tgt)))
	var out uint64''')
 stream=stream.replace('uint64(len(out))','out').replace('out = append(out, ins...)','h.Write(ins)\n\t\t\tout += uint64(len(ins))').replace('out = append(out, base[off:off+size]...)','h.Write(base[off : off+size])\n\t\tout += size').replace('out, declared %d", len(out), tgt','out, declared %d", out, tgt').replace('produced %d bytes, declared %d", len(out), tgt','produced %d bytes, declared %d", out, tgt').replace('return out, nil','return h.Sum(nil), nil')
 s=s[:b]+'// repGTDeltaID checks every delta span and hashes it without materializing an unneeded leaf.\n'+stream+s[b:]
 repl('''			out, err := repGTApplyDelta(f.payload, d, lim.MaxObjectSize)
			if err != nil''','''			t, depth := p.Entries[f.idx].Type, p.Entries[f.idx].Depth+1
			if len(refWait) == 0 && len(ofsKids[k]) == 0 {
				id, err := repGTDeltaID(p.Algo, t, f.payload, d, lim.MaxObjectSize)
				if err != nil {
					return st, err
				}
				ke.Base = f.idx
				st.Delta++
				if err := registerID(k, t, int64(tgt), id, nil, depth); err != nil {
					return st, err
				}
				continue
			}
			out, err := repGTApplyDelta(f.payload, d, lim.MaxObjectSize)
			if err != nil''')
if mode=='clear-stack':
 repl('''			if f.next >= len(f.kids) {
				stack = stack[:len(stack)-1]''','''			if f.next >= len(f.kids) {
				*f = frame{}
				stack = stack[:len(stack)-1]''')
if mode not in ('leaf-full','leaf-delta','leaf-all','clear-stack'): raise ValueError(mode)
Path(dst).write_text(s)
