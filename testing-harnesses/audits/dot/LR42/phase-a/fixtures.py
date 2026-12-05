from pathlib import Path
import hashlib, json, random, sys, zlib
out = Path(sys.argv[1]); out.mkdir(parents=True,exist_ok=True)
source = Path(sys.argv[2]).read_bytes()
r = random.Random(824157)
words=[f'release_{i:04x}'.encode() for i in range(1024)]
def source_text(n,seed):
    rng=random.Random(seed)
    j=bytearray()
    while len(j)<n:
        t=rng.randrange(1024)
        j+=b'{"route":"/files/'+words[t]+b'","size":'+str(rng.randrange(131072)).encode()+b',"tenant":'+str(rng.randrange(256)).encode()+b',"class":"'+words[rng.randrange(64)]+b'"}\n'
    return bytes(j[:n])
text=source_text(2<<20,55)
wide=source_text(7<<20,89)
collision = bytearray()
for i in range(40):
    p=source_text(64<<10,313+i%7)
    collision+=p+r.randbytes(24<<10)
skew = bytearray()
for i in range(64):
    skew.extend(bytes([i%7])*8192)
    skew.extend(source[(i*1939)%500000:(i*1939)%500000+24576])
cases=[
 ('narrow-text',text[:96<<10],6,zlib.Z_DEFAULT_STRATEGY),
 ('json-default',text,6,zlib.Z_DEFAULT_STRATEGY),
 ('json-fast',text,1,zlib.Z_DEFAULT_STRATEGY),
 ('json-max',wide,9,zlib.Z_DEFAULT_STRATEGY),
 ('raw-deflate-stored',text,0,zlib.Z_DEFAULT_STRATEGY),
 ('fixed-codes',text,6,zlib.Z_FIXED),
 ('mixed-entropy',bytes(collision),6,zlib.Z_DEFAULT_STRATEGY),
 ('skewed-blocks',bytes(skew),6,zlib.Z_DEFAULT_STRATEGY),
 ('random',r.randbytes(900<<10),6,zlib.Z_DEFAULT_STRATEGY),
 ('zeros3-go-holdout',source,6,zlib.Z_DEFAULT_STRATEGY),
]
records=[]
for name,data,level,strategy in cases:
    x=zlib.compressobj(level,zlib.DEFLATED,-15,8,strategy)
    encoded=x.compress(data)+x.flush()
    assert zlib.decompress(encoded,-15)==data
    a,b=out/(name+'.plain'),out/(name+'.deflate')
    a.write_bytes(data); b.write_bytes(encoded)
    records.append({'name':name,'level':level,'strategy':strategy,'plain':len(data),'deflate':len(encoded),
         'plain_sha':hashlib.sha256(data).hexdigest(),'deflate_sha':hashlib.sha256(encoded).hexdigest()})
(out/'cases.json').write_text(json.dumps(records,indent=2)+'\n')
print(f'zlib compiled={zlib.ZLIB_VERSION} runtime={zlib.ZLIB_RUNTIME_VERSION} cases={len(records)}')
