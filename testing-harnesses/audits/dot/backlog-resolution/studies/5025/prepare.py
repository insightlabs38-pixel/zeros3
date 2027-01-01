"""Exact logical range-partition placement model over actual metadata chronology."""
import bisect,collections,gzip,hashlib,json,statistics,sys
events=[json.loads(l) for l in gzip.open(sys.argv[1],'rt')];assert len(events)==21559
def encode(e):return json.dumps(e,sort_keys=True,separators=(',',':')).encode()
def key(e):return f"{e['project']}/{e['t']:020d}/{e['id']}"
chron=sorted(events,key=lambda x:(x['t'],x['id']));allrows={key(e):encode(e) for e in chron};assert len(allrows)==len(events)
def weight(k,v):return len(k.encode())+len(v)
def digest(rows):
 h=hashlib.sha256(b'ZeroS3 range partition reference v1\0')
 for k,v in sorted(rows.items()):h.update(k.encode()+b'\0'+hashlib.sha256(v).digest())
 return h.hexdigest()
def fences(rows,n):
 a=sorted(rows);total=sum(weight(k,rows[k]) for k in a);target=total/n;out=[];seen=0
 for i,k in enumerate(a):
  if len(out)<n-1 and seen>=(len(out)+1)*target and i>0:out.append(k)
  seen+=weight(k,rows[k])
 return out
def ranges_of(rows,fs):
 g=[[] for _ in range(len(fs)+1)]
 for k in sorted(rows):g[bisect.bisect_right(fs,k)].append(k)
 return g
def loads(rows,gs):return [sum(weight(k,rows[k]) for k in g) for g in gs]
def assign(ws,n):
 node=[0]*n;out=[0]*len(ws)
 for i in sorted(range(len(ws)),key=lambda i:(-ws[i],i)):
  j=min(range(n),key=lambda k:(node[k],k));out[i]=j;node[j]+=ws[i]
 return out
def nodebytes(ws,a,n):
 out=[0]*n
 for j,x in zip(a,ws):out[j]+=x
 return out
def rebalance(ws,a,n,target):
 a=a.copy();moves=0
 for _ in range(len(a)):
  ls=nodebytes(ws,a,n);old=max(ls);bad=max(range(n),key=lambda j:(ls[j],-j));best=None
  if old<=target:break
  for i,v in enumerate(ws):
   if a[i]!=bad or v==0:continue
   for dest in range(n):
    if dest==bad:continue
    q=ls.copy();q[bad]-=v;q[dest]+=v
    if max(q)>=old:continue
    score=(max(q),v,dest,i)
    if best is None or score<best:best=score
  if best is None:break
  _,v,dest,i=best;a[i]=dest;moves+=1
 return a,moves

from pathlib import Path
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
oracle={x['epoch']:x for x in map(json.loads,open(sys.argv[3])) if x['nodes']==4 and x['mode']=='adaptive'}
n=4;rows={};f=None;a=None
for ep in range(1,13):
 for e in chron[(ep-1)*len(chron)//12:ep*len(chron)//12]:rows[key(e)]=allrows[key(e)]
 if ep>=7:
  for k in sorted(rows)[ep*11:ep*11+24]:rows.pop(k)
 total=sum(weight(k,v) for k,v in rows.items())
 if f is None:f=fences(rows,n*4);gs=ranges_of(rows,f);ws=loads(rows,gs);a=assign(ws,n)
 else:
  gs=ranges_of(rows,f);ws=loads(rows,gs)
  while True:
   limit=total/(n*4)*1.65;idx=max(range(len(ws)),key=lambda i:ws[i])
   if ws[idx]<=limit or len(gs[idx])<2:break
   g=gs[idx];half=ws[idx]/2;seen=0;at=1
   for i,k in enumerate(g[:-1]):
    seen+=weight(k,rows[k])
    if seen>=half:at=i+1;break
   f.insert(idx,g[at]);a.insert(idx,a[idx]);gs=ranges_of(rows,f);ws=loads(rows,gs)
  a,moves=rebalance(ws,a,n,total/n*1.24)
 assert digest(rows)==oracle[ep]['logicalSHA'] and len(rows)==oracle[ep]['rows']
 if ep not in (1,4,8,12):continue
 desc=dict(epoch=ep,ranges=f,owners=a,rows=len(rows),logicalSHA=digest(rows))
 (out/f'epoch{ep}-descriptor.json').write_bytes(encode(desc))
 wire=b''.join(encode(dict(key=k,value=rows[k].decode(),owner=a[bisect.bisect_right(f,k)]))+b'\n' for k in sorted(rows))
 (out/f'epoch{ep}-rows.jsonl.gz').write_bytes(gzip.compress(wire,mtime=0))
 print(json.dumps(desc,sort_keys=True),flush=True)
