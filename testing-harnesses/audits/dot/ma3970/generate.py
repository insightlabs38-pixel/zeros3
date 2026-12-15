from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3960/generate.py',str(a),str(b)],check=True)
s=b.read_text()
x='ma3960Sparse:ma3960Mode!=0&&len(rows)<=128'
assert s.count(x)==1
s=s.replace(x,'sparseHashes:len(rows)<=projectionSparseCap')
for k,v in (
 ('ma3960Sparse','sparseHashes'),('ma3960Sums','sparseSums'),
 ('ma3960Dense','materializeDenseHashes'),('ma3960Set','setHash'),
 ('ma3960Children','branchHashes'),('len(leaves)+len(t.sparseSums[lvl])>128','len(leaves)+len(t.sparseSums[lvl])>projectionSparseCap'),
 ('if after>128{','if after>projectionSparseCap{'),
):
 s=s.replace(k,v)
i=s.index('type projectionTree struct {')
s=s[:i]+'''// Small scopes keep only populated hash nodes; a growing scope
// materializes the original fixed-width array before a dense commit.
const projectionSparseCap=128

'''+s[i:]
assert 'ma3960' not in s
b.write_text(s)
