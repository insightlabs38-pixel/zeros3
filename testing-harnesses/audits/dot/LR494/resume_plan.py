"""Make a read-only plan to finish only missing cases in interrupted LR494 logs."""
from pathlib import Path
import re,sys
from collections import defaultdict

arms=('baseline2','unpaced2','serial2','adaptive2','fixed2','baseline4','unpaced4','serial4')
all_trials={(s,p,a) for s in ('false','true') for p in range(4) for a in arms}
received={}
failed=set()
for path in map(Path,sys.argv[1:]):
    current=None
    problem=False
    for line in path.read_text().splitlines():
        m=re.search(r'^=== RUN   TestLR494OnlinePacing/mixed=(true|false)/(\d+)/([a-z0-9]+)$',line)
        if m:
            current=(m[1],int(m[2]),m[3])
            problem=False
        if current and any(msg in line for msg in ('signed range mismatch','no actual completed rewrite','verify failed','panic:')):
            problem=True
            failed.add(current)
        if ' LR494 mixed=' not in line: continue
        d=dict(token.split('=',1) for token in line.split(' LR494 ',1)[1].split())
        key=d['mixed'],int(d['pair']),d['arm']
        if key!=current or key not in all_trials or int(d['first_n'])!=168:
            raise ValueError((path,key,current))
        if not problem and key not in failed:
            if key in received:
                raise ValueError(f'duplicate completed case: {key}')
            received[key]=d
if failed:
    raise ValueError(f'cases with actual failures (not mere interruption): {sorted(failed)}')
print(f'Completed full case receipts: {len(received)} / {len(all_trials)}')
missing=defaultdict(list)
for s,p,a in sorted(all_trials-set(received)):
    missing[s,p].append(a)
for (s,p),wanted in missing.items():
    print(rf'^TestLR494OnlinePacing$/^mixed={s}$/^{p}$/^({"|".join(wanted)})$')
