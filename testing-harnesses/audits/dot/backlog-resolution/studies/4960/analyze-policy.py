"""Evaluate matched policy histories without using timing as approval criterion."""
import re,json,sys,statistics
text=open(sys.argv[1]).read()
assert '--- PASS: TestDuckDBMixedGeometry4960 ' in text, 'missing verified native panel'
arms={};active=None
for line in text.splitlines():
 m=re.search(r'=== RUN\s+TestDuckDBMixedGeometry4960/([^/]+)/([^/\s]+)',line)
 if m:active=m.groups();arms[active]={'physical':[],'reuse':[]}
 m=re.search(r'policy=(\S+) step=(\d+) source=(\S+) mode=(\S+) allocated=(\d+) incremental=(-?\d+) input=(\d+)',line)
 if m:
  a,i,s,mode,b,delta,inp=m.groups();assert active and a==active[1]
  arms[active]['physical'].append(dict(step=int(i),source=s,mode=mode,allocated=int(b),incremental=int(delta),input=int(inp)))
 m=re.search(r'policy=(\S+) step=(\d+) source=(\S+) nativeRefs=(\d+) uniqueLogicalChunkBytes=(\d+) adjacentReusable=(\d+) historyReusable=(\d+)',line)
 if m:
  a,i,s,n,u,adj,h=m.groups();assert active and a==active[1]
  arms[active]['reuse'].append(dict(step=int(i),source=s,refs=int(n),unique=int(u),adjacent=int(adj),historical=int(h)))
assert len(arms)==8 and all(len(v['physical'])==len(v['reuse'])==5 for v in arms.values())
out=[]
for h in sorted(set(a[0] for a in arms)):
 v={k[1]:a for k,a in arms.items() if k[0]==h};refs=v['cdc']['physical'];assert all([x['source'] for x in a['physical']]==[x['source'] for x in refs] for a in v.values())
 rows={}
 for k,a in v.items():
  phys=a['physical'];reuse=a['reuse'];rows[k]=dict(final=phys[-1]['allocated'],sumSettled=sum(x['allocated'] for x in phys),worst=max(x['incremental'] for x in phys),reuseHistory=sum(x['historical'] for x in reuse),reuseAdjacent=sum(x['adjacent'] for x in reuse),steps=phys,logical=reuse)
 out.append(dict(order=h,policies=rows,lowestFinal=min(rows,key=lambda k:rows[k]['final']),lowestCumulativeSettled=min(rows,key=lambda k:rows[k]['sumSettled'])))
print(json.dumps(out,indent=2))
