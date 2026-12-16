from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def once(x,y):
 global s
 assert s.count(x)==1,x
 s=s.replace(x,y)
once('closure map[[32]byte]authFold\n}', 'closure map[[32]byte]authFold\n\trefoldBits []uint64\n}')
once('type authFold struct {\n', 'type authFold struct {\n\tord int\n')
once('a.closure[sha] = authFold{own: own, bases: rec.Bases}', 'a.closure[sha] = authFold{ord: len(a.closure), own: own, bases: rec.Bases}')
once('a.fold(sha, want, map[[32]byte]bool{})', 'a.foldOrdinal(sha, want)')
i=s.index('func (s *Store) newAuthReachCtx(')
s=s[:i]+'''// foldOrdinal visits one already checked closure without hashing twice per node.
func (a *authReachCtx) foldOrdinal(sha [32]byte, want func([]chunkRef)) {
	f, ok := a.closure[sha]
	if !ok { return }
	if len(f.bases)==0 {
		if len(f.own)>0 { want(f.own) }
		return
	}
	// Bound scratch independently of the number of roots.
	words := (len(a.closure)+63)/64
	if words > 16384 {
		a.fold(sha,want,map[[32]byte]bool{})
		return
	}
	// Small closure tables stay on the stack.
	var local [8]uint64
	bits := local[:]
	if words > len(local) {
		if words>len(a.refoldBits) {
			a.refoldBits=append(a.refoldBits,make([]uint64,words-len(a.refoldBits))...)
		}
		bits=a.refoldBits
		clear(bits)
	}
	a.foldOrdinalVisit(f,want,bits)
}

func (a *authReachCtx) foldOrdinalVisit(f authFold, want func([]chunkRef), bits []uint64) {
	i,m:=f.ord>>6,uint64(1)<<uint(f.ord&63)
	if bits[i]&m!=0 { return }
	bits[i]|=m
	for _, b := range f.bases {
		if child,ok:=a.closure[b.SHA];ok { a.foldOrdinalVisit(child,want,bits) }
	}
	if len(f.own)>0 { want(f.own) }
}

'''+s[i:]
b.write_text(s)
