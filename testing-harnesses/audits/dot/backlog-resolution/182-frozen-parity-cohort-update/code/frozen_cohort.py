"""Price fixed birth cohorts with incremental, zeroed retired member ranges.

The input is the actual inventory from native study 176. This is a lower-bound
I/O model, NOT an implementation or qualification of a new protection format.
"""
import re, collections, math, pathlib, sys
PAGE=4096
SLICE=16384
COLUMN=512*1024
M=2

def collen(size,k): return math.ceil(math.ceil(size/k)/PAGE)*PAGE
def colbytes(size,k,j):
    if j>=k:j=0
    return max(0,min(collen(size,k),size-j*collen(size,k)))
def metadata(size,k):
    n=sum(math.ceil(colbytes(size,k,j)/SLICE) for j in range(k+M))
    return 2*(64+32*(k+M+n+1))
def allocation(size,k):
    return math.ceil((metadata(size,k)+sum(colbytes(size,k,j) for j in range(k,k+M))+12)/PAGE)*PAGE
def limit(size): return min(16,max(M,size//COLUMN))
def geom(size): return min(range(1,limit(size)+1),key=lambda k:(allocation(size,k),k))
def groupgeom(members):
    total=sum(n for _,n in members)
    choices=[]
    for k in range(1,limit(total)+1):
        col=collen(total,k)
        off=0
        good=True
        for _,n in members:
            old=geom(n)
            if k>M:
                if old<=M and (off+n-1)//col-off//col+1>M:good=False
                if old>M and col<collen(n,old):good=False
            off+=n
        if good:choices.append(k)
    k=min(choices,key=lambda k:(allocation(total,k),k))
    return k,total
def group(members):
    members=sorted(members,key=lambda r:(-r[1],r[0]))
    k,total=groupgeom(members)
    if len(members)>1 and allocation(total,k)<sum(allocation(n,geom(n)) for _,n in members):
        return [(members,k,total)]
    return [([(name,n)],geom(n),n) for name,n in members]

def changed_slices(members,removed,k,total):
    """Union of column-relative slice rows affected by retired member ranges."""
    col=collen(total,k); off=0; touched=set(); chunks=0
    for name,n in members:
        if name in removed:
            chunks+=n
            pos=off;end=off+n
            while pos<end:
                local=pos%col; take=min(end-pos,col-local)
                touched.update(range(local//SLICE,(local+take-1)//SLICE+1));pos+=take
        off+=n
    longest=colbytes(total,k,0)
    parity=sum(min(SLICE,longest-i*SLICE) for i in touched)*M
    # Read departing data plus old parity and two boundary slices per member as
    # a conservative allowance for partial data-slice proof.
    return chunks+parity+len(removed)*2*SLICE,parity+metadata(total,k)

def run(trace):
    birthgroups=[]; prev={};prev_group_ids={}
    base=[0,0,0];reg=[0,0,0];frozen=[0,0,0];copy_commit=0
    for epoch,active in sorted(trace.items()):
        # actual live names and sizes
        active=dict(active)
        new=[(name,n) for name,n in active.items() if name not in prev]
        assert all(name not in prev for name,_ in new)
        base[0]+=sum(allocation(n,geom(n)) for n in active.values())
        base[1]+=sum(n for _,n in new);base[2]+=sum(allocation(n,geom(n)) for _,n in new)
        cohortgroups=[]
        for birth in sorted(set(int(name.split("/")[1]) for name in active)):
            cohortgroups+=group([(name,n) for name,n in active.items() if int(name.split("/")[1])==birth])
        current={}
        for members,k,total in cohortgroups:
            key=(tuple(members),k)
            current[key]=True
            reg[0]+=allocation(total,k)
            if key not in prev_group_ids:reg[1]+=total;reg[2]+=allocation(total,k)
        prev_group_ids=current
        # Add fresh immutable birth cohort, then keep geometry unchanged.
        for members,k,total in group(new) if new else []:
            birthgroups.append([members,k,total,set(name for name,_ in members)])
            frozen[1]+=total;frozen[2]+=allocation(total,k);copy_commit+=allocation(total,k)
        livegroups=[]
        for members,k,total,live in birthgroups:
            remain=live & active.keys()
            if not remain:continue  # complete retirement: no new proof representation
            removed=live-remain
            if removed:
                r,w=changed_slices(members,removed,k,total)
                frozen[1]+=r;frozen[2]+=w
                # If parity update requires copy-on-write replacing the whole
                # file, price that larger write separately.
                copy_commit+=allocation(total,k)
            frozen[0]+=allocation(total,k)
            livegroups.append([members,k,total,remain])
        birthgroups=livegroups
        prev=active
    return base,reg,frozen,copy_commit

def main(path):
    trace=collections.defaultdict(dict);native={}
    rex=re.compile(r"corpus=(\S+) pattern=(\S+) epoch=(\d+) pack_count=\d+ pack_bytes=\d+ members=\[(.*?)\]")
    total=re.compile(r"TOTAL corpus=(\S+) pattern=(\S+) mode=(per-pack|birth) parity_byte_epochs=(\d+) modeled_read=(\d+) modeled_write=(\d+)")
    for line in pathlib.Path(path).read_text().splitlines():
        m=rex.search(line)
        if m:
            items=[]
            for item in m[4].split():
                birth,n,name=item.split(":"); items.append((name,int(n)))
            trace[(m[1],m[2])][int(m[3])]=items
        m=total.search(line)
        if m:native[(m[1],m[2],m[3])]=list(map(int,m.groups()[3:]))
    for (corp,pat),t in trace.items():
        b,r,f,c=run(t)
        assert b==native[corp,pat,"per-pack"],(corp,pat,b,native[corp,pat,"per-pack"])
        assert r==native[corp,pat,"birth"],(corp,pat,r,native[corp,pat,"birth"])
        print(corp,pat,"per_pack",b,"rebuild_birth",r,"frozen_slice_lower_bound",f,"frozen_whole_file_write",c, "frozen/base",*[round(f[i]/b[i],3) for i in range(3)])
if __name__=="__main__":main(sys.argv[1])
