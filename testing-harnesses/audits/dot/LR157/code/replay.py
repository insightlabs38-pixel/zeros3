"""Finite exact model for one multi-request inspect response."""
from collections import Counter
from itertools import combinations
import csv
import sys

# Stages per attempt: describe target, look up target, read current,
# historical, multipart, snapshot roots. All stages are instantaneous.
KEYS = (('x','y'),('y','z'),('z','x'))
ROOTS = (
    (frozenset(),frozenset(('x','y'))),
    (frozenset(('x',)),frozenset(('y','z'))),
    (frozenset(('y',)),frozenset(('x','z'))),
    (frozenset(('z',)),frozenset(('x','y'))),
)
N = 12

def trace(events):
    cur = [0,0,0,0,0]
    timeline = [tuple(cur)]
    for i in range(1,N):
        if i in events:
            cur[events[i]] += 1
        timeline.append(tuple(cur))
    return timeline

def exact(state,vid):
    assert state[0] == vid
    keys = KEYS[vid%3]
    return tuple(int(k in keys)+sum(k in ROOTS[j][state[j+1]%2] for j in range(4)) for k in keys)

def observe(states, offset):
    vid = states[offset][0]
    tagged = states[offset+1][0]
    scoped = KEYS[tagged%3]
    counts = tuple(
        int(key in KEYS[states[offset+2][0]%3])+
        sum(key in ROOTS[i][states[offset+2+i][i+1]%2] for i in range(4))
        for key in scoped
    )
    return vid,tagged,counts

def ok_at_some_instant(states, offset, status):
    vid,tagged,counts = status
    return vid==tagged and any(s[0]==vid and exact(s,vid)==counts for s in states[offset:offset+6])

def stable(states,offset):
    return states[offset] == states[offset+5]

def replay(out, states, profile):
    x = observe(states,0)
    y = observe(states,6)
    a = []
    a.append(('stock',x,0,2))
    a.append(('target-fence',x if x[0]==x[1] else None,0,2))
    a.append(('whole-view-fence',x if stable(states,0) else None,0,2))
    a.append(('whole-view-retry',x,0,2) if stable(states,0) else
             ('whole-view-retry',y if stable(states,6) else None,6,4))
    # Conceptual atomic capture (not an implemented call count or engine patch).
    s=states[0]
    a.append(('atomic-oracle',(s[0],s[0],exact(s,s[0])),0,1))
    for policy,data,offset,cost in a:
        cnt=out[profile,policy]
        cnt['cases']+=1
        cnt['calls']+=cost
        if data is None:
            cnt['unavailable']+=1
        elif ok_at_some_instant(states,offset,data):
            cnt['coherent']+=1
        else:
            cnt['mixed']+=1

def main():
    views={}
    from collections import defaultdict
    out=defaultdict(Counter)
    for change in range(5):
        for ticks in combinations(range(1,N),change):
            # A base-5 event alphabet maps into target/current/history/upload/snapshot.
            # Up to 4 events and one event per tick makes enumeration finite.
            for idx in range(5**change):
                events={}
                for tick in ticks:
                    events[tick]=idx%5
                    idx//=5
                profile='quiet' if not events else ('target-only' if set(events.values())=={0} else 'others-only' if 0 not in events.values() else 'mixed')
                replay(out,trace(events),profile)
    w=csv.writer(sys.stdout,lineterminator='\n')
    labels=('cases','coherent','mixed','unavailable','calls')
    w.writerow(('profile','policy',*labels))
    for (p,k),v in sorted(out.items()):
        assert v['cases']==sum(v[name] for name in labels[1:4])
        w.writerow((p,k,*(v[name] for name in labels)))
if __name__=='__main__':
    main()
