from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
for x,y in (
 ('b.leaf = metadataPageRows{body: b.leaf.body[:0]}','''var previousKeyScratch []byte
    if ma3936Mode != 0 { previousKeyScratch=b.leaf.last[:0] }
    b.leaf = metadataPageRows{body:b.leaf.body[:0],last:previousKeyScratch}'''),
 ('b.previous = append(b.previous[:0], key...)','''if ma3936Mode >= 2 { b.previous=b.leaf.last } else { b.previous=append(b.previous[:0],key...) }'''),
 ('rows, count = metadataPageRows{body: rows.body[:0]}, 0','''var previousKeyScratch []byte
    if ma3936Mode != 0 { previousKeyScratch=rows.last[:0] }
    rows, count = metadataPageRows{body:rows.body[:0],last:previousKeyScratch},0'''),
):
 assert s.count(x)==1
 s=s.replace(x,y)
b.write_text(s)
