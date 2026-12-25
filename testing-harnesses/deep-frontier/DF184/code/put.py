import json,statistics as s,sys
R=[json.loads(l) for l in open(sys.argv[1])]
for k in ('put1_us','put16_us','lookup_us'):
    m={a:s.median(r[k] for r in R if r['arm']==a) for a in ('pin','pinA','new')}
    print(k,m,'new/pin %.3f A/A %.3f n=%d'%(m['new']/m['pin'],m['pinA']/m['pin'],len(R)//3))
