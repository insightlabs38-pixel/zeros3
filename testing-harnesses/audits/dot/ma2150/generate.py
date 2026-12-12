from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agReadSeal(');b=s.index('// agScan lists',a)
q=s[a:b]
decl='func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {'
assert q.count(decl)==1
q=q.replace(decl,decl+'''
    return agReadSealScratch(f,seq,size,nil)
}
type ma2150SealScratch struct {raw []byte; entries []agEnt}
func agReadSealScratch(f *os.File, seq uint64, size int64, scratch *ma2150SealScratch) (ents []agEnt, end int64, ok bool) {
''')
q=q.replace('buf := make([]byte, size-agTrailerLen-so)', '''var buf []byte
    want := size-agTrailerLen-so
    mode:=ma2150Mode.Load()
    if scratch!=nil && mode&2!=0 && want<=agTargetBytes {
        if int64(cap(scratch.raw))<want {scratch.raw=make([]byte,want)}
        buf=scratch.raw[:want]
    } else {buf=make([]byte,want)}''')
q=q.replace('p = p[k:]\n\tprev := int64(agHeaderLen)', '''p = p[k:]
    if cnt<=uint64(len(p))/35 && cnt<=uint64(agTargetBytes/(agFrameOver+32)) {
        if scratch!=nil && mode&1!=0 {
            if uint64(cap(scratch.entries))<cnt {scratch.entries=make([]agEnt,0,cnt)}
            ents=scratch.entries[:0]
        }
    }
	prev := int64(agHeaderLen)''')
s=s[:a]+q+s[b:]
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a);q=s[a:b]
p1='func agOpenGroup(path string, seq uint64) (*agGroup, error) {'
q=q.replace(p1,p1+'''
 return agOpenGroupScratch(path,seq,nil)
}
func agOpenGroupScratch(path string,seq uint64,scratch *ma2150SealScratch) (*agGroup,error) {
''').replace('agReadSeal(f, seq, g.size)','agReadSealScratch(f,seq,g.size,scratch)')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agReloadLocked(');b=s.index('// agRefresh brings',a);q=s[a:b]
old='for _, q := range seqs {\n\t\tg, err := agOpenGroup(s.agPath(q), q)'
assert q.count(old)==1
q=q.replace(old,'''var scratch ma2150SealScratch
    for _, q := range seqs {
        g,err:=agOpenGroupScratch(s.agPath(q),q,&scratch)''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2150Mode atomic.Int32\n')
