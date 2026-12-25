from pathlib import Path
import json,re,math
p=Path(__file__).resolve().parent
rows=[]
for n,f,raw,logical,rs,ls in re.findall(r'name=(\S+) family=(\S+) raw=(\d+) logical=(\d+) raw_sha=([a-f0-9]{64}) logical_sha=([a-f0-9]{64})', (p/'source-geometry.txt').read_text()):
    rows.append(dict(name=n,family=f,raw=int(raw),logical=int(logical),raw_sha=rs,logical_sha=ls))
o=json.loads((p/'oracle-1550.json').read_text())
assert len(rows)==16 and len(o['prices'])==120
for x in rows:
    assert any(x['name']==y['name'] and x['raw_sha']==y['raw_sha'] and x['logical_sha']==y['logical_sha'] for y in o['identities'])
cost={(x['target'],x['basis']): x['price']for x in o['prices']}; raw={x['target']:x['raw']for x in o['prices']}
totals={a:[0,0,0,0,0]for a in ('temporal','exact-logical-signature','density-only','metadata-density-diversified','oracle-all')}
for i,a in enumerate(rows[1:],1):
    r=raw[a['name']]
    def ratio(b):return abs(math.log((a['raw']/a['logical'])/(b['raw']/b['logical'])))
    prior=list(range(i))
    density=sorted(prior,key=lambda j:(ratio(rows[j]),j))
    equal=[j for j in density if rows[j]['logical_sha']==a['logical_sha']]
    temporal=list(dict.fromkeys([0,i-1]))
    choose=lambda seq:list(dict.fromkeys(seq+temporal))[:2]
    sel={'temporal':temporal,'exact-logical-signature':choose(equal),'density-only':choose(density),'metadata-density-diversified':choose(equal+density),'oracle-all':prior}
    optimum=min([r]+[cost[(a['name'],rows[j]['name'])]for j in prior])
    for arm,chosen in sel.items():
        best=min([r]+[cost[(a['name'],rows[j]['name'])]for j in chosen])
        t=totals[arm];t[0]+=r;t[1]+=best;t[2]+=len(chosen);t[3]+=best<r;t[4]+=best==optimum
        print(a['name'],arm,chosen,best,optimum)
for arm,x in totals.items():print('aggregate',arm,dict(zip(('raw','chosen','calls','improved','oracle_matches'),x)))
