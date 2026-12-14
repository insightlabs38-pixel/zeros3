from pathlib import Path
import json,sys
r=Path(sys.argv[1]).read_text()
assert 'MA3007 whole bundles exact=108' in r and '\nPASS\n' in r
x=json.loads(Path(sys.argv[2]).read_text())
p={}
for key in ('unique/full','unique/changes'):
    a=x[key]['candidate']['cpu'];b=x[key]['placebo']['cpu']
    p[key]=dict(cpu=a['paired'],wins=a['lower'],placebo=b['paired'])
passes=all(not (s['cpu']>1.10 and s['placebo']<=1.05 and s['wins']<=1) for s in p.values())
print(json.dumps(dict(passed=passes,unique=p),indent=2))
sys.exit(not passes)
