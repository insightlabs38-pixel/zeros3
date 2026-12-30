import pathlib,sys,json,bisect,random,collections,importlib.util
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('idx',root/'4346/reference.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);nom=m.nom;F=nom.F
def hybrid(idx,lo,hi):
 rows,starts,prefix,node=idx;upper=bisect.bisect_left(starts,hi);middle=bisect.bisect_left(starts,lo,0,upper);lower=bisect.bisect_left(prefix,lo,0,middle)
 out=[];direct=nodes=leaves=0
 def apply(i):
    r=rows[i];s=m.selected(r,lo,hi)
    if s:out.append(s)
 # The new-start suffix is guaranteed within the half-open interval by
 # start time alone. Only older overlapping entries require max-end pruning.
 for i in range(middle,upper):direct+=1;apply(i)
 if middle-lower<=32:
    for i in range(lower,middle):
        direct+=1
        if rows[i][1]>=lo:apply(i)
 else:
    def walk(t):
        nonlocal nodes,leaves
        if t is None:return
        nodes+=1;a,b,mx,l,r=t
        if a>=middle or b<=lower or mx<lo:return
        if b-a==1:leaves+=1;apply(a);return
        walk(l);walk(r)
    walk(node)
 return sorted(out),direct,nodes,leaves
def compare(idx,queries):
    result=collections.Counter()
    for lo,hi in queries:
        got,direct,nodes,leaves=hybrid(idx,lo,hi)
        prev,linear,prefix,treeNodes,treeLeaves=m.query(idx,lo,hi);assert got==prev
        for k,v in zip(['queries','matches','linear','prefix','treeNodes','treeLeaves','hybridDirect','hybridNodes','hybridLeaves'],[1,len(got),linear,prefix,treeNodes,treeLeaves,direct,nodes,leaves]):result[k]+=v
    return dict(result)
def main():
 small=json.loads(pathlib.Path(sys.argv[1]).read_text());sr=json.loads(pathlib.Path(sys.argv[2]).read_text());field=json.loads(pathlib.Path(sys.argv[3]).read_text());fr=json.loads(pathlib.Path(sys.argv[4]).read_text())
 groups=collections.defaultdict(list);i=0
 for f in small['rows']:
    for j,r in enumerate(f['records']):
        a=m.row(f['file'],j,r,i);i+=1
        if a is not None:groups[r['sid']].append(a)
 stats=collections.Counter()
 for sid,rows in groups.items():stats.update(compare(m.index(rows),[(int(q['lo']),int(q['hi'])) for q in sr['results'] if q['sid']==sid]))
 frows=[]
 for f in field['rows']:
    for j,r in enumerate(f['records']):frows.append(m.row(f['file'],j,r,len(frows)))
 fieldStats=compare(m.index(frows),[(int(q['lo']),int(q['hi'])) for q in fr['results']])
 template=max(groups.values(),key=len);t0=min(r[0] for r in template);span=max(nom.ceil(r[1]-t0) for r in template)+1;large=[]
 for k in range(800):
    shift=k*(span+1000000000)
    for f,j,r,i0 in [(r[3],r[4],r[5],r[2]) for r in template]:large.append(m.row(f,j,r,len(large),shift))
 rng=random.Random(4346);query=[]
 for _ in range(96):
    r=large[rng.randrange(len(large))];lo=r[0]+rng.randrange(0,max(1,nom.ceil(r[1]-r[0])+1));query.append((lo,lo+1000000000))
 ordinary=compare(m.index(large),query);stress=list(large);start=min(r[0] for r in large);finish=max(r[1] for r in large)
 for j in range(5):
    t=start+j;period=(finish-t)*F(10-j,10)+1;desc=dict(template[0][5]);desc['samples']=2
    stress.append((t,F(t)+period,len(stress),'controlled-overlap',j,desc,period,0))
 overlap=compare(m.index(stress),query)
 print(json.dumps(dict(small=dict(stats),field=fieldStats,controlled=ordinary,overlap=overlap),separators=(',',':')))
if __name__=='__main__':main()
