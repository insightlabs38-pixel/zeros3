from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='refoldBits []uint64'
assert s.count(a)==1
s=s.replace(a,a+'\nrefoldSparseBits []uint64\nrefoldTouched []uint16')
i=s.index('func (s *Store) newAuthReachCtx(')
s=s[:i]+'''// foldSparseOrdinal is an independent trial with sparse scratch clearing.
func (a *authReachCtx) foldSparseOrdinal(sha [32]byte, want func([]chunkRef)) {
	f,ok:=a.closure[sha]
	if !ok {return}
	words := (len(a.closure)+63)/64
	if len(f.bases)==0 || words<=128 || words>16384 {
		a.foldOrdinal(sha,want)
		return
	}
	if words>len(a.refoldSparseBits) {
		a.refoldSparseBits=append(a.refoldSparseBits,make([]uint64,words-len(a.refoldSparseBits))...)
	}
	touched:=a.refoldTouched[:0]
	a.foldSparseVisit(f,want,&touched)
	for _,at:=range touched {a.refoldSparseBits[at]=0}
	a.refoldTouched=touched
}

func (a *authReachCtx) foldSparseVisit(f authFold,want func([]chunkRef), touched *[]uint16){
	i,m:=f.ord>>6,uint64(1)<<uint(f.ord&63)
	seen:=a.refoldSparseBits[i]
	if seen&m!=0{return}
	if seen==0{*touched=append(*touched,uint16(i))}
	a.refoldSparseBits[i]=seen|m
	for _, b := range f.bases {
		if child,ok:=a.closure[b.SHA];ok {a.foldSparseVisit(child,want,touched)}
	}
	if len(f.own)>0{want(f.own)}
}

'''+s[i:]
p.write_text(s)
