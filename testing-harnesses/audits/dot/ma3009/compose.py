from pathlib import Path
import re,sys
owner,portfolio,catalog,out=map(Path,sys.argv[1:])
a,b,c=[p.read_text() for p in (owner,portfolio,catalog)]

# Normalize only the two generated sections before proving that catalog
# has no unrelated runtime edits.
def norm(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)

regions=[
    ("// hashBoundedFile is", "func (s *Store) writeJournalPartPages"),
    ("// scanSnapshotCatalog is", "var errInvalidSnapshotEnd")
]
# The second end is the next real public read function, not a generated map.
regions[1]=(regions[1][0],"// readSnapshot looks up exactly one snapshot by ID")
def take(s,x,y):
    a=s.index(x);b=s.index(y,a)
    return s[a:b]

only_catalog=a
for x,y in regions:
    p=take(a,x,y); q=take(c,x,y)
    assert p!=q
    assert take(b,x,y)==p
    only_catalog=only_catalog.replace(p,q,1)
    b=b.replace(p,q,1)
assert norm(only_catalog)==norm(c)
assert 'reachabilityRootCounter' in b
Path(out).write_text(b)
