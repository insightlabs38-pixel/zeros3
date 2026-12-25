"""Offline static block executor comparison. Extract AP verbatim and
generate two alternate decoder bodies. No changes to the storage format.
The replay variant resolves repeat distances as its output is produced.
The cursor variant also consumes distance bits directly during replay."""
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
def body(tag):
    a=src.index(tag)
    return src[a:src.index('\n}',a)+2]
a=src.index('const (\n\tscBits')
end=src.index('\n}',src.index('func scCopy('))+2
native=src[a:end]
print('''package main
import ("bytes";"crypto/sha256";"encoding/binary";"fmt";"math";"math/bits";"os";"runtime";"slices";"sync";"syscall";"time")''')
print(body('type pdHuffScratch struct'),body('func pdHuffLens('),sep='\n')
print(native)
def variant(name,stream):
    s=body('func (d *scDecoder) lz(').replace(' lz(',f' {name}(')
    c=body('func scCopy(').replace('scCopy(',name+'Copy(')
    r=body('func scRepeats(')
    init=r[r.index('r0, r1'):r.index('dist = dist[:len(tok)]')]
    step=r[r.index('k := uint32'):r.index('dist[i] = d')]
    # The encoder puts the freshest distance at the end of the
    # original vector. Only that suffix is needed for the fused version.
    s=s.replace('scRepeats(d.dist, fresh, tok)\n\t','').replace('scCopy(',name+'Copy(')
    if not stream:
        s=s.replace('len(tok))[:len(tok)]','ns1[0])[:ns1[0]]').replace('d.dist[len(tok)-ns1[0]:]','d.dist')
        c=c.replace('dist, lls, mls []uint32','fresh, lls, mls []uint32')
    else:
        beg=s.index('d.dist = slices.Grow')
        s=s[:beg]+s[s.index('d.lls, d.mls =',beg):]
        beg=s.index('fresh := d.dist')
        s=s[:beg]+'''var nb uint
 for _,v:=range d.cls[0]{nb+=uint(scDistTab[v]>>58)}
 n:=(nb+7)>>3
 if n>uint(len(b)){return false}
 wire:=b[:n]
 b=b[n:]
 '''+s[s.index('if b, ok = scValues(d.lls',beg):]
        s=s.replace('tok, d.dist,','tok, d.cls[0], wire,')
        c=c.replace('dist, lls, mls []uint32','cls, wire []byte,lls, mls []uint32')
        init+='var bit uint\n'
        step=step[:step.index('if oi <')]+'''if k==3 {
 e:=scDistTab[cls[oi]]
 d=uint32(e&scBase + scLoad(wire,bit)&(1<<(e>>58)-1)<<2)
 bit+=uint(e>>58)
 oi++
 }
 '''+step[step.index('odd, high'):]
    step=step.replace('d := uint32','value := uint32').replace('d = fresh','value = fresh').replace('d=uint32','value=uint32').replace('r2^d','r2^value').replace('d = a','value = a').replace('r0 = d','r0 = value')
    step=step.replace('a := r0','left := r0').replace('b := r2','right := r2').replace('value = a ^ (a^b)','value = left ^ (left^right)')
    c=c.replace('dist = dist[:len(tok)]',init).replace('for i, t := range tok {','for _, t := range tok {\n'+step).replace('int(dist[i])','int(value)')
    print(s,c,sep='\n')
variant('replay',False)
variant('cursor',True)
print(Path(sys.argv[2]).read_text())
