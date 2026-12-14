from pathlib import Path
import re,sys
owner,portfolio,export,out=map(Path,sys.argv[1:])
a,b,c=[p.read_text() for p in (owner,portfolio,export)]
def norm(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)

x="func (s *Store) planBundleSnapshotFrame("
y="// writeBundleManifestRecords"
def take(s):
    a=s.index(x);b=s.index(y,a)
    return s[a:b]
old,new=take(a),take(c)
assert old!=new and old==take(b)
assert norm(a.replace(old,new,1))==norm(c)
o=b.replace(old,new,1)
assert "reachabilityRootCounter" in o and "hashBoundedFileWithScratch" in o and "bundlePlanDuplicatePrefix" in o
Path(out).write_text(o)
