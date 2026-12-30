import hashlib,io,json,pathlib,random,sys
import lazrs
from reference import decode
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
real=json.loads(pathlib.Path('studies/4235/out/result.json').read_text())
source=[(q['points'],q['bytes']) for x in real for q in x['rows']]
rng=random.Random(4237)
panels=[
 ('real-repeated',True,(source*130)[:65536]),
 ('flat-rescale',False,[(0,4096)]*65536),
 ('small-walk',True,[(2048+(i%37),4096+(i%53)) for i in range(65536)]),
 ('numeric-extrema',True,[(a,b) for a,b in zip([1,0x7fffffff,0x80000000,0xffffffff,0,1,2,3,4,0x80000001]*128,[0xffffffff,0x80000000,0,1,2,3,4,8,16,0x7fffffff]*128)]),
 ('random-full-u32',True,[(rng.randrange(1<<32),rng.randrange(1<<32)) for _ in range(4096)]),
]
def sha(b):return hashlib.sha256(b).hexdigest()
rows=[]
for label,a,vals in panels:
 vlr=lazrs.LazVlr.new_for_compression(6,0,a);f=io.BytesIO();lazrs.write_chunk_table(f,vals,vlr);b=f.getvalue()
 f.seek(0);oracle=lazrs.read_chunk_table_only(f,vlr)
 assert oracle==vals,(label,oracle[:2],vals[:2])
 actual,used=decode(b,a,0);assert actual==vals,(label,next((i for i,(x,y) in enumerate(zip(actual,vals)) if x!=y),None))
 # Numeric controls are standalone encoding tests, not physical file layouts.
 p=out/(label+'.bin');p.write_bytes(b)
 rows.append(dict(label=label,adaptive=a,count=len(vals),bytes=len(b),consumed=used,sha=sha(b),tail=(len(b)-used),canonicalSHA=sha(b''.join(x.to_bytes(4,'little')+y.to_bytes(4,'little') for x,y in vals))))
print(json.dumps(rows,separators=(',',':')))
