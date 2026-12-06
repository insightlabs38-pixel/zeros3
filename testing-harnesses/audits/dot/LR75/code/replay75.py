#!/usr/bin/env python3
import collections,csv,math,pathlib,statistics,sys
K=1024
BUDGET=1024*K;MAX=8
def serial(rows):
    return all(r['active']==1 and r['off']>=0 and r['off']+r['n']<=r['file_size'] for r in rows)
def traces(paths):
    q=collections.defaultdict(list)
    for f in paths:
        cycle=0
        for l in pathlib.Path(f).read_text().splitlines():
            a=l.split('\t')
            if a[0]!='TRACE75':continue
            if a[2]=='span':
                cycle+=1
                continue
            _,label,*values=a
            r=dict(zip(('span','request','pack','file_size','off','n','active','reads','stored_bytes','hits'),map(int,values)))
            q[(pathlib.Path(f).stem,label,cycle,r['request'])].append(r)
    for k,r in q.items():r.sort(key=lambda x:x['span'])
    return q
def union(q):
    stop=n=0
    for a,b in sorted(q):
        lo=max(a,stop)
        if lo<b:n+=b-lo;stop=b
    return n
def geom(mode,r,last,streak,hints,idx,rows):
    off,n=r['off'],r['n']
    if mode.startswith('fixed'):
        w=int(mode.removeprefix('fixed'))*K; a=off&~(w-1)
    elif mode.startswith('forward'):
        w=int(mode.removeprefix('forward'))*K; a=off
    elif mode=='page128':
        w=128*K; a=off&~(4096-1)
    elif mode=='hedge128':
        w=128*K; a=max(0,off-16*K)
    elif mode=='dir128':
        w=128*K
        if last is not None and last['pack']==r['pack'] and off+4096<last['off']:
            return max(0,off+n-w),off+n
        a=off
    elif mode=='quarterCenter':
        w=128*K; a=max(0,(off&~(16*K-1))-32*K)
    elif mode=='halfCenter':
        w=128*K; a=max(0,(off&~(16*K-1))-64*K)
    elif mode in ('anchor64','anchor32','anchor16'):
        w=128*K; g=int(mode.removeprefix('anchor'))*K; a=off&~(g-1)
    elif mode=='window64rev':
        w=128*K
        if last is not None and last['pack']==r['pack'] and off+4096<last['off']:
            a=max(0,(off&~(16*K-1))-64*K)
        else:a=off&~(64*K-1)
    elif mode=='exact':
        return off,off+n
    elif mode=='header64':
        w=(64 if n<=64*K else 128)*K;a=off&~(w-1)
    elif mode=='nearGrow':
        w=(128 if streak>=2 else 32)*K; a=off&~(w-1)
    elif mode=='near64Grow':
        w=(256 if streak>=3 else 128 if streak>=1 else 64)*K;a=off&~(w-1)
    elif mode=='samepack64':
        w=(128 if last is not None and last['pack']==r['pack'] else 64)*K;a=off&~(w-1)
    elif mode=='missGrow':
        w=(256 if hints>=3 else 128 if hints>=1 else 64)*K;a=off&~(w-1)
    elif mode in ('fifo128','sieve128','lru128'):
        w=128*K;a=off&~(w-1)
    elif mode=='lookahead' :
        # Hindsight control only. Choose the shortest candidate that covers
        # all next up to three nearby same-pack demands until a distant one.
        want=off+n
        for x in rows[idx+1:idx+4]:
            if x['pack']!=r['pack'] or x['off']<off or x['off']+x['n']-off>256*K:break
            want=max(want,x['off']+x['n'])
        return off,want
    else:raise ValueError(mode)
    return a,max(a+w,off+n)

class Window:
    def __init__(self,f,a,b,c):
        self.f=f;self.a=a;self.b=b;self.c=c;self.r=[];self.used=False
def simulate(mode,rows):
    wins=[]; retired=[]
    io=phys=needed=peak=0
    last=None;streak=hints=0
    for idx,r in enumerate(rows):
        p,a,n=r['pack'],r['off'],r['n']; z=a+n
        needed+=n
        if last is None or last['pack']!=p or min(abs(a-last['off']),abs(a-(last['off']+last['n'])))>64*K:streak=0;hints=0
        else:streak+=1
        match=next((w for w in wins if w.f==p and w.a<=a and w.b>=z),None)
        if match is not None:
            match.r.append((a,z));match.used=True
            if mode=='lru128':wins.remove(match);wins.append(match)
        else:
            lo,hi=geom(mode,r,last,streak,hints,idx,rows)
            end=min(hi,r['file_size'])
            assert lo<=a and end>=z,(mode,r,lo,end)
            c=hi-lo
            w=Window(p,lo,end,c);w.r.append((a,z));io+=1;phys+=end-lo
            hints+=1
            if c<=BUDGET:
                keep=[]
                for old in wins:
                    if w.f==old.f and w.a<=old.a and w.b>=old.b:retired.append(old)
                    else:keep.append(old)
                wins=keep
                while len(wins)>=MAX or sum(v.c for v in wins)+c>BUDGET:
                    if mode=='sieve128':
                        j=0
                        while wins[j].used:
                            wins[j].used=False;j=(j+1)%len(wins)
                        retired.append(wins.pop(j))
                    else:retired.append(wins.pop(0))
                wins.append(w)
                peak=max(peak,sum(v.c for v in wins))
            else:retired.append(w)
        last=r
    useful=sum(union(w.r) for w in wins+retired)
    return (io,phys,needed,useful,peak)
MODES=['fifo128','fixed16','fixed32','fixed64','fixed256','forward32','forward64','forward128','header64','nearGrow','near64Grow','samepack64','missGrow','sieve128','lru128','page128','hedge128','dir128','quarterCenter','halfCenter','anchor64','anchor32','anchor16','window64rev','exact','lookahead']
def pct(xs,p=95):return sorted(xs)[math.ceil(len(xs)*p/100)-1]
def report(t,out):
    rows=collections.defaultdict(list); proof=collections.defaultdict(lambda:[0,0,0,0])
    for (f,g,z,k),r in t.items():
        h=(f,g,z)
        if not serial(r):
            proof[h][1]+=1
            continue
        proof[h][0]+=1;proof[h][3]+=len(r)
        orig=simulate('fifo128',r)
        if (orig[0],orig[1])!=(r[-1]['reads'],r[-1]['stored_bytes']):
            proof[h][2]+=1;continue
        for m in MODES:rows[h+(m,)].append(simulate(m,r))
    for (f,g,z),v in sorted(proof.items()):
        print('PROOF75',f,g,z,*v,sep='\t',file=sys.stderr)
    w=csv.writer(out,delimiter='\t',lineterminator='\n')
    w.writerow(('source','cohort','cycle','mode','requests','read_ops','bytes','needed_bytes','useful_bytes','p95_ops','p95_bytes','peak_capacity','B_ratio128','op_ratio128'))
    for (f,g,z,m),r in sorted(rows.items()):
        base=rows[f,g,z,'fifo128']
        op,phy,need,use,peak=zip(*r)
        w.writerow((f,g,z,m,len(r),sum(op),sum(phy),sum(need),sum(use),pct(op),pct(phy),max(peak),f'{sum(phy)/max(1,sum(v[1] for v in base)):.6f}',f'{sum(op)/max(1,sum(v[0] for v in base)):.6f}'))
if __name__=='__main__':report(traces(sys.argv[1:]),sys.stdout)
