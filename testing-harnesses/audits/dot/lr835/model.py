"""Synthetic two-peer critical-path replay; no remote traffic."""
import json,math,random,statistics

def p(x,q):return sorted(x)[math.ceil(len(x)*q)-1]

def replay(rate, corr, lag, seed=835):
    rnd=random.Random(seed)
    n=30000
    latency={k:[] for k in ('join','cancel','serial')}
    fail={k:[] for k in latency}
    peer={k:[] for k in latency}
    outcomes={k:[] for k in latency}
    for i in range(n):
        af=rnd.random()<rate
        bf=rnd.random()<.03
        a=rnd.lognormvariate(1.1 if af else 2.0,.7)
        b=rnd.lognormvariate(2.3,.85)
        if rnd.random()<.06:b+=120
        if corr and rnd.random()<.10:
            a+=55
            b+=55
        result='A_error' if af else 'B_error' if bf else 'ok'
        d={'join':(max(a,b),b),'cancel':(a if af else max(a,b),min(b,a+lag) if af else b),
           'serial':(a if af else a+b,0 if af else b)}
        for k,(w,occ) in d.items():
            latency[k].append(w);peer[k].append(occ);outcomes[k].append(result)
            if af:fail[k].append(w)
    assert len({tuple(v)for v in outcomes.values()})==1
    assert all(a<=b for a,b in zip(latency['cancel'],latency['join']))
    return {'failure_rate':rate,'correlated':corr,'cancellation_lag_ms':lag,'cases':n,'policies':{
        k:{'p99_ms':p(y,.99),'a_error_p95_ms':p(fail[k],.95),'peer_occupancy_ms':statistics.mean(peer[k])}
        for k,y in latency.items()}}
print(json.dumps([replay(r,c,l) for r in (.001,.01,.10,.25) for c in (False,True) for l in (0,20)],indent=2))
