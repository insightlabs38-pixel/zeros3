"""Generate the slab-only alternative; direct ParseBody remains unchanged."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((s.count(a),a[:72]))
 s=s.replace(a,b)
one('func repCLParseBody(d []byte, off int64, strict bool) (b repCLBody, ok bool) {','''type repCLTokenArena struct { free []repCLTokSlot }
func (a *repCLTokenArena) start() []repCLTokSlot {
 if cap(a.free)==0 {a.free=make([]repCLTokSlot,0,512)}
 return a.free
}
func (a *repCLTokenArena) finish(v []repCLTokSlot) []repCLTokSlot {
 if len(v)==0{return nil}
 // If one large method outgrew the slab, it owns its new allocation; the
 // initial bytes remaining in the slab are safe to reuse for another method.
 if &v[0]==&a.free[:1][0] {a.free=a.free[len(v):len(v)]}
 return v[:len(v):len(v)]
}

func repCLParseBody(d []byte, off int64, strict bool) (repCLBody,bool) {
 return repCLParseBodyArena(d,off,strict,nil)
}
func repCLParseBodyArena(d []byte, off int64, strict bool, a *repCLTokenArena) (b repCLBody, ok bool) {''')
one('if !b.walkCode(d, strict) {','if !b.walkCode(d, strict, a) {')
one('func (b *repCLBody) walkCode(d []byte, strict bool) bool {','func (b *repCLBody) walkCode(d []byte, strict bool, a *repCLTokenArena) bool {')
one('b.Toks = append(b.Toks, repCLTokSlot{p, cls, v})','''if a!=nil&&len(b.Toks)==0{b.Toks=a.start()}
            b.Toks = append(b.Toks, repCLTokSlot{p, cls, v})''')
one('type repCLclrSource struct {','type repCLclrSource struct {\n bodyTokens repCLTokenArena')
one('b, ok := repCLParseBody(raw, 0, strict)','''b, ok := repCLParseBodyArena(raw, 0, strict, &s.bodyTokens)
 b.Toks=s.bodyTokens.finish(b.Toks)''')
a=s.index('// ParseBody parses the method body')
b=s.index('type repCLTokenArena',a)
doc=s[a:b]
s=s[:a]+'// repCLTokenArena gives distinct parsed bodies safe views of bounded slabs.\n'+s[b:]
one('func repCLParseBody(d []byte, off int64, strict bool) (repCLBody,bool) {',doc+'func repCLParseBody(d []byte, off int64, strict bool) (repCLBody,bool) {')
Path(sys.argv[2]).write_text(s)
