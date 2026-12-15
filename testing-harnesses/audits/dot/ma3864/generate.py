from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x=s.index('func (rep *carRep) sectionLen(')
z=s.index('// marshalParts', x)
q=s[x:z]
for arg,n in [('cl+r.length',1),('len(rep.header)',2)]:
    old='len(binary.AppendUvarint(nil, uint64('+arg+')))'
    assert q.count(old)==n,arg
    q=q.replace(old,'carUvarintWidth(uint64('+arg+'))')
q='// carUvarintWidth is the encoded width, including one byte for zero.\nfunc carUvarintWidth(v uint64) int { return (bits.Len64(v|1)+6)/7 }\n\n'+q
b.write_text(s[:x]+q+s[z:])
