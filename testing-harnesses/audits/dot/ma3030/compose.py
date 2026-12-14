from pathlib import Path
import re,sys
old_catalog,old_diff,portfolio,catalog,diff,out=map(Path,sys.argv[1:])
e,f,a,b,c=[p.read_text() for p in (old_catalog,old_diff,portfolio,catalog,diff)]

def norm(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def take(s,x,y):
    i=s.index(x);j=s.index(y,i)
    return s[i:j]

sets=[
(e,b,[("type snapshotMemo struct","// snapMemoRetain forgets"),
      ("// readSnapshotSummary is","// readSnapshot looks up"),
      ("func (s *Store) readSnapshotFrameStat(","func (s *Store) deleteSnapshot(")]),
(f,c,[("func buildObjectDiff(","// stringMapsEqual reports")]),
]
for old,new,regions in sets:
    only=old
    for x,y in regions:
        h,j=take(old,x,y),take(new,x,y)
        assert h!=j and take(a,x,y)==h
        assert only.count(h)==a.count(h)==1
        only=only.replace(h,j,1)
        a=a.replace(h,j,1)
    assert norm(only)==norm(new)
assert "smallSnapshotCatalogScratch" in a and "onlyOne" in a
Path(out).write_text(a)
