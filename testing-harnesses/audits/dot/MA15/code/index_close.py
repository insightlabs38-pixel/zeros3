from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);unit=p/'MA15'
pin='923d85ad260e35c603cdb0a66255267dc7682605'
rows=[
 ('digestgrowth','digestTable.put;digestTable.add','Grow only once an insertion is confirmed new','half-full boundary with duplicate refs','duplicate micro case 512 KiB growth to 0','PROMISING_NEEDS_VALIDATION','measure realistic mix of new entries and threshold hits'),
 ('naturalorder','Store.checkChunksParallel','Skip the natural-order index for shallow validation','loose native metadata checks','8192 files about 32 KiB/op saved; wall inconclusive','PATCH_READY','retain physical ordering when deep'),
 ('drypaths','Store.gcOffline','Do not retain removal paths when reporting dry run','many harmless unreachable files','12000 orphans: 0.90 MB/op saved; wall inconclusive','PATCH_READY','preserve offline apply ordering and safety guard'),
 ('partrefs','Store.reachabilityScanOpts','Fold validated part digests once and retain observer isolation','in-progress multipart roots','32768 refs no observer: -64.6% wall and 7.00 to 2.11 MB/op','PATCH_READY','test actual long-running multi-upload stores'),
 ('subjects','Store.reachabilityScanOpts;reachStep.subject','Create report labels only for actual issues','healthy current and historical roots','768 current roots: 12164 to 10377 allocs/op; wall noisy','PATCH_READY','preserve issue text and enumeration order'),
 ('verifyhealthy','Store.verifyWholeObjects','Delay bad bitmap and labels on healthy verification','full object pass after healthy chunk checks','512 roots: 108968 to 76145 B/op; wall noisy','PATCH_READY','retain every chunk reread and whole object proof'),
 ('directroots','Store.reachCurrentSteps;Store.reachabilityScanOpts','Build reach steps directly from the captured offline view','bounded, unobserved current root enumeration','1536-root native stats -17.6% vs label optimization; 158 KB saved','PROMISING_NEEDS_VALIDATION','measure large stores and explicitly observe capacity fallback'),
]
with (p/'FINDINGS.tsv').open('a') as f,(p/'PATCH_INDEX.tsv').open('a') as idx:
 for i,(short,sym,what,pre,metric,status,next_) in enumerate(rows,1):
    id=f'MA15-{i:03}'
    rel=f'patches/{short}.patch'
    print(id,pin,sym,what,'LOW','performance',pre,metric,'native affected path','MA15/raw/complete-summary.tsv','high within lane',status,next_,sep='\t',file=f)
    print(id,pin,'MA15/'+rel,hashlib.sha256((unit/rel).read_bytes()).hexdigest(),'isolated; no liveness, error or verification contract change','MA15/code/run.sh and integration.sh',status,next_,sep='\t',file=idx)
c=p/'COVERAGE.tsv'; lines=[]
for l in c.read_text().splitlines():
 a=l.split('\t')
 if a[0]=='MA15':
    a[7:10]=['REVIEWED','MA15/README.md',pin]
 elif a[0]=='MA16':
    a[1]=pin
    a[3:5]=['29963','32117']
    a[9]=pin
 lines.append('\t'.join(a))
c.write_text('\n'.join(lines)+'\n')
