import re,sys,json,pathlib
def read(p):
 direct,sql={},{}
 for l in open(p):
  m=re.search(r'direct source(\S+) key(\d+) budget(\d+) cap(\d+) limit(-?\d+) ok(\w+) result(\d+) physical(\d+) written(\d+) read(\d+) peak(\d+) elapsedNs(\d+)',l)
  if m:
   a=m.groups();k=tuple(a[:5]);assert k not in direct;direct[k]=(a[5]=='true',*(int(v)for v in a[6:]))
  m=re.search(r'sql query(\d+) mem(\d+) cap(\d+) ok(\w+) rows(\d+) digest([a-f0-9]+) spilled(\d+) elapsedNs(\d+)',l)
  if m:
   a=m.groups();k=tuple(a[:3]);assert k not in sql;sql[k]=(a[3]=='true',int(a[4]),a[5],int(a[6]),int(a[7]))
 return direct,sql
a,x=read(sys.argv[1]);b,y=read(sys.argv[2]);assert len(a)==len(b)==432 and len(x)==len(y)==40 and set(a)==set(b) and set(x)==set(y)
rescues=[];loose=0
for k,o in a.items():
 n=b[k];assert not(o[0] and not n[0]),('direct regression',k,o,n)
 if not o[0] and n[0]:rescues.append(k)
 budget,cap,limit=map(int,k[2:5])
 if cap==0 or cap==64<<30 or cap//8>budget or limit>=0:
  assert o[:5]==n[:5],('original policy mismatch',k,o,n);loose+=1
for k,o in x.items():
 n=y[k];assert not(o[0] and not n[0]),('sql regression',k);assert not(o[0] and n[0]) or o[1:3]==n[1:3],('sql digest',k)
 if k[2]=='0':assert o[:4]==n[:4],('default SQL',k,o,n)
assert rescues
print(json.dumps(dict(direct_arms=len(a),sql_arms=len(x),rescues=rescues,new_refusals=0,unchanged_policy_arms=loose,sql_spill=[dict(query=k,old=x[k][3],new=y[k][3])for k in x if x[k][3]!=y[k][3]]),indent=2))
