#!/usr/bin/env python3
"""Does input batch geometry change real Vortex layout or append locality?"""
import json,os,sys
from pathlib import Path
from hashlib import sha256
import pyarrow as pa
import vortex as vx
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr1094"))
from footer import parse
root=Path(sys.argv[1]);outdir=Path(sys.argv[2]);outdir.mkdir(parents=True,exist_ok=True)
def h(b):return sha256(b).hexdigest()
for arm in ("default","compact"):
 w=vx.io.VortexWriteOptions.default() if arm=="default" else vx.io.VortexWriteOptions.compact()
 for batch in (512,2048,4096,8192):
    prev=None
    for key in ("base","append-tail"):
        truth=vx.open(str(root/f"{key}.vortex")).to_arrow().read_all().combine_chunks()
        batches=truth.to_batches(max_chunksize=batch)
        stream=pa.RecordBatchReader.from_batches(truth.schema,batches)
        dest=outdir/f"{arm}-{batch}-{key}.vortex"
        w.write(stream,str(dest))
        got=vx.open(str(dest)).to_arrow().read_all()
        assert got.equals(truth)
        s=parse(dest);b=dest.read_bytes()
        chunks={h(b[a:z]):z-a for a,z in s["segments"]}
        shared=sum(sz for ident,sz in chunks.items() if prev and ident in prev)
        print(json.dumps(dict(arm=arm,batch=batch,in_batches=len(batches),shape=key,sha=h(b),
               bytes=len(b),segments=len(s["segments"]),shared_whole_registered_bytes=shared)),flush=True)
        prev=chunks
