import pathlib,re,hashlib
s=pathlib.Path('/tmp/zs-base219/zeros3.go').read_text(); assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
start=s.index('var gearTable = buildGearTable()')
end=s.index('// =============================================================================\n// 3a. Format cuts:',start)
keys=['cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed','cdcMaskLookback']
const='\n'.join(re.search(r'^\s*(?:const )?'+k+r'\s*=.*$',s,re.M).group().strip().removeprefix('const ') for k in keys)
out='package main\nimport("crypto/sha256";"encoding/binary";"fmt")\nconst (\n'+const+'\n)\n'+s[start:end]
pathlib.Path(__file__).with_name('cdc.go').write_text(out)
