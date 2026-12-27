import argparse,collections,hashlib,json,re,struct,zlib
from pathlib import Path
EXPECTED={"20kseries.json":"87d2636962fe2b4de398ef920f737151876502cca8110be788d642560cbbd7c4","e2e-output.txt":"d7786ce1fdbdbcab6bcd6d2cd48e4fca9572eb5d9b0c6c35f4675fa60313d253","e2e-64k-page-output.txt":"f0a593a1bdf7aca81a7e11e53f43019029231580653ec6e9f2c08ad8546869f1"}
def sha(x):return hashlib.sha256(x).hexdigest()
def canon(r):return json.dumps(r,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()
def source(d,n):
 b=(d/n).read_bytes();assert sha(b)==EXPECTED[n]
 if n.endswith(".json"):return [json.loads(l) for l in b.splitlines()]
 out=[]
 for line in b.decode().split("\n"):
  if not line or line.startswith("#"):continue
  m=re.fullmatch(r'([A-Za-z_:][A-Za-z0-9_:]*)(?:\{(.*)\})?\s+\S+(?:\s+\S+)?',line)
  if not m:raise ValueError("unsupported actual sample grammar")
  row={"__name__":m[1]};labels=m[2] or "";at=0
  while at<len(labels):
   lb=re.match(r'([A-Za-z_][A-Za-z0-9_]*)="((?:[^"\\]|\\["\\n])*)"(?:,|$)',labels[at:])
   if not lb:raise ValueError("unsupported actual label grammar")
   val=re.sub(r'\\(["\\n])',lambda z:{"n":"\n",'"':'"',"\\":"\\"}[z[1]],lb[2])
   assert lb[1] not in row;row[lb[1]]=val;at+=lb.end()
  assert "job" not in row and "instance" not in row
  row["job"]="node-exporter";row["instance"]=n
  out.append(row)
 return out
def vi(x):
 assert x>=0;b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
class Reader:
 def __init__(self,b):self.b=b;self.i=0
 def get(self):
  n=shift=0
  while True:
   v=self.b[self.i];self.i+=1;n|=(v&127)<<shift
   if v<128:return n
   shift+=7;assert shift<64
 def raw(self):n=self.get();v=self.b[self.i:self.i+n];self.i+=n;assert len(v)==n;return v
 def end(self):assert self.i==len(self.b)
def blob(x):return vi(len(x))+x
def listenc(vals):return vi(len(vals))+b"".join(vi(v) for v in vals)
def tuplesenc(vals):return vi(len(vals))+b"".join(listenc(v) for v in vals)
def tuplesdec(b):
 r=Reader(b);out=[tuple(r.get() for _ in range(r.get())) for _ in range(r.get())];r.end();return out
def compress(b):z=zlib.compress(b,6);assert zlib.decompress(z)==b;return len(z)
def inverted(rows):
 out=collections.defaultdict(list)
 for i,r in enumerate(rows):
  for t in r:out[t].append(i)
 return out
def postenc(p):
 out=bytearray(vi(len(p)))
 for k,v in sorted(p.items()):
  out+=vi(k)+vi(len(v));prev=0
  for x in v:out+=vi(x-prev);prev=x
 return bytes(out)
def postdec(b):
 r=Reader(b);p={}
 for _ in range(r.get()):
  k=r.get();prev=0;v=[]
  for _ in range(r.get()):prev+=r.get();v.append(prev)
  p[k]=v
 r.end();return p
def matches(row,q):return all((row.get(k,"")==v)==eq for k,v,eq in q)
def main():
 ap=argparse.ArgumentParser();ap.add_argument("data",type=Path);ap.add_argument("out",type=Path);args=ap.parse_args()
 out={"sources":EXPECTED,"corpora":{}}
 for name,rows in [("official-benchmark",source(args.data,"20kseries.json")),("node-fixture",source(args.data,"e2e-output.txt")+source(args.data,"e2e-64k-page-output.txt"))]:
  assert all(isinstance(k,str) and isinstance(v,str) for r in rows for k,v in r.items())
  tokens=sorted({(k,v) for r in rows for k,v in r.items()});tid={v:i for i,v in enumerate(tokens)}
  rowtokens=[tuple(sorted(tid[t] for t in r.items())) for r in rows]
  ds=vi(len(tokens))+b"".join(blob(k.encode())+blob(v.encode()) for k,v in tokens);rd=Reader(ds);dt=[(rd.raw().decode(),rd.raw().decode()) for _ in range(rd.get())];rd.end();assert dt==tokens
  bb=tuplesenc(rowtokens);assert tuplesdec(bb)==rowtokens
  flatPost=inverted(rowtokens);assert dict(flatPost)==postdec(postenc(flatPost))
  queries=[]
  for i in range(96):
   r=rows[i*197%len(rows)];pairs=sorted(r.items());k,v=pairs[(i*17)%len(pairs)]
   if i%6==0:q=[(k,v,True)]
   elif i%6==1:q=[(k,v,False)]
   elif i%6==2:q=[("__name__",r["__name__"],True),(k,v,True)]
   elif i%6==3:q=[(k,"",True)]
   elif i%6==4:q=[("not-in-fixture-2373","",True),(k,v,True)]
   else:q=[("instance",r.get("instance",""),True),(k,v,False)]
   queries.append(q)
  def frompost(p,n,conds):
   candidate=set(range(n))
   for k,v,eq in conds:
    chosen=set(p.get(tid.get((k,v),-1),[]))
    if v=="":
     present={j for (lk,lv),t in tid.items() if lk==k for j in p.get(t,[])}
     chosen|=set(range(n))-present
    if not eq:chosen=set(range(n))-chosen
    candidate&=chosen
   return candidate
  truth=[sorted(i for i,r in enumerate(rows) if matches(r,q)) for q in queries]
  for q,w in zip(queries,truth):assert sorted(frompost(flatPost,len(rows),q))==w
  flat={"symbol_dictionary":compress(ds),"rows":compress(bb),"postings":compress(postenc(flatPost)),"postings_entries":sum(map(len,flatPost.values()))}
  flat["total"]=sum(flat[k] for k in ("symbol_dictionary","rows","postings"))
  result={"rows":len(rows),"unique_rows":len(set(rowtokens)),"tokens":len(tokens),"canonical_json_bytes":sum(len(canon(r))+1 for r in rows),"canonical_json_compressed":compress(b"".join(canon(r)+b"\n" for r in rows)),"semantic_sha256":sha(b"".join(canon(r)+b"\n" for r in rows)),"flat":flat,"arms":{}}
  for arm in ("name-vs-other","source-target"):
   metric=lambda k:k=="__name__" if arm=="name-vs-other" else k not in ("job","instance")
   left=[];right=[];lids={};rids={};observed=[]
   def intern(x,ids,items):
    if x not in ids:ids[x]=len(items);items.append(x)
    return ids[x]
   for r in rowtokens:
    a=tuple(t for t in r if metric(tokens[t][0]));b=tuple(t for t in r if not metric(tokens[t][0]))
    observed.append((intern(a,lids,left),intern(b,rids,right)))
   assert tuplesdec(tuplesenc(left))==left and tuplesdec(tuplesenc(right))==right and tuplesdec(tuplesenc(observed))==observed
   assert [tuple(sorted(left[x]+right[y])) for x,y in observed]==rowtokens
   lp,rp=inverted(left),inverted(right);assert dict(lp)==postdec(postenc(lp)) and dict(rp)==postdec(postenc(rp))
   la,ra=collections.defaultdict(list),collections.defaultdict(list)
   for i,(x,y) in enumerate(observed):la[x].append(i);ra[y].append(i)
   assert dict(la)==postdec(postenc(la)) and dict(ra)==postdec(postenc(ra))
   receipts=[]
   for q,w in zip(queries,truth):
    lc=frompost(lp,len(left),[x for x in q if metric(x[0])]);rc=frompost(rp,len(right),[x for x in q if not metric(x[0])])
    le=sum(len(la[x]) for x in lc);re=sum(len(ra[x]) for x in rc)
    if le<=re:got=sorted(i for x in lc for i in la[x] if observed[i][1] in rc)
    else:got=sorted(i for x in rc for i in ra[x] if observed[i][0] in lc)
    assert got==w;receipts.append({"query_sha256":sha(json.dumps(q,separators=(",",":")).encode()),"left":len(lc),"right":len(rc),"candidate_rows":min(le,re),"matched":len(got),"result_sha256":sha(listenc(got))})
   cost={"symbol_dictionary":compress(ds),"projection_dictionary":compress(tuplesenc(left))+compress(tuplesenc(right)),"observed_pairs":compress(tuplesenc(observed)),"projection_postings":compress(postenc(lp))+compress(postenc(rp)),"two_adjacencies":compress(postenc(la))+compress(postenc(ra))}
   cost["total"]=sum(cost.values())
   result["arms"][arm]={"metric_ids":len(left),"source_ids":len(right),"actual_distinct_pairs":len(set(observed)),"dense_slots":len(left)*len(right),"dense_grid_4B":len(left)*len(right)*4,"cost":cost,"postings_entries":sum(map(len,lp.values()))+sum(map(len,rp.values())),"adjacency_entries":sum(map(len,la.values()))+sum(map(len,ra.values())),"queries":receipts}
  out["corpora"][name]=result
 args.out.write_text(json.dumps(out,separators=(",",":"))+"\n")
if __name__=="__main__":main()
