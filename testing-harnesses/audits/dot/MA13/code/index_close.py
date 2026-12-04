"""Update the existing campaign indexes using the measured MA13 scope."""
from pathlib import Path
import hashlib, sys

p=Path(sys.argv[1]); u=p/'MA13'
old="133703d6d8a8d7c6c6eccf4218b88877ae15ab36"
new="923d85ad260e35c603cdb0a66255267dc7682605"
findings=[
 ("isMultipartChecksum","Validate canonical count and use bounded base64 scratch","real composite checksum values","SHA256 -42.0% paired; 51 B and 2 allocs to 0","native composite parser","PATCH_READY","retain text fallback including CR/LF"),
 ("encodeContinuationToken;decodeContinuationToken","Use short stack scratch and copy only the cursor","short opaque continuation tokens","95 B key: decode -23.1%, 224 to 96 B, 2 to 1 alloc","native token parser","PATCH_READY","retain unchanged long fallback and V2 pagination"),
 ("ServeHTTP;parseListObjectsV2Values","Reuse post-auth semantic query values","signed ListObjectsV2","minimal -5.6% and 2 fewer allocs; rich 11 fewer allocs","full signed in-process listing","PATCH_READY","recheck with large populated pages"),
 ("handleDeleteObjects","Allocate adjacent eligible root requests","native multi-delete planning, mixed current and explicit versions","1000/mixed 25081 to 24416 allocs; time inconclusive","native mutation handler against absent keys","PROMISING_NEEDS_VALIDATION","profile actual large deletes; preserve fsync barrier"),
 ("verifiedBodyCache.putLocked","Avoid sorting for a unique unpriced victim, refuse when all pinned","opt-in immutable verified cache, count or byte pressure","full -91.4%, 18498 to 51 B; all pinned -74.9%, 18432 B to 0","native cache policy, synthetic data","PROMISING_NEEDS_VALIDATION","measure priced/multi-victim and realistic opt-in service pressure"),
]
paths=['patches/composite.patch','alternatives/cursor-short.patch','patches/listparse.patch','patches/delete.patch','alternatives/verified-pinned.patch']
with (p/'FINDINGS.tsv').open('a') as f, (p/'PATCH_INDEX.tsv').open('a') as idx:
    for i,(sym,what,pre,measure,scope,status,next_) in enumerate(findings,1):
        id=f"MA13-{i:03}"
        print(id,old,sym,what,"LOW","performance",pre,measure,scope,"MA13/raw/with-followup.tsv","high within lane",status,next_,sep='\t',file=f)
        rel=paths[i-1]
        print(id,old,"MA13/"+rel,hashlib.sha256((u/rel).read_bytes()).hexdigest(),"isolated; no format or signature contract change","MA13/code/run.sh and selected.sh",status,next_,sep='\t',file=idx)
c=p/'COVERAGE.tsv'; rows=[]
for line in c.read_text().splitlines():
    a=line.split('\t')
    if a[0] in [f'MA{i}' for i in range(1,15)]:
        a[9]=new
    if a[0]=='MA13':
        a[7:9]=['REVIEWED','MA13/README.md']
    elif a[0]=='MA14':
        a[1]=new
        a[3:5]=['25882','27845']
    rows.append('\t'.join(a))
c.write_text('\n'.join(rows)+'\n')
