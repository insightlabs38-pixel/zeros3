from collections import Counter, defaultdict
import csv, heapq, importlib.util, json, sys
spec=importlib.util.spec_from_file_location('oracle','lr736/measure.py')
oracle=importlib.util.module_from_spec(spec);spec.loader.exec_module(oracle)
def rows(path):
 b=open(path,'rb').read()
 assert len(b)%36==0
 return [(b[i:i+32],int.from_bytes(b[i+32:i+36],'little')) for i in range(0,len(b),36)]
def ingest(paths):
 keys={};lens=[];members=[]
 for p in paths:
  cs=[]
  for h,l in rows(p):
   j=keys.setdefault(h,len(lens))
   if j==len(lens):lens.append(l)
   assert lens[j]==l
   cs.append(j)
  members.append(cs)
 return lens,members
def sequence(lens,members,adjust):
 n=len(members);parent=list(range(n));owner={}
 def root(j):
  while j!=parent[j]:
   parent[j]=parent[parent[j]];j=parent[j]
  return j
 for i,ms in enumerate(members):
  for c in ms:
   a,b=root(owner.setdefault(c,i)),root(i)
   if a!=b:parent[max(a,b)]=min(a,b)
 groups=defaultdict(list)
 for i in range(n):groups[root(i)].append(i)
 q=[];by_member=[[] for _ in members];shifts=[]
 for _, group in sorted(groups.items()):
  # Collect first positions only for keys appearing once in each member.
  def offset_map(i):
   pos=0; seen={}; dup=set()
   for c in members[i]:
    if c in seen:dup.add(c)
    else:seen[c]=pos
    pos+=lens[c]
   return {c:p for c,p in seen.items() if c not in dup}
  base=offset_map(group[0])
  curs=[]
  for i in group:
   shift=0
   if adjust and i!=group[0]:
    cur=offset_map(i)
    votes=Counter(p-base[c] for c,p in cur.items() if c in base)
    if votes:
     shift,major=votes.most_common(1)[0]
     if major<8 or major*4<sum(votes.values())*3:shift=0
   shifts.append(shift)
   if members[i]:heapq.heappush(curs,(-shift,i,0))
  while curs:
   pos,i,j=heapq.heappop(curs);c=members[i][j]
   q.append(c);by_member[i].append(c)
   if j+1<len(members[i]):heapq.heappush(curs,(pos+lens[c],i,j+1))
 assert by_member==members
 return q, sum(shift!=0 for shift in shifts)
def main():
 cases=[
 ('curl-six',[f'lr737/tmp/curl-{v}-gzip.refs' for v in range(19,25)],'lr737/raw/gzip-chrono.json'),
 ('cmake-pair',[f'lr735/tmp/cmake-4.3.{v}-gzip.refs' for v in range(5,7)],'lr736/raw/cmake-gzip.json'),
 *[(sh,[f'lr740/tmp/{sh}-{v}.refs' for v in range(4)],None) for sh in ('prefix','piecewise')]
 ]
 w=csv.writer(sys.stdout,lineterminator='\n')
 w.writerow('fixture capacity refs distinct aligned baseline_reads baseline_bytes shifted_reads shifted_bytes'.split())
 for name,paths,control in cases:
  lens,members=ingest(paths)
  b,_=sequence(lens,members,False);a,n=sequence(lens,members,True)
  assert sorted(a)==sorted(b)
  if control:
   old=json.load(open(control))
   assert b==old["Seq"] and lens==old["Lens"]
  for k in (0,64,128,256,512,1024,4096,65536):
   cap=k<<10;x=oracle.greedy(b,lens,cap);y=oracle.greedy(a,lens,cap)
   w.writerow((name,cap,len(b),len(lens),n,*x,*y))
if __name__=='__main__':main()
