#!/usr/bin/env python3
"""Actual CBOR sequence shape; model root-directory vs full-directory cost."""
import collections,hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1])
manifest=json.loads(pathlib.Path(sys.argv[2]).read_text())
raw=(root/'sequence.cbor').read_bytes(); directory=(root/'directory.json').read_bytes()
assert hashlib.sha256(raw).hexdigest()==manifest['source_sha']
assert hashlib.sha256(directory).hexdigest()==manifest['directory_sha']
items=json.loads(directory)
assert len(items)==manifest['items']
roots=manifest['roots']
counts=[];sizes=[];maps=collections.Counter();keys=collections.Counter();duplicates=0
for i,q in enumerate(items):
 if q['major']!=5:continue
 maps[q['children']//2]+=1
 seen=collections.Counter();j=i+1
 while j<q['subtreeEnd']:
  key=items[j];b=raw[key['offset']:key['offset']+key['size']];seen[b]+=1;keys[len(b)]+=1
  val=key['subtreeEnd'];j=items[val]['subtreeEnd']
 assert j==q['subtreeEnd']
 duplicates+=sum(n-1 for n in seen.values())
last=0
for r in roots:
 q=items[r];assert q['parent']==-1 and q['offset']==last
 counts.append(q['subtreeEnd']-r);sizes.append(q['size']);last+=q['size']
 assert hashlib.sha256(raw[q['offset']:last]).hexdigest()==q['sha']
assert last==len(raw)
print(json.dumps(dict(source_bytes=len(raw),items=len(items),roots=len(roots),root_item_max=max(counts),root_item_median=sorted(counts)[len(counts)//2],root_byte_max=max(sizes),map_count=sum(maps.values()),map_pairs_hist=dict(sorted(maps.items())),encoded_key_extent_hist=dict(sorted(keys.items())),raw_duplicate_key_count=duplicates,model_full_64B=len(items)*64,model_root_24B=len(roots)*24,model_root_16B=len(roots)*16),sort_keys=True,indent=2))
