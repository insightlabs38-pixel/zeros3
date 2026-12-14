from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func agReadSeal(')
b=s.index('// agScan lists',a)
x=s[a:b]
k='func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {'
assert x.count(k)==1
x=x.replace(k,'''var ma2913Mode atomic.Uint32

type ma2913Scratch struct {
    mode uint32
    raw []byte
    typed []agEnt
}

func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {
    return ma2913ReadSeal(f,seq,size,nil)
}

func ma2913ReadSeal(f *os.File, seq uint64, size int64, scratch *ma2913Scratch) (ents []agEnt, end int64, ok bool) {''',1)
k='\tbuf := make([]byte, size-agTrailerLen-so)'
assert x.count(k)==1
x=x.replace(k,'''	l := size-agTrailerLen-so
	var buf []byte
	if scratch!=nil && scratch.mode&1!=0 && l<=1<<20 {
		if int64(cap(scratch.raw))<l {scratch.raw=make([]byte,l)}
		buf=scratch.raw[:l]
	} else {
		buf=make([]byte,l)
	}''',1)
k='\t\tents = make([]agEnt, 0, int(cnt))'
assert x.count(k)==1
x=x.replace(k,'''		if scratch!=nil && scratch.mode&2!=0 && cnt<=1<<14 {
			if cap(scratch.typed)<int(cnt) {scratch.typed=make([]agEnt,0,int(cnt))}
			ents=scratch.typed[:0]
		} else {
			ents=make([]agEnt,0,int(cnt))
		}''',1)
s=s[:a]+x+s[b:]
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a)
x=s[a:b]
k='func agOpenGroup(path string, seq uint64) (*agGroup, error) {'
assert x.count(k)==1
x=x.replace(k,'''func agOpenGroup(path string, seq uint64) (*agGroup, error) {
    return ma2913OpenGroup(path,seq,nil)
}

func ma2913OpenGroup(path string, seq uint64,scratch *ma2913Scratch) (*agGroup, error) {''',1)
k='agReadSeal(f, seq, g.size)'
assert x.count(k)==1
x=x.replace(k,'ma2913ReadSeal(f, seq, g.size,scratch)',1)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agReloadLocked()');b=s.index('// agRefresh brings',a)
x=s[a:b]
k='\tfor _, q := range seqs {'
assert x.count(k)==1
x=x.replace(k,'\tscratch:=ma2913Scratch{mode:ma2913Mode.Load()}\n'+k,1)
k='agOpenGroup(s.agPath(q), q)'
assert x.count(k)==1
x=x.replace(k,'ma2913OpenGroup(s.agPath(q),q,&scratch)',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
