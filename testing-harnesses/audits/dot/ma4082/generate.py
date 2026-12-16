from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()

def within(name,old,new):
    global s
    i=s.index('func '+name+'(')
    j=s.index('\nfunc ',i+1)
    p=s[i:j]
    assert p.count(old)==1,(name,p.count(old),old)
    s=s[:i]+p.replace(old,new)+s[j:]

key='slots  []repCLSigSlot\n\tdepth  int'
assert s.count(key)==1
s=s.replace(key,'slots []repCLSigSlot\n    countOnly bool\n    slotCount int\n    depth int')
within('(s *repCLsigp) typeRef','if len(s.slots) >= repCLmaxSigSlots {','''if s.countOnly{
        if s.slotCount>=repCLmaxSigSlots{s.bad=true;return}
        s.slotCount++
        return
    }
    if len(s.slots) >= repCLmaxSigSlots {''')
old='s := &repCLsigp{b: b, strict: strict}'
within('repCLParseSig',old,'''return repCLWalkSig(kind,&repCLsigp{b:b,strict:strict})
}

func repCLParseSigScratch(kind byte,b []byte,strict bool,scratch []repCLSigSlot)([]repCLSigSlot,bool){
    if ma4082Mode&1==0{return repCLParseSig(kind,b,strict)}
    return repCLWalkSig(kind,&repCLsigp{b:b,strict:strict,slots:scratch[:0]})
}

func repCLCountSig(kind byte,b []byte,strict bool)(int,bool){
    if ma4082Mode&2==0{slots,ok:=repCLParseSig(kind,b,strict);return len(slots),ok}
    p:=repCLsigp{b:b,strict:strict,countOnly:true}
    _,ok:=repCLWalkSig(kind,&p)
    return p.slotCount,ok
}

func repCLWalkSig(kind byte,s *repCLsigp)([]repCLSigSlot,bool){''')
within('repCLWalkSig','s.p != len(b)','s.p != len(s.b)')
for name in ('repCLcompactBlobSlots','repCLcompactBlobSlotsAt'):
    within(name,'for i, e := range es {','var scratch [8]repCLSigSlot\n    for i, e := range es {')
    within(name,'repCLParseSig(marks[i], h[e.DataOff:e.DataOff+e.Len], false)',
        'repCLParseSigScratch(marks[i], h[e.DataOff:e.DataOff+e.Len], false,scratch[:])')
within('repCLderiveMarksAt','for i, e := range h.Blobs {','var scratch [8]repCLSigSlot\n    for i, e := range h.Blobs {')
within('repCLderiveMarksAt','repCLParseSig(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true)',
    'repCLParseSigScratch(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true,scratch[:])')
within('(c *repCLCtx) entryIdentity','sl, ok := repCLParseSig(m, b, false)',
    'var scratch [8]repCLSigSlot\n    sl,ok:=repCLParseSigScratch(m,b,false,scratch[:])')
for name in ('repCLcountCompactSlots','repCLcountCompactSlotsAt'):
    within(name,'sl, ok := repCLParseSig(marks[i], h[e.DataOff:e.DataOff+e.Len], false)',
        'n,ok:=repCLCountSig(marks[i],h[e.DataOff:e.DataOff+e.Len],false)')
    within(name,'if ok && !add(len(sl)) {','if ok && !add(n) {')
b.write_text(s)
