from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('func (r *remoteStore) fill(key string, size int64, pages []*remotePage, owned []int64, first int64) {','''func (r *remoteStore) fill(key string, size int64, pages []*remotePage, owned []int64, first int64, prefetched, allowDisk bool) {''')
old='''if name != "" {
					r.disk.put(name, run[i].k.idx, run[i].data)
				}'''
one(old,'''if name!=""&&allowDisk{
 if prefetched{ma1192AheadPuts.Add(1)}else{ma1192DemandPuts.Add(1)}
 r.disk.put(name,run[i].k.idx,run[i].data)
 }''')
one('r.disk.put(name, idx, p.data)','ma1192SeedPuts.Add(1);r.disk.put(name,idx,p.data)')
x='r.fill(key, size, pages, owned, first)'
a=s.index('func (r *remoteStore) readAtCtx');b=s.index('\n}',a)+2
f=s[a:b];assert f.count(x)==1
s=s[:a]+f.replace(x,'r.fill(key,size,pages,owned,first,false,true)',1)+s[b:]
a=s.index('func (r *remoteStore) prefetch(');b=s.index('\n}',a)+2
f=s[a:b];assert f.count(x)==1
f=f.replace('pages, owned := r.acquire(key, first, last)','''allowDisk:=true
 if r.disk!=nil&&ma1192On.Load()&&bytes>max(0,r.disk.limit-r.disk.bytes()){
  allowDisk=false
  ma1192Skipped.Add(bytes)
 }
 pages,owned:=r.acquire(key,first,last)''',1)
f=f.replace(x,'r.fill(key,size,pages,owned,first,true,allowDisk)',1)
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
