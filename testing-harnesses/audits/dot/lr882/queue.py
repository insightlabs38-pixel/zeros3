#!/usr/bin/env python3
"""Abstract FIFO write queue with synthetic service, not an engine benchmark."""
import collections,json,math

def p95(a):
    return sorted(a)[math.ceil(len(a)*.95)-1]

def run(size,spacing,profile,cancel=None,phase=0):
    arrivals=iter(phase+spacing*i for i in range(64))
    next_fg=next(arrivals,None)
    q=collections.deque([("expiry",0)])
    t=0;expired=groups=late=0;finish=0
    fg=[]
    while q or next_fg is not None:
        if not q and next_fg is not None:
            t=max(t,next_fg)
        while next_fg is not None and next_fg<=t:
            q.append(("fg",next_fg));next_fg=next(arrivals,None)
        kind,arrival=q.popleft()
        count=min(size,128-expired) if kind=="expiry" else 1
        if kind=="expiry" and cancel is not None and t>=cancel:
            continue
        barrier=150 if profile=="smooth" else (6000 if t//8000%7==5 else 350)
        t+=barrier+count*14
        if kind=="fg":
            fg.append(t-arrival)
        else:
            expired+=count
            finish=t
            groups+=1
            if cancel is not None and t>=cancel:
                late+=count
        while next_fg is not None and next_fg<=t:
            q.append(("fg",next_fg));next_fg=next(arrivals,None)
        if kind=="expiry" and expired<128:
            q.append(("expiry",t))
    assert len(fg)==64 and expired<=128 and late<=size
    return dict(batch=size,spacing_us=spacing,profile=profile,phase_us=phase,cancel_us=cancel,
                expired=expired,barriers=groups,finished_expiry_us=finish,
                foreground_p95_us=p95(fg),foreground_max_us=max(fg),
                last_group_ack_after_cancel=late)

for p in ("smooth","burst"):
    for f in (280,1800):
        for s in (1,4,16,64):
            for ph in (0,71,143):
                for cancel in (None,850):
                    print(json.dumps(run(s,f,p,cancel,ph),sort_keys=True))
