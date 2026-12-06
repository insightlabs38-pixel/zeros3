from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
flags=set(sys.argv[3:])
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
if 'fixed' in flags:
    k='var pdCLOrder = [19]int'
    i=s.index(k)
    s=s[:i]+'''// Cache the immutable RFC 1951 codebook. Symbols 286/287 are counted
// while calculating canonical codes even though Emit cannot use them.
var pdFixedLC = func() (c [288]uint16) { pdCanon(pdFixedLL[:], c[:]); return }()
var pdFixedDL = func() (l [30]uint8) { for i:=range l{l[i]=5};return }()
var pdFixedDC = func() (c [30]uint16) { pdCanon(pdFixedDL[:], c[:]); return }()
    
'''+s[i:]
    x=s.index('e.bw.reset(dst)',s.index('func (e *pdEncoder) write'))
    y=s.index('\nout :=',x) if '\nout :=' in s[x:] else s.index('\n\tout :=',x)
    h=s[x:y]
    h=h.replace('e.bw.reset(dst)','e.bw.reset(dst)\n\tll,dl,lc,dc:=e.ll[:],e.dl[:],e.lc[:],e.dc[:]',1)
    a=h.index('\t\tvar fc [288]uint16')
    b=h.index('\n\t} else {',a)
    h=h[:a]+'''		ll,dl,lc,dc=pdFixedLL[:286],pdFixedDL[:],pdFixedLC[:286],pdFixedDC[:]'''+h[b:]
    a=h.index('\n\tfor _, t := range e.toks')
    g=h[a:].replace('e.ll[','ll[').replace('e.lc[','lc[').replace('e.dl[','dl[').replace('e.dc[','dc[')
    s=s[:x]+h[:a]+g+s[y:]
if 'stamp' in flags:
    sub('\thead  [1 << pdRecHashBits]int32','\thead  [1 << pdRecHashBits]int32\n\tepoch uint16\n\ttagged bool')
    a=s.index('// find returns the longest match')
    s=s[:a]+'''func (e *pdEncoder) recordHead(hi uint32) int32 {
	x:=e.head[hi]
	if !e.tagged{return x}
	u:=uint32(x)
	if uint16(u>>16)!=e.epoch{return 0}
	return int32(u&0xffff)
}

'''+s[a:]
    sub('for c, n := e.head[h>>(pdHashBits-pdRecHashBits)], e.P.chain;', 'for c, n := e.recordHead(h>>(pdHashBits-pdRecHashBits)), e.P.chain;')
    sub('''	buf := e.buf
	clear(e.head[:])
	e.prev''','''	buf := e.buf
	tagged := len(buf)<1<<16
	if e.tagged!=tagged || !tagged { clear(e.head[:]) }
	e.tagged=tagged
	if tagged {
		e.epoch++
		if e.epoch==0{clear(e.head[:]);e.epoch=1}
	}
	e.prev''')
    sub('''		e.prev[p-base] = e.head[hi]
		e.head[hi] = int32(p + 1)''','''		e.prev[p-base]=e.recordHead(hi)
		x:=uint32(p+1)
		if tagged{x|=uint32(e.epoch)<<16}
		e.head[hi]=int32(x)''')
if 'price' in flags:
    sub('''		out, ok := e.Encode(e.price[:0], nil, data, n-max(1, n/16))
		e.price = out[:0]''','''		sz,ok:=e.Size(nil,data,n-max(1,n/16))''')
    a=s.index('func packPriceLen')
    b=s.index('// packCompressor chooses',a)
    s=s[:a]+s[a:b].replace('int64(len(out))','int64(sz)',1)+s[b:]
    sub("\tprice []byte   // packPriceLen's output buffer\n","")
    sub('func (e *pdEncoder) Encode(dst []byte, ctx *pdContext, rec []byte, limit int) ([]byte, bool) {','''func (e *pdEncoder) Encode(dst []byte, ctx *pdContext, rec []byte, limit int) ([]byte,bool){
	out,_,ok:=e.encode(dst,ctx,rec,limit,false)
	return out,ok
}

func (e *pdEncoder) Size(ctx *pdContext, rec []byte, limit int) (int,bool){
	_,n,ok:=e.encode(nil,ctx,rec,limit,true)
	return n,ok
}

func (e *pdEncoder) encode(dst []byte, ctx *pdContext, rec []byte, limit int,sizeOnly bool) ([]byte,int,bool) {''')
    sub('return e.write(dst, rec, limit)','return e.write(dst, rec, limit,sizeOnly)')
    sub('func (e *pdEncoder) write(dst, rec []byte, limit int) ([]byte, bool) {','func (e *pdEncoder) write(dst, rec []byte, limit int,sizeOnly bool) ([]byte,int,bool) {')
    a=s.index('func (e *pdEncoder) write')
    b=s.index('func pdLenBase',a)
    w=s[a:b]
    w=w.replace('if (best+7)/8 > limit {\n\t\treturn dst, false\n\t}', '''n:=(best+7)/8
	if n>limit { return dst,n,false }
	if sizeOnly { return dst,n,true }''')
    w=w.replace('return out, false','return out,len(out)-len(dst),false').replace('return out, true','return out,len(out)-len(dst),true')
    s=s[:a]+w+s[b:]
Path(sys.argv[2]).write_text(s)
