import csv,math,sys
from pathlib import Path
import networkx as nx
import json,itertools
base=Path(sys.argv[1]);src=Path(sys.argv[2])
coords={}
for r in csv.reader((base/'airports.dat').open()):
 try:
  i=int(r[0]);a=float(r[6]);b=float(r[7])
  if math.isfinite(a) and math.isfinite(b) and abs(a)<=90 and abs(b)<=180:coords[i]=math.radians(a),math.radians(b)
 except ValueError:pass
g=nx.DiGraph()
for r in csv.reader((base/'routes.dat').open()):
 try:i,j=int(r[3]),int(r[5])
 except ValueError:continue
 if r[7]!='0' or i==j or i not in coords or j not in coords:continue
 a,b=coords[i],coords[j]
 x=math.sin((a[0]-b[0])/2)**2+math.cos(a[0])*math.cos(b[0])*math.sin((a[1]-b[1])/2)**2
 # Match the documented positive round-half-up metre cost.
 w=math.floor(12742000*math.asin(math.sqrt(min(1,max(0,x))))+.5)
 g.add_edge(i,j,weight=w)
assert len(g)==3214 and g.number_of_edges()==36906
for line in src.read_text().splitlines():
 q=json.loads(line);s,t=q['Source'],q['Target'];actual=[]
 try:
  for p in itertools.islice(nx.shortest_simple_paths(g,s,t,weight='weight'),10):
   actual.append(sum(g[a][b]['weight']for a,b in zip(p,p[1:])))
 except nx.NetworkXNoPath:pass
 assert actual==q['Costs'],(q['Query'],actual,q['Costs'])
 for p,c in zip(q['Paths'],q['Costs']):
  assert p[0]==s and p[-1]==t and len(p)==len(set(p))
  assert sum(g[a][b]['weight']for a,b in zip(p,p[1:]))==c
 print('query',q['Query'],'ranks',len(actual),'exact_costs_and_paths',True)
print('networkx',nx.__version__,'all exact')
