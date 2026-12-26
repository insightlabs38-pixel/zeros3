"""DF203 tag lifecycle research: reference metadata identity and indexed selector.
Actual Go toolchain file geometry; deterministic synthetic tags/rules, no S3 API.
"""
from dataclasses import dataclass
from pathlib import Path
import hashlib, random, sys, time, collections
def units(s):return len(s.encode("utf-16-le"))//2
def canonical(pairs):
    if len(pairs)>10:raise ValueError("tag count")
    keys=set()
    for k,v in pairs:
        if not k or units(k)>128 or units(v)>256 or k in keys:raise ValueError("tag key/value geometry")
        keys.add(k)
    return tuple(sorted(pairs))
@dataclass(frozen=True)
class Row:
    bucket:str; key:str; version:str; rev:int; tags:tuple; size:int
@dataclass(frozen=True)
class Rule:
    prefix:str; tags:tuple; minsize:int; age:int; ordinal:int
def matches(row,r):
    return row.key.startswith(r.prefix) and row.size>r.minsize and all(x in row.tags for x in r.tags)
def offer(out,i,r):
    p=(r.age,r.ordinal)
    if i not in out or p<out[i]:out[i]=p
def naive(rows,rules):
    out={}; examined=0
    for i,row in enumerate(rows):
        for r in rules:
            examined+=1
            if matches(row,r):offer(out,i,r)
    return out,examined
def indexed(rows,rules):
    start=time.perf_counter_ns()
    postings=collections.defaultdict(list)
    for i,row in enumerate(rows):
        for pair in row.tags:postings[pair].append(i)
    cost=time.perf_counter_ns()-start;out={};examined=0
    for r in rules:
        cand=min((postings.get(x,[]) for x in r.tags),key=len) if r.tags else range(len(rows))
        for i in cand:
            examined+=1
            if matches(rows[i],r):offer(out,i,r)
    return out,examined,cost,sum(map(len,postings.values()))
def adaptive(rows,rules,threshold=.25):
    start=time.perf_counter_ns()
    postings=collections.defaultdict(list)
    for i,row in enumerate(rows):
        for pair in row.tags:postings[pair].append(i)
    # Dense and tagless rules retain incumbent loop orientation. A sparse
    # rule uses rarest-pair candidates only; every candidate is rechecked.
    sparse=[];dense=[]
    for r in rules:
        cand=min((postings.get(x,[]) for x in r.tags),key=len) if r.tags else None
        if cand is not None and len(cand)<=threshold*len(rows):sparse.append((r,cand))
        else:dense.append(r)
    cost=time.perf_counter_ns()-start
    out,examined=naive(rows,dense)
    for r,cand in sparse:
        for i in cand:
            examined+=1
            if matches(rows[i],r):offer(out,i,r)
    return out,examined,cost,len(sparse)
def digest(m):
    return hashlib.sha256(repr(sorted(m.items())).encode()).hexdigest()
def selftest():
    for tags in [[("x","1"),("x","2")],[("a","x")]*11,[("😀"*65,"v")],[("x","😀"*129)]]:
        try:canonical(tags)
        except ValueError:pass
        else:raise AssertionError("invalid geometry")
    assert canonical([("B",""),("a","😀"*128)])==( ("B",""),("a","😀"*128) )
    a=Row("A","same","v1",1,canonical([("retention","yes")]),100)
    b=Row("B","same","v1",2,canonical([("retention","no")]),100)
    rule=Rule("",canonical([("retention","yes")]),0,30,0)
    assert matches(a,rule) and not matches(b,rule)
    # Plan binds bucket/key/version and mutable tag revision.
    plan=(a.bucket,a.key,a.version,a.rev)
    changed=Row(a.bucket,a.key,a.version,3,canonical([("retention","no")]),100)
    again=Row(a.bucket,a.key,a.version,4,a.tags,100)
    def valid(row):return (row.bucket,row.key,row.version,row.rev)==plan and matches(row,rule)
    assert valid(a) and not valid(b) and not valid(changed) and not valid(again)
    # Tag copy must be a value snapshot; a later source alteration cannot mutate copy.
    copy=Row("C",a.key,"new",5,a.tags,a.size);assert matches(copy,rule) and not matches(changed,rule)

def build(root):
    rows=[]
    for p in sorted(root.rglob("*")):
        if not p.is_file() or p.is_symlink():continue
        k=p.relative_to(root).as_posix();s=p.stat().st_size
        h=int.from_bytes(hashlib.sha256(k.encode()).digest()[:8],"big")
        tags=canonical([("class",str(h%64)),("kind",p.suffix[:100]),("retention","long" if h%19 else "short"),("area",k.split("/")[0])]) if h%5 else ()
        rows.append(Row("native-paths",k,f"{h:016x}",1,tags,s))
    return rows
def rules(n,rows,dense):
    rng=random.Random(19 if dense else 11);out=[]
    for i in range(n):
        x=rng.choice(rows);pick=x.tags
        if dense:
            tags=canonical([("retention","long")]) if i%3 else ()
        elif pick and i%11:
            tags=canonical(rng.sample(list(pick),1+i%3))
        else:tags=()
        out.append(Rule(x.key.split("/")[0]+"/" if i%4==0 else "",tags,i%4096,1+i%31,i))
    return out
def main():
    selftest();rows=build(Path(sys.argv[1]));assert len(rows)>1000
    print("source real paths",len(rows),"synthetically tagged",sum(bool(x.tags)for x in rows))
    for dense in (False,True):
        rr=rules(1000,rows,dense)
        start=time.perf_counter_ns();a,n=naive(rows,rr);naive_ns=time.perf_counter_ns()-start
        start=time.perf_counter_ns();b,m,c,p=indexed(rows,rr);elapsed=time.perf_counter_ns()-start
        assert a==b
        print("tag1631 dense",dense,"rules",len(rr),"matches",len(a),"naive_examined",n,"index_examined",m,"postings",p,"naive_ns",naive_ns,"index_total_ns",elapsed,"index_build_ns",c,"decision_sha",digest(a))
        for threshold in (.125,.25,.5):
            start=time.perf_counter_ns();z,x,c,sc=adaptive(rows,rr,threshold);elapsed=time.perf_counter_ns()-start
            assert z==a
            print("tag1631 adaptive",dense,"threshold",threshold,"sparse_rules",sc,"examined",x,"total_ns",elapsed,"build_ns",c,"decision_sha",digest(z))
    print("geometry, cross-bucket version identity, stale tag revision and COPY snapshot controls PASS")
if __name__=="__main__":main()
