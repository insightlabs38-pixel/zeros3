"""Local abstract snapshot model. No networking, source mutation or failure injection."""
import collections,itertools,math,random
def exhaustive(n, nw):
    # Observations are ordered: each pinned capture, then each monotone epoch check.
    # Enumerate all n choices of write destination and all placements among observations.
    counts=collections.Counter()
    for slots in itertools.combinations_with_replacement(range(2*n+1), nw):
        for owners in itertools.product(range(n), repeat=nw):
            writes=collections.defaultdict(list)
            for s,o in zip(slots,owners): writes[s].append(o)
            state=[0]*n; seen=[tuple(state)]; captures=[]; checks=[]
            for i in range(2*n+1):
                for o in writes[i]:
                    state[o]+=1;seen.append(tuple(state))
                if i<n: captures.append(state[i])
                elif i<2*n: checks.append(state[i-n])
            cuts=tuple(captures)
            # Explicit chronological oracle, restricted to scan invocation through last check.
            # Initial state and last state outside observation window are harmless; each
            # capture is pinned during the window, so a matching tuple is monotonic.
            consistent=cuts in seen
            accept=captures==checks
            counts["schedules"]+=1
            counts["naive_inconsistent"]+=not consistent
            counts["accepted"]+=accept
            counts["false_accept"]+=accept and not consistent
            counts["conservative_reject"]+=not accept and consistent
    assert counts["false_accept"]==0
    return dict(counts)
def simulate(n,rate,cap,check,runs=20000):
    # Poisson mutation arrivals; each capture reads/pins at end of cap, each check
    # linearizes at end of check. No claim of real service arrival distributions.
    # Probability all stores stable across their per-store intervals is exp(-sum(lambda * interval)).
    windows=[(n-1-i)*cap+(i+1)*check for i in range(n)]
    p=math.exp(-rate*sum(windows))
    rng=random.Random(20261225+n+int(rate*1000))
    accepts=0; attempt_count=[]
    for _ in range(runs):
        # independent intervals, independent mutation processes; success if no arrival
        a=0
        for attempt in range(1,5):
            if all(rng.expovariate(rate)>w for w in windows):
                a=attempt;break
        if a: accepts+=1
        attempt_count.append(a or 4)
    return p,accepts/runs,sum(attempt_count)/runs,windows
if __name__=="__main__":
    for n, nw in [(2,i) for i in range(6)]+[(3,i) for i in range(5)]:
        print("exhaustive",n,nw,exhaustive(n,nw))
    for n in (2,4,8,16):
        for cap,check in ((.005,.001),(.025,.005),(.100,.010)):
            for rate in (.1,1,10,100):
                p,success,attempts,win=simulate(n,rate,cap,check)
                print(f"model n={n} cap_ms={1000*cap:g} check_ms={1000*check:g} rate={rate:g} one={p:.6f} success4={success:.6f} expected4={1-(1-p)**4:.6f} attempts={attempts:.3f} max_window_ms={1000*max(win):g}")
