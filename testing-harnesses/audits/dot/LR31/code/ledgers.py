import hashlib,subprocess,sys
from pathlib import Path
out,repo,ref=sys.argv[1:]
out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def existing(f):
    data=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return data if data.endswith(b'\n') else data+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
common='request-local authority piece sequence and in-memory prototype'
add('FINDINGS.tsv',[
 ('LR31-001',pin,'pieceSeq.ReadAt;authCtx.prefetchPieces','Bounded stride-8 exact piece checkpoints; unrolled construction','LOW','resource','immutable positive authenticated piece lengths','8192 offsets: 65536 to 8184 exact bytes; native fresh cached 4 KiB declines from 65885 to 8541 B/op; cold CPU-cache workload separately reported',common,'LR31/README.md','high isolated counters and scoped correctness','PATCH_READY','Use exact base and evaluate actual development endpoint retargeting before adoption'),
 ('LR31-002',pin,'pieceSeq.locate','Relative uint32 block table with verified length-walk fallback','LOW','resource','block-relative prefix fits; overflow drops lower table','46.9% less offset payload at 65536 pieces, but higher build cost; large above 4 GiB remains exact',common,'LR31/raw/probe-summary.csv','high scoped; not a default','PROTOTYPE','Alternative to sparse checkpoints only if the latency/pressure economics demand it'),
 ('LR31-003',pin,'pieceSeq.locate','Verified affine top-level model can skip exact binary search only inside its bracket','LOW','performance','validated monotone cumulative offsets','49.34% and 28.45% bracket hits on 8192 nginx/zstd; 0.53% phased control; construction overhead remains',common,'LR31/raw/probe-oracle.tsv','high controlled exactness; scope-limited timing','NO_BENEFIT','Do not add the model to routine construction without measured workload reuse'),
 ('LR31-004',pin,'authCtx.prefetchPieces','Skip an out-of-object prefetch before scheduling','LOW','performance','off equals object size and length is positive','stock read-ahead queues one last CAS piece with no overlap; compact variant queues none; unchanged real in-range windows',common,'LR31/raw/prefetch-ablation.txt','high in controlled native placement; endpoint frequency unknown','PATCH_READY','Guard is conservative and only skips zero-overlap case; do not claim client-visible effect'),
])
rows=[]
for label,mode,st in [('LR31-001','sample8fast','PATCH_READY'),('LR31-001','sample8','PROTOTYPE'),('LR31-002','relative','PROTOTYPE')]:
    loc=f'LR31/patches/{mode}.patch'
    rows.append((label,pin,loc,hashlib.sha256((out/loc).read_bytes()).hexdigest(),'pieceSeq plus prefetchPieces; apply atop MA44 complete patch','LR31/REPRODUCE.md',st,'Rerun at current qualified development head; inspect CPU-cache pressure and signed latency'))
add('PATCH_INDEX.tsv',rows)
add('RESEARCH_INDEX.tsv',[
 ('LR31','LR31/SOURCES.md','Four complete verified publisher/author exports, 82 pages','Exact sampled/local prefix search, relative uint32, and verified optional affine model','Actual CDC distributions, 8.88 GB logical scale, native cached reader and scratch CAS prefetch','Sampled memory win and bounded replay proof; construction, pressure, and model limits explicitly priced'),
])
idea='''
### LR31-IDEA-01: Separate routing from data cache footprint on very large pin lists

Checkpoint walks index the already retained 40-byte authPiece records, reducing side bytes by nearly 7 bytes/piece but touching larger primary cache lines. Test a narrow isolated routing index only if real requests show cold random lookups at high counts or many objects per worker; follow the recorded CPU-pressure lane. Distinguish a per-request lookup table from a globally cached authenticated record, and never spend an unbounded amount of time fitting a predictor. Confidence: measured index bytes and isolated timing; actual deployment shape remains unknown.
'''
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+idea.encode())
