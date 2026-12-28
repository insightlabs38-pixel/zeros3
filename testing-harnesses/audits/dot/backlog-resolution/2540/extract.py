from pathlib import Path
import re,hashlib
p=Path(__file__).parent;b=Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(b).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
s=b.decode();a=s.index('var gearTable = buildGearTable()');z=s.index('// =============================================================================',s.index('func cdcScan(',a));part=s[a:z]
const=[]
for name in ('cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcGearSeed','cdcMaskL','cdcMaskLookback'):
 m=re.search(r'^(?:\s*const)?\s*'+name+r'\s*=\s*([^\n]+)',s,re.M)
 if not m:raise ValueError(name)
 const.append(name+'='+m[1].split('//',1)[0].strip())
(p/'cdc.go').write_text('package main\nimport("crypto/sha256";"fmt";"encoding/binary")\nconst(\n'+'\n'.join(const)+'\n)\n'+part)
