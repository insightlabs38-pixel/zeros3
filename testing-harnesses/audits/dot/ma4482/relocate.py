#!/usr/bin/env python3
"""Move authentic Parquet Bloom blobs into inter-chunk gaps, not a new codec."""
from collections import defaultdict
from hashlib import sha256
from pathlib import Path
import bisect
import json
import sys
import thriftpy2
from thriftpy2.protocol.compact import TCompactProtocolFactory
from thriftpy2.utils import deserialize, serialize

schema, source, dest = map(Path,sys.argv[1:])
thrift=thriftpy2.load(str(schema),module_name="parquet_thrift")
proto=TCompactProtocolFactory()
raw=source.read_bytes()
assert raw[:4]==raw[-4:]==b"PAR1"
foot=len(raw)-8-int.from_bytes(raw[-8:-4],"little")
meta=deserialize(thrift.FileMetaData(),raw[foot:-8],proto)
first_group=meta.row_groups[0]
before={}
for j,col in enumerate(first_group.columns):
    c=col.meta_data
    start=min(p for p in (c.data_page_offset,c.dictionary_page_offset) if p is not None and p>0)
    if j in (5,10,15):
        before[j]=start
assert len(before)==3
blobs=[]
for rg in meta.row_groups:
    for col in rg.columns:
        c=col.meta_data
        assert col.offset_index_offset is None, "offset index needs internal physical-offset remap"
        assert not col.file_path
        o,n=c.bloom_filter_offset,c.bloom_filter_length
        if o is not None:
            assert max(before.values())<o and n>0 and o+n<=foot
            blobs.append((o,n,c))
blobs.sort(key=lambda v:v[0])
assert len(blobs)==40
for a,b in zip(blobs,blobs[1:]):
    assert a[0]+a[1]<=b[0]
buckets=[[] for _ in range(3)]
tot=[0]*3
for o,n,c in sorted(blobs,key=lambda v:(-v[1],v[0])):
    i=min(range(3),key=lambda j:tot[j])
    buckets[i].append((o,n,c))
    tot[i]+=n
assert min(tot)>65536
events=defaultdict(list)
for j,offset in enumerate(before.values()):
    events[offset]=sorted(buckets[j],key=lambda v:v[0])
events.update((o,None) for o,n,c in blobs)
n_by_offset={o:n for o,n,c in blobs}
out=bytearray()
pos=0
kids=[]
for o,group in sorted(events.items()):
    assert pos<=o
    out+=raw[pos:o]
    pos=o
    if group is None:
        pos+=n_by_offset[o]
        continue
    for orig,n,c in group:
        c.bloom_filter_offset=len(out)
        out+=raw[orig:orig+n]
        kids.append((orig,n,c.bloom_filter_offset))
out+=raw[pos:foot]
assert len(out)==foot
ends=[o+n for o,n,c in blobs]
removed=[0]
for _,n,_ in blobs: removed.append(removed[-1]+n)
moves=[(o,sum(n for _,n,_ in g)) for o,g in sorted(events.items()) if g is not None]
def shift(v):
    if v is None or v<=0:
        return v
    k=bisect.bisect_right(ends,v)
    assert k==len(blobs) or v<blobs[k][0], v
    return v-removed[k]+sum(n for o,n in moves if o<=v)
for rg in meta.row_groups:
    rg.file_offset=shift(rg.file_offset)
    for col in rg.columns:
        col.file_offset=shift(col.file_offset)
        col.column_index_offset=shift(col.column_index_offset)
        m=col.meta_data
        for f in ('data_page_offset','dictionary_page_offset','index_page_offset'):
            setattr(m,f,shift(getattr(m,f)))
new_footer=serialize(meta,proto)
out+=new_footer+len(new_footer).to_bytes(4,"little")+b"PAR1"
for a,n,b in kids:
    assert raw[a:a+n]==out[b:b+n]
dest.write_bytes(out)
print(json.dumps({"source":sha256(raw).hexdigest(),"relocated":sha256(out).hexdigest(),"filter_count":len(blobs),"gap_bytes":tot,"length":len(out)}))
