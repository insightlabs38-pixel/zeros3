from pathlib import Path
import subprocess,sys,re
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma1727/generate.py',str(p)],check=True)
s=p.read_text()
o='var ma1727HeaderLog int'
assert s.count(o)==1
s=s.replace(o,o+'\nvar ma1728TailReads atomic.Int64')
o='if end>want{'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1728TailReads.Add(1)')
p.write_text(s)
base=Path(sys.argv[2])
parts=['package main','import("testing";"slices")']
for file,names in [('zeros3_b5_test.go',['b5PutAll']),('zeros3_df23_codec_test.go',['df23Native','df23Codecs'])]:
 s=(base/file).read_text()
 for name in names:
  parts.append(re.search(r'^func '+name+r'\b.*?^}',s,re.M|re.S).group(0))
p.with_name("audit_native_test.go").write_text('\n\n'.join(parts)+'\n')
