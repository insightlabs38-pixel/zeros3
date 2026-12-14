from pathlib import Path
import re,sys
owner,base,sparse,math,cancel,out=map(Path,sys.argv[1:])
a,b,c,d,e=[p.read_text() for p in (owner,base,sparse,math,cancel)]

def normalized(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def section(s,x,y):
    i=s.index(x);j=s.index(y,i)
    return s[i:j]

experiments=[
 (c,[("func deltaManifestDiff(","// checkDeltaLengths is"),
     ("func (s *Store) checkBaseRefH(","// exportDeltaFile writes"),
     ("func readDeltaBundleWithBase(","func inspectDeltaHeader(")]),
 (d,[("func buildObjectDiff(","// stringMapsEqual reports")]),
 (e,[("func diffObjects(","// printObjectDiff renders")]),
]
for branch,regions in experiments:
    single=a
    for x,y in regions:
        old=section(a,x,y);new=section(branch,x,y)
        assert old!=new and old==section(b,x,y)
        assert b.count(old)==single.count(old)==1
        single=single.replace(old,new,1)
        b=b.replace(old,new,1)
    assert normalized(single)==normalized(branch)
Path(out).write_text(b)
