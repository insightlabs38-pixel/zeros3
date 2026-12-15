from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='pOff     int64 // payload offset of window 0'
assert s.count(x)==1
s=s.replace(x,x+'\n ma3996Anchors []int64')
i=s.index('func (o *ncNumcoreObject) ReadRange(');j=s.index('// ncNumcoreDecodeTokens',i)
p=s[i:j]
x='''wb := t.Win * int64(t.unit())
		for k := range t.W {'''
assert p.count(x)==1
p=p.replace(x,'''wb := t.Win * int64(t.unit())
        first,last:=0,len(t.W)
        if ma3996Mode&1!=0&&wb>0&&len(t.W)>0{
           if off>t.Off{first=int((off-t.Off)/wb)}
           if nEnd:=min(end,prev)-t.Off;nEnd>0{last=min(last,1+int((nEnd-1)/wb))}else{last=0}
        }
        if last>first{ma3996Loops.Add(int64(last-first))}
        for k:=first;k<last;k++ {''')
s=s[:i]+p+s[j:]
i=s.index('func ncNumcoreOpenObject(');j=s.index('func (wd *ncNumcoreWDir) valid(',i)
p=s[i:j]
x='''t.W = make([]ncNumcoreWDir, nw)
		for k := range t.W {'''
assert p.count(x)==1
p=p.replace(x,'''t.W = make([]ncNumcoreWDir, nw)
        if ma3996Mode&2!=0&&nw>=128{t.ma3996Anchors=make([]int64,(nw+31)/32)}
        for k := range t.W {
            if len(t.ma3996Anchors)>0&&k%32==0{t.ma3996Anchors[k/32]=pos}''')
s=s[:i]+p+s[j:]
i=s.index('func (s *ncNumcore_session) decodeWindow(');j=s.index('pos := t.pOff',i)
x='''pos := t.pOff
	for i := int64(0); i < k; i++ {'''
assert s[j:].startswith(x)
s=s[:j]+s[j:].replace(x,'''pos := t.pOff
    start:=int64(0)
    if len(t.ma3996Anchors)>0{
      group:=k/32
      pos=t.ma3996Anchors[group]
      start=group*32
    }
    ma3996Adds.Add(k-start)
    for i:=start; i<k; i++ {''',1)
b.write_text(s)
