import pathlib,hashlib,sys
p=pathlib.Path('/tmp/zs-base235/zeros3.go');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';s=b.decode();a=s.index('var gearTable = buildGearTable()');e=s.index('// =============================================================================',s.index('func cdcScan(',a))
print('package main\nimport("crypto/sha256";"encoding/binary";"fmt")\nconst (')
for line in s.splitlines():
 if line.strip().split(' ')[0].split('\t')[0] in ('cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed'):print(line)
print('cdcMaskLookback=16\n)\n'+s[a:e])
