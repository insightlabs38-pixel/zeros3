from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) shortlistKey(')
b=s.index('func ma1949UnsignedLen',a)
orig=s[a:b].replace('shortlistKey(', 'shortlistKeyMaterialized(',1).replace('// shortlistKey binds','// shortlistKeyMaterialized binds',1)
c=s.index('func (g *rgGraph) encodeCandSet(',b)
v=s[b:c].replace('ma1949UnsignedLen','rgShortlistUnsignedLen').replace('ma1949SignedLen','rgShortlistSignedLen').replace('ma1949CandidateFrame','rgShortlistCandidateFrame')
old='func(g *rgGraph) ma1949ShortlistKey(v int32,cands []rsCand,stream bool)(out [32]byte){'
assert v.count(old)==1
v=v.replace(old,'''// shortlistKey hashes the same one-part preimage as the materialized
// implementation. Rank supplies an immutable share slice for the target.
func(g *rgGraph) shortlistKey(v int32,cands []rsCand)(out [32]byte){''')
v=v.replace('len(cands)==0','len(cands)<2').replace('g.shortlistKey(', 'g.shortlistKeyMaterialized(')
v=v.replace('nBytes:=40','nBytes,maxFrame:=40,40')
old='''nBytes+=32+rgShortlistSignedLen(nd.size)+rgShortlistSignedLen(c.cov)+rgShortlistSignedLen(c.w)+rgShortlistUnsignedLen(uint64(c.lvl))+rgShortlistUnsignedLen(uint64(len(c.bits)))+len(sw.b)
  for _,b:=range c.bits{nBytes+=rgShortlistUnsignedLen(b)}'''
assert v.count(old)==1
v=v.replace(old,'''frame:=32+rgShortlistSignedLen(nd.size)+rgShortlistSignedLen(c.cov)+rgShortlistSignedLen(c.w)+rgShortlistUnsignedLen(uint64(c.lvl))+rgShortlistUnsignedLen(uint64(len(c.bits)))
  for _,b:=range c.bits{frame+=rgShortlistUnsignedLen(b)}
  nBytes+=frame+len(sw.b)
  maxFrame=max(maxFrame,frame)''')
v=v.replace('if !stream{','if nBytes<=8<<10{')
v=v.replace('var local [4096]byte\n w:=rgPW{b:local[:0]}','w:=rgPW{b:make([]byte,0,maxFrame)}')
v=v.replace('h:=sha256.New()','''// Match rgPlanCache.key exactly: domain, kind, then one
 // length-delimited part. Only its chunks are temporary.
 h:=sha256.New()''',1)
p.write_text(s[:a]+orig+v+s[c:])
