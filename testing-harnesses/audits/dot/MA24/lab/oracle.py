from pathlib import Path
import re,sys
raw=Path(sys.argv[1]).read_text()
target=Path(sys.argv[2]).read_text()
def section(a,b):
 x=raw.index(a);y=raw.index(b,x);return raw[x:y]
s=section('func projectionIdentity(', 'type projectionRow')+section('func projectionLeafNumber(', 'type projectionCursor')
for name in ('projectionIdentity','projectionLeafNumber','projectionEntryDigest','newProjectionRow','projectionLeaf','projectionBranch','projectionTree','newProjectionTree'):
 s=re.sub(r'\b'+name+r'\b','ma24ref_'+name,s)
s+='''func ma24Child(*projectionTree,int,int) [namespaceProjectionWidth][32]byte { panic("unconfigured") }
'''
if 'func (t *projectionTree) projectionChildren' in target:
 s=s.replace('func ma24Child(*projectionTree,int,int) [namespaceProjectionWidth][32]byte { panic("unconfigured") }','func ma24Child(t *projectionTree,level,start int) [namespaceProjectionWidth][32]byte { return t.projectionChildren(level,start) }')
else:
 s=s.replace('func ma24Child(*projectionTree,int,int) [namespaceProjectionWidth][32]byte { panic("unconfigured") }','func ma24Child(t *projectionTree,level,start int) [namespaceProjectionWidth][32]byte { return *(*[namespaceProjectionWidth][32]byte)(t.levels[level][start:]) }')
Path(sys.argv[3]).write_text('package main\nimport ("cmp";"crypto/sha256";"encoding/binary";"io";"slices")\n'+s)
