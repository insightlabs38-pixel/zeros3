from pathlib import Path
import re, subprocess
p=Path(__file__).resolve().parent
root=p.parent
source=p/'src'/'zeros3.go'
source.write_bytes((root/'ma1081/src/zeros3.go').read_bytes())
prior=(root/'ma863/df63-parquet-range-and-expansion.patch').read_text()
hunks=re.split(r'(?m)(?=^@@ )',prior)
assert len(hunks)==6
assert 'BEGIN rgProducerSource' in hunks[1] or 'rgProducerSource' in hunks[1]
subprocess.run(['patch','--batch','--fuzz=0','-d',str(p/'src'),'-p1'],input=hunks[0]+''.join(hunks[2:]),text=True,check=True)
