from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func (rep *carRep) sectionLen(');hi=s.index('// marshalParts',lo)
p=s[lo:hi]
for name in ('cl+r.length','len(rep.header)'):
 old='len(binary.AppendUvarint(nil, uint64('+name+')))'
 assert p.count(old)==(1 if name=='cl+r.length' else 2)
 p=p.replace(old,'ma3836VL(uint64('+name+'))')
s=s[:lo]+p+s[hi:]
lo=s.index('func carReadRange(');hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
x='idx = rep.indexBytesOrRebuilt()';assert p.count(x)==1
p=p.replace(x,'if ma3836Mode&1==0 {idx = rep.indexBytesOrRebuilt()}')
x='''		if err := emit(idx); err != nil {
			return err
		}'''
assert p.count(x)==1
p=p.replace(x,'''        if ma3836Mode&1==0 || pos<end {
          if ma3836Mode&1!=0 && rep.v2 {idx=rep.indexBytesOrRebuilt()}
          if err:=emit(idx);err!=nil{return err}
        }''')
b.write_text(s[:lo]+p+s[hi:])
