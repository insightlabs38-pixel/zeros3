from pathlib import Path
import hashlib,json,sys
def sha(b):return hashlib.sha256(b).hexdigest()
mode=sys.argv[1];manifest=Path(sys.argv[2])
if mode=='capture':
 source,replay=map(Path,sys.argv[3:5]);out=[]
 for p in sorted(source.glob('*.sst')):
  a=p.read_bytes();b=(replay/p.name).read_bytes();assert len(a)==len(b)
  ix=[i for i,(x,y)in enumerate(zip(a,b))if x!=y];assert ix
  lo,hi=min(ix),max(ix)+1;assert hi-lo<1024 and a[:lo]+a[hi:]==b[:lo]+b[hi:]
  out.append(dict(name=p.name,bytes=len(a),source_sha256=sha(a),regenerated_sha256=sha(b),offset=lo,end=hi,original_hex=a[lo:hi].hex(),outside_sha256=sha(a[:lo]+a[hi:]),different_bytes=len(ix)))
 manifest.write_text(json.dumps(out,indent=2)+'\n')
elif mode=='restore':
 src,dst=map(Path,sys.argv[3:5]);dst.mkdir(parents=True,exist_ok=True)
 for r in json.loads(manifest.read_text()):
  b=(src/r['name']).read_bytes();lo,hi=r['offset'],r['end'];assert len(b)==r['bytes'] and sha(b[:lo]+b[hi:])==r['outside_sha256']
  a=b[:lo]+bytes.fromhex(r['original_hex'])+b[hi:];assert sha(a)==r['source_sha256']
  (dst/r['name']).write_bytes(a);print(r['name'],sha(a))
else:raise SystemExit('capture or restore')
