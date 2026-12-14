from pathlib import Path
from difflib import SequenceMatcher
import re,sys
writer,portfolio,reader,out=map(Path,sys.argv[1:])
a,b,c=[p.read_text() for p in (writer,portfolio,reader)]
def norm(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def take(s,x,y):
    i=s.index(x);j=s.index(y,i)
    return s[i:j]
def diff(origin,variant):
    q=variant.splitlines(True)
    return [(i,j,q[k:l]) for tag,i,j,k,l in SequenceMatcher(None,origin,q,autojunk=False).get_opcodes() if tag!="equal"]
regions=[
  ("func bundleReadFull(","// bundleReadN reads"),
  ("func readBundleManifests(","// inspectBundleHeader parses"),
  ("func readDeltaBundleWithBase(","func inspectDeltaHeader("),
]
only=a
for x,y in regions:
    old,new,existing=take(a,x,y),take(c,x,y),take(b,x,y)
    assert old!=new
    only=only.replace(old,new,1)
    if existing==old:
        merged=new
    else:
        assert x=="func readDeltaBundleWithBase("
        base=old.splitlines(True)
        e,n=diff(base,existing),diff(base,new)
        for i,j,_ in e:
            for k,l,_ in n:
                assert j<k or l<i,(i,j,k,l)
        for i,j,p in sorted(e+n,key=lambda z:z[0],reverse=True):
            base[i:j]=p
        merged="".join(base)
        assert 'deltaManifestDiff(refs, bp.refs, true)' in merged
        assert "readBundlePayload" in merged
    assert b.count(existing)==1
    b=b.replace(existing,merged,1)
assert norm(only)==norm(c)
Path(out).write_text(b)
