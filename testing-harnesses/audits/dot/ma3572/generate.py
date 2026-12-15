from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k='type assemblePiece struct {\n'
assert s.count(k)==1
s=s.replace(k,k+'\tstoredScratch, decodedScratch []byte\n',1)
i=s.index('func (s *Store) readAssemblePiece(')
j=s.index('// mpPrefix',i)
v=s[i:j]
p='\tp.data, p.err = s.casReadH(p.sum, nil, h)'
assert v.count(p)==1
v=v.replace(p,'''	if ma3572ReuseSlot.Load() {
		// Borrow only this slot's arenas. Each worker returns the arenas
		// before signaling p.done; it may immediately read a different
		// slot while the consumer still uses p.data.
		h.scratch, h.buf, h.out = true, p.storedScratch, p.decodedScratch
		defer func() {
			const ceiling = 2 * cdcMaxChunkSize
			p.storedScratch, p.decodedScratch = nil, nil
			if cap(h.buf) <= ceiling { p.storedScratch = h.buf[:0] }
			if cap(h.out) <= ceiling { p.decodedScratch = h.out[:0] }
			h.scratch, h.buf, h.out = false, nil, nil
		}()
	}
	p.data, p.err = s.casReadH(p.sum, nil, h)''')
b.write_text(s[:i]+'var ma3572ReuseSlot atomic.Bool\n\n'+v+s[j:])
