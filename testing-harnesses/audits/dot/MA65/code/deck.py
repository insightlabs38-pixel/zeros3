"""Evaluate source reuse on actual selected preparation decks without changing publication."""
import csv,re,sys
from pathlib import Path
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(("family","policy","window","ready","batches","jobs","source_B","duplicate_B","duplicate_reads","compare_B","scan_candidates","max_batch_positions","over_legacy"))
def parse(f):
 rows={}; groups=[]
 for line in f.read_text().splitlines():
  if line.startswith("C "):
   _,pos,*w=line.split()
   pairs=[tuple(map(int,x.split(":"))) for x in w]
   rid=pairs[0][0]
   assert rid not in rows
   rows[rid]=(int(pos),pairs)
  elif line.startswith("P ["):
   groups.append(list(map(int,re.findall(r"\d+",line))))
 return rows,groups

def measure(rows,groups):
 c=w=d=pos=0
 visited=set()
 for batch in groups:
  seen=set();ordered=[]
  for v in batch:
   assert v not in visited
   visited.add(v)
   i,items=rows[v]
   ordered.append(i)
   for src,sz in items:
    w+=sz
    if src in seen:
     d+=sz;c+=1
    seen.add(src)
  if ordered:pos=max(pos,max(ordered)-min(ordered)+1)
 return len(visited),w,d,c,pos

def replay(rows,window,group_size=8,byte_cap=256<<20):
 todo=list(rows);groups=[]
 scans=0
 while todo:
  pending=todo[:window];todo=todo[window:]
  first=pending.pop(0);seq=[first]
  seen={src for src,_ in rows[first][1]}
  w=sum(sz for _,sz in rows[first][1])
  while len(seq)<group_size and pending:
   best=None;bi=None;expected_bytes=0
   for i,v in enumerate(pending):
    items=rows[v][1]; n=sum(sz for _,sz in items)
    if w+n>byte_cap:continue
    scans+=1
    value=(sum(sz for src,sz in items if src in seen),-rows[v][0])
    if best is None or value>best:best,bi,expected_bytes=value,i,n
   if bi is None:break
   v=pending.pop(bi);seq.append(v)
   w+=expected_bytes
   seen.update(src for src,_ in rows[v][1])
  todo=pending+todo
  if len(seq)>1:groups.append(seq)
 return groups,scans

for f in map(Path,sys.argv[1:]):
 rows,actual=parse(f);fam=f.stem.removeprefix("deck-")
 n,w,d,c,pos=measure(rows,actual)
 out.writerow((fam,"observed",8,len(rows),len(actual),n,w,d,c,d,0,pos,0))
 for k in (8,16,32,64,128,len(rows)):
  groups,scans=replay(rows,k)
  n2,w2,d2,c2,pos2=measure(rows,groups)
  out.writerow((fam,"bounded-greedy",k,len(rows),len(groups),n2,w2,d2,c2,d,scans,pos2,d2-d))
