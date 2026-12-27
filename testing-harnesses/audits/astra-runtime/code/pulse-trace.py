"""Parse go1.27 trace -d=parsed, anchored on the four bulk client starts.
Exactly one persistent HTTP connection exists before the bulk clients
start. Track its server goroutine only. IO-wait includes idle gaps and
poll delay. The runnable interval begins at the runtime transition,
not necessarily the instant a packet became available. Other goroutines
can overlap. Never sum these distributions into an end-to-end p99."""
from collections import defaultdict
import re,sys
state=re.compile(r' StateTransition Time=(\d+) GoID=(\d+) (\w+)->(\w+) Reason="([^"]*)"')
def events():
    pending=None
    for line in sys.stdin:
        if line.startswith('M='):
            if pending:yield pending,''.join(stack)
            pending=state.search(line)
            stack=[]
        elif pending:
            stack.append(line)
    if pending:yield pending,''.join(stack)
def category(reason,stack):
    if 'zeros3.(*readGate).enter' in stack:return 'gate'
    if reason in ('IO wait','network'):return 'io'
    if 'preempt' in reason:return 'preempt'
    if 'zeros3.(*authObjReader)' in stack:return 'reconstruct'
    if 'zeros3.(*pipeReader)' in stack:return 'pipe'
    return reason.replace(' ','_') or 'other'
servers=set()
starts=[]
waiting={}
runnable={}
stats=defaultdict(list)
def sample(k,t0,dt):
    if starts and starts[0]<=t0<=starts[0]+3000000000:
        stats[k].append(dt)
for m,stack in events():
    ns,g,old,new,reason=m.groups()
    ns=int(ns)
    if not starts and 'net/http.(*conn).serve ' in stack and old=='Running':
        servers.add(g)
    if old=='NotExist' and new=='Runnable' and 'zeros3.TestAstraPulse' in stack and re.search(r'(?:pulse_test.go|pulse.go.txt):199\b',stack):
        starts.append(ns)
    cause=category(reason,stack)
    side=g in servers
    if old=='Waiting' and g in waiting:
        start,cause=waiting.pop(g)
        if side:sample('short.wait.'+cause,start,ns-start)
        if cause=='gate':sample('all.wait.gate',start,ns-start)
    if old=='Runnable' and g in runnable:
        start,origin=runnable.pop(g)
        if side:sample('short.ready.'+origin,start,ns-start)
        if origin=='gate':sample('all.ready.gate',start,ns-start)
        if origin=='io':sample('all.ready.io',start,ns-start)
    if new=='Waiting':waiting[g]=(ns,cause)
    if new=='Runnable':runnable[g]=(ns,cause)
print('starts',len(starts),'priorServers',len(servers))
assert len(starts)==4 and len(servers)==1
assert stats['short.ready.io']
print('scope.state.cause count totalMS medianUS p95US p99US maxUS')
for key,samples in sorted(stats.items()):
    a=sorted(samples)
    n=len(a)
    print(key,n,round(sum(a)/1e6,3),*(round(a[i]/1000,2) for i in ((n-1)//2,(95*n-1)//100,(99*n-1)//100,n-1)))
