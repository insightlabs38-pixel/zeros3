from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (g *rgGraph) partSig(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='nodes := slices.Clone(part)'
b='''// The sequential graph search owns this scratch. Oversized parts
	// retain the original temporary path rather than widening residency.
	reuse := len(part) <= 1024
	var nodes []int32
	var buf []byte
	if reuse {
		nodes = append(g.partSigNodes[:0], part...)
		g.partSigNodes = nodes[:0]
		buf = g.partSigBytes[:0]
	} else {
		nodes = slices.Clone(part)
	}'''
assert a in f;g=f.replace(a,b,1)
g=g.replace("w := rgPW{b: append(g.pc.params['S'][:], pol...)}","w := rgPW{b: append(append(buf, g.pc.params['S'][:]...), pol...)}",1)
g=g.replace("return g.pc.key('S', w.b), true",'''sig = g.pc.key('S', w.b)
	if reuse {
		if cap(w.b) <= 256<<10 {
			g.partSigBytes = w.b[:0]
		} else {
			g.partSigBytes = nil
		}
	}
	return sig, true''',1)
h=s[:i]+g+s[j:]
a='type rgGraph struct {\n';assert h.count(a)==1
h=h.replace(a,a+'\tpartSigNodes []int32 // bounded temporary canonical node order\n\tpartSigBytes []byte // bounded temporary signature bytes\n',1)
Path(sys.argv[2]).write_text(h)
Path(sys.argv[3]).write_text('package main\nimport("bytes";"encoding/json";"fmt";"slices")\n'+f.replace('func (g *rgGraph) partSig(', 'func (g *rgGraph) stockPartSig2394(',1)+'\n')
