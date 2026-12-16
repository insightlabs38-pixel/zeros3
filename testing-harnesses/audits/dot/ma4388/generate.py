from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (a *authReachCtx) fold(');j=s.index('\n}',i)+3
f='''
type ma4388FoldScratch struct {
	seen map[[32]byte]bool
}
func(a *authReachCtx) foldWithScratch(sha [32]byte,want func([]chunkRef), state *ma4388FoldScratch){
	seen:=state.seen
	if seen==nil{seen=make(map[[32]byte]bool)}
	a.fold(sha,want,seen)
	if len(seen)>4096{state.seen=nil;return}
	clear(seen)
	state.seen=seen
}
'''
b.write_text(s[:j]+f+s[j:])
