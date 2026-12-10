from pathlib import Path
import re
import sys
def tags(p):
    s=Path(p).read_text().split('// BEGIN rgProducerSums',1)[1].split('// END rgProducerSums',1)[0]
    return dict(re.findall(r"'([A-Z])':\s*\"([^\"]*)\"",s))
a,b=map(tags,sys.argv[1:3])
assert set(a)==set(b)
changed=[k for k in sorted(a) if a[k]!=b[k]]
assert changed==['C','O','P'],changed
for k in changed: print(k,a[k],b[k])
