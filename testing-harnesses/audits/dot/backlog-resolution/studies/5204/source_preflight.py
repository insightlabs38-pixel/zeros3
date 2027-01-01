"""Source-only expected receipts, explicitly not a native Contents measurement."""
from pathlib import Path
import json,sys
x=json.loads(Path('studies/5204/out/source.json').read_text());keys=[r['path'] for r in x['files']];removed={keys[i*(len(keys)-1)//63] for i in range(64)}
with Path(sys.argv[1]).open('w') as f:
 for phase in ['base','changed','revert','remove','reinsert']:
  for i in range(2):
   k='new' if phase=='changed' else 'old';rows=[dict(Key=r['path'],SHA=r[k+'_sha'],Size=r[k+'_size']) for r in x['files'] if phase!='remove' or r['path'] not in removed];f.write(json.dumps(dict(Store=str(i),Phase=phase,Contents='unmeasured-reference-only',Commitment='not-native',Rows=rows))+'\n')
