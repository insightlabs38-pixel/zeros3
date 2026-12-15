from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
for x,y in (
 ('b.leaf = metadataPageRows{body: b.leaf.body[:0]}','''var previousKeyScratch []byte
    if ma3946Mode & 1 != 0 { previousKeyScratch=b.leaf.last[:0] }
    b.leaf = metadataPageRows{body:b.leaf.body[:0],last:previousKeyScratch}'''),
 ('rows, count = metadataPageRows{body: rows.body[:0]}, 0','''var previousKeyScratch []byte
    if ma3946Mode & 1 != 0 { previousKeyScratch=rows.last[:0] }
    rows, count = metadataPageRows{body:rows.body[:0],last:previousKeyScratch},0'''),
):
 assert s.count(x)==1
 s=s.replace(x,y)
i=s.index('func (p *metadataPageRows) append(');j=s.index('func (p *metadataPageRows) encode(',i)
p=s[i:j]
x='''shared := 0
	for shared < min(len(p.last), len(key)) && p.last[shared] == key[shared] {
		shared++
	}'''
assert p.count(x)==1
p=p.replace(x,'''shared:=0
    if ma3946Mode&2!=0 {shared=dwDcore_commonPrefix(p.last,key)} else {
      for shared<min(len(p.last),len(key))&&p.last[shared]==key[shared]{shared++}
    }''')
b.write_text(s[:i]+p+s[j:])
