# A separate controlled posting test, not a claim of real duplicate headers.
from pathlib import Path
src=Path('studies/4198/model.py').read_text();start=src.index('def u(');end=src.index('results=[];tokens={}')
exec(src[start:end])
keys={b'a comment':[0,3,9],b'a other':[1,7],b'b':[2,4,5]}
prev=b'';p=b''
for k,ords in sorted(keys.items()):p+=row(k,ords,prev);prev=k
assert page_decode(p)==keys
import json
print(json.dumps(dict(duplicateFullHeaders=2,postings=keys[b'a comment'],distinctFullKeys=len(keys),firstTokenCollision=True,rawPageBytes=len(p)),indent=2))
