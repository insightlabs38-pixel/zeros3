from pathlib import Path
import json,sys
logs=Path(sys.argv[1]).read_text()
assert 'MA3016 math exact=168' in logs and 'MA3016 signed diff pairs exact=18' in logs and '\nPASS\n' in logs
d=json.loads(Path(sys.argv[2]).read_text())
repeat=d['repeated/plan']['candidate']['alloc']['paired']
controls={}
for k in ('equal','phase'):
 a=d[k+'/plan']['candidate']['cpu']['paired']
 b=d[k+'/plan']['placebo']['cpu']['paired']
 controls[k]={'cpu':a,'placebo':b,'eligible':a<=max(1.05,b*1.03)}
adaptive=repeat<=.50 and all(a['eligible'] for a in controls.values())
print(json.dumps(dict(mode='adaptive' if adaptive else 'fused',repeated_allocation=repeat,controls=controls),indent=2))
