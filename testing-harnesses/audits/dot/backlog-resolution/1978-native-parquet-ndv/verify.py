import json,pathlib,base64,subprocess,tempfile,datasketches as ds
d=pathlib.Path(__file__).parent
r=json.loads((d/'out/native-results.json').read_text())
cells=[]
for root in [pathlib.Path('/tmp/zs-resume/studies/1974/data'),d/'data']:
 for x in json.loads((root/'manifest.json').read_text()):
  n=x['name']+'.bin' if root==d/'data' else x['name']+'-'+x['field']+'.bin';cells.append((x,root/n))
assert len(cells)==32 and len(r)==2*len(cells)+5
for i,(x,p) in enumerate(cells):
 a,b=r[2*i:2*i+2];n=ds.compact_theta_sketch.deserialize(base64.b64decode(a['compact_v3_base64']))
 assert b['compact_v3_base64']==a['compact_v3_base64'] and b['cache_hits']==1 and b['read_bytes']==0
 assert n.num_retained==a['retained'] and n.theta64==a['theta'] and n.get_estimate()==a['estimate']
 with tempfile.TemporaryDirectory() as tmp:
  f=pathlib.Path(tmp)/"oracle.sketch";subprocess.run(['/tmp/zs-resume/studies/1972/out/oracle',str(p),str(f),'8','-'],check=True,capture_output=True)
  g=ds.compact_theta_sketch.deserialize(f.read_bytes());low=min(n.theta64,g.theta64)
  assert [y for y in n if y<low]==[y for y in g if y<low]
 assert a['Rows']==x['rows'] and a['Nulls']==x['nulls'] and a['Empty']==x['empty']
 print(x['name'],x['field'],n.num_retained,round(n.get_estimate(),2),a['read_bytes'],b['read_bytes'])
for a in r[-5:]:
 n=ds.compact_theta_sketch.deserialize(base64.b64decode(a['compact_v3_base64']));assert n.num_retained==a['retained'] and n.theta64==a['theta']
print("32 native typed cells verified against independent raw Apache Go/Python samples; warm caches exact, union and generations externally decoded")
