from pathlib import Path
import json
root=Path(__file__).resolve().parent
def data(p):return [json.loads(x) for x in (root/'raw'/f'{p}.log').read_text().splitlines()]
spread={(v['width'],v['projection']):v for v in data('spread')}
cluster={(v['width'],v['projection']):v for v in data('cluster')}
singles=data('singletons')
assert [s['column'] for s in singles]==[0,85,170,256,341,426]
m=spread[512,6]
assert all(s['sha256']==m['sha256'] for s in singles)
meta=sorted(singles[0]['ranges'][:2])
assert all(sorted(s['ranges'][:2])==meta for s in singles)
useful=sorted(s['ranges'][2] for s in singles)
merged=sorted(m['ranges'])[0]
assert all(merged[0]<=a<b<=merged[1] for a,b in useful)
assert merged==[useful[0][0],useful[-1][1]]
gap=[b[0]-a[1] for a,b in zip(useful,useful[1:])]
assert max(gap)<1<<20
needed=sum(b-a for a,b in useful+meta)
assert m['body']==sum(b-a for a,b in m['ranges'])
assert m['body']-needed==sum(gap)
print(json.dumps(dict(current_fetched=m['body'],measured_useful_span_bytes=needed,overfetch=sum(gap),gaps=gap,
  spread5=spread[512,5]['body'],cluster6=cluster[512,6]['body'],
  metadata=meta,coalesced=merged,disjoint=useful)))
