from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='func agSealPayload(ents []agEnt) []byte {\n\tb := binary.AppendUvarint(nil, uint64(len(ents)))'
assert s.count(k)==1
s=s.replace(k,'''// Large normal groups know their exact seal size. Keep tiny and unusual
// group allocations on the append path.
func agSealVarintLen(x uint64) int { return max(1, (bits.Len64(x)+6)/7) }

func agSealPayload(ents []agEnt) []byte {
	var b []byte
	if len(ents) >= 64 && len(ents) <= 1<<16 {
		n := agSealVarintLen(uint64(len(ents)))
		for _, e := range ents {
			n += 33 + agSealVarintLen(uint64(e.loc.off)) + agSealVarintLen(uint64(e.loc.n))
		}
		b = make([]byte, 0, n)
	}
	b = binary.AppendUvarint(b, uint64(len(ents)))''',1)
a=s.index('func agReadSeal(');b=s.index('// agScan lists',a)
x=s[a:b]
k='\tp = p[k:]\n\tprev := int64(agHeaderLen)'
assert x.count(k)==1
x=x.replace(k,'''	p = p[k:]
	if cnt >= 64 && cnt <= 1<<16 {
		ents = make([]agEnt, 0, int(cnt))
	}
	prev := int64(agHeaderLen)''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
