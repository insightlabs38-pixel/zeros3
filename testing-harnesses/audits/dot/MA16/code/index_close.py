from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);unit=p/'MA16'
pin='923d85ad260e35c603cdb0a66255267dc7682605'
rows=[
 ('patches/batchcopies.patch','planPackBatches','Copy each final owned batch only after cuts','many candidate records','24000 rows: 3.47 to 1.27 MB/op; -63.4%','PATCH_READY','retain independent batch ownership and tail rule'),
 ('alternatives/indexfit.patch','packBuilder.Finish','Write bounded pack index with streaming CRC','large pack index','20000 records: 1.04 MB to about 14 KB; byte-identical','PATCH_READY','retain append order, index size, SHA, checksum and fsync'),
 ('patches/localitymaps.patch','Store.compactLive','Discard unused hex-map materialization after an observed scan','offline locality dry run','768 roots: 101 KB/op saved; elapsed inconclusive','PATCH_READY','retain the exact observer stream'),
 ('patches/rankpermutation.patch','localityOrder','Use in-place exact rank permutation','large unique digest candidates','40000 with tail: -28.6% paired; same allocations','PATCH_READY','retain stable digest tail and duplicate fallback'),
 ('patches/windowlogical.patch','stageRecordsParallel','Retain logical size rather than unrelated uncompressed slice','compressed prepared records','less retained heap at the first prepared window; preserve pause accounting','PATCH_READY','recheck compressed and raw lifetimes under actual store pressure'),
 ('patches/windowreuse.patch','stageRecordsParallel','Alternate two cleared owned staging windows','large raw staging runs','4096 raw records: 1.37 to 1.05 MB/op; elapsed noisy','PATCH_READY','maintain producer joins and early abort exactness'),
]
with (p/'FINDINGS.tsv').open('a') as f,(p/'PATCH_INDEX.tsv').open('a') as idx:
 for i,(rel,sym,what,pre,metric,status,next_) in enumerate(rows,1):
    id=f'MA16-{i:03}'
    print(id,pin,sym,what,'LOW','performance',pre,metric,'native affected staging paths','MA16/raw/complete-summary.tsv','high within lane',status,next_,sep='\t',file=f)
    print(id,pin,'MA16/'+rel,hashlib.sha256((unit/rel).read_bytes()).hexdigest(),'isolated; identical pack bytes and publish gates','MA16/code/run.sh and integration.sh',status,next_,sep='\t',file=idx)
c=p/'COVERAGE.tsv'; v=[]
for l in c.read_text().splitlines():
 a=l.split('\t')
 if a[0]=='MA16': a[7:10]=['REVIEWED','MA16/README.md',pin]
 elif a[0]=='MA17':
    a[1]=pin
    a[3:5]=['32118','34160']
    a[9]=pin
 v.append('\t'.join(a))
c.write_text('\n'.join(v)+'\n')
