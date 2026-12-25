"""Local analytical LRC class comparison, no native protection or repair change."""
import itertools,math,pathlib,re,sys
source=pathlib.Path(sys.argv[1]).read_text()
sizes=sorted({int(x) for x in re.findall(r'source_pack=(\d+)',source)})
assert len(sizes)==7
exp=[];x=1
for i in range(255):
    exp.append(x);x<<=1
    if x&256:x^=0x11d
log={x:i for i,x in enumerate(exp)};assert len(log)==255
def mul(a,b):return 0 if not(a and b) else exp[(log[a]+log[b])%255]
def inv(a):return exp[-log[a]%255]
def rank(rows,n):
    a=[list(r) for r in rows];r=0
    for j in range(n):
        pivot=next((i for i in range(r,len(a)) if a[i][j]),None)
        if pivot is None:continue
        a[pivot],a[r]=a[r],a[pivot]
        c=inv(a[r][j]);a[r]=[mul(v,c) for v in a[r]]
        for i in range(r+1,len(a)):
            if a[i][j]:
                c=a[i][j];a[i]=[v^mul(c,w) for v,w in zip(a[i],a[r])]
        r+=1
        if r==n:return r
    return r
def lrc(k,g):
    groups=[tuple(range(k*i//g,k*(i+1)//g)) for i in range(g)]
    local=[[int(j in x) for j in range(k)] for x in groups]
    # Two independent global Vandermonde rows, separate from local XORs.
    glob=[[exp[(q*j)%255] for j in range(k)] for q in [1,2]]
    return groups,local+glob
def verify_class(k,g):
    groups,P=lrc(k,g);n=k+len(P);counts=[]
    for loss in range(1,len(P)+1):
        good=alln=0
        for unavailable in itertools.combinations(range(n),loss):
            data=[j for j in unavailable if j<k]
            rows=[[r[j] for j in data] for i,r in enumerate(P) if k+i not in unavailable]
            good+=rank(rows,len(data))==len(data);alln+=1
        counts.append((good,alln))
    guarantee=0
    for good,alln in counts:
        if good!=alln:break
        guarantee+=1
    return groups,guarantee,counts
def cost(k,groups,size,guarantee):
    # Match native geometry's page-aligned longest/shrunk data columns.
    L=((size+k-1)//k+4095)//4096*4096
    data=[max(0,min(L,size-j*L)) for j in range(k)]
    if not all(data):return None # compare only complete-class active geometry
    local=[max(data[j] for j in q) for q in groups]
    global_=[max(data)]*2
    payload=sum(data)+sum(local)+sum(global_)
    # Equal guaranteed loss ideal MDS lower bound, no claim about native code rank.
    base=sum(data)+max(data)*guarantee
    same_parity=sum(data)+max(data)*(len(groups)+2)
    read=[]
    for j in range(k):
        gi=next(i for i,q in enumerate(groups) if j in q)
        read.append(sum(data[i] for i in groups[gi] if i!=j)+local[gi])
    read += [sum(data[j] for j in q) for q in groups]
    read += [sum(data)]*2
    baseRead=sum(data) # ideal full-data access lower bound for parity repair
    return payload,base,same_parity,sum(read)/len(read),baseRead,min(read[:k]),max(read[:k])
for k in [4,6,8,12,16]:
    for group_count in [2,4]:
        if group_count>k//2:continue
        groups,guarantee,counts=verify_class(k,group_count)
        print(f"candidate_class k={k} local={group_count} global=2 guarantee={guarantee} ranks={counts}")
        for size in sizes:
            c=cost(k,groups,size,guarantee)
            if c is None:
                print(f"size={size} k={k} local={group_count} omitted_small_inactive_columns=true");continue
            total,base,same,mean,full,mn,mx=c
            print(f"size={size} k={k} local={group_count} candidate_payload={total} equal_guarantee_ideal_payload={base} equal_parity_ideal_payload={same} capacity_premium={total/base-1:.6f} mean_single_read_relative_full={mean/full:.6f} min_local_data_relative_full={mn/full:.6f} max_local_data_relative_full={mx/full:.6f}")
