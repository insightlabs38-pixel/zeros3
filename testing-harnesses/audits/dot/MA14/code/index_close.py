from pathlib import Path
import hashlib,sys

p=Path(sys.argv[1]);chosen_heap=sys.argv[2]=='yes'; unit=p/'MA14'
pin='923d85ad260e35c603cdb0a66255267dc7682605'
heap=('; bounded flat selection is the selected alternative' if chosen_heap else '; bounded flat selection archived separately')
rows=[
 ('partbits','ListPartsPage','Replace full sort with bounded part-number selection','large active uploads', '4096 parts: 33088 to 320 B; -86.9% paired','PATCH_READY','budget lock hold under bursty writes'),
 ('uploadfilter','ListMultipartUploads','Filter by tuple before sort'+heap,'large late pages','late flat: 312616 to 19640 B; -87.4% paired','PATCH_READY','compare metadata size and small pages at representative load'),
 ('uploadgroups','ListMultipartUploads','Copy only emitted prefixes','repeated grouped prefixes','late groups: 702 to 53 allocs; timing inconclusive','PATCH_READY','profile grouped workloads with varying lexical position'),
 ('etag','multipartETag','Reuse exact binary digest and output scratch','many part ETags','10000 parts: 10003 to 1 alloc; -32.0% paired','PATCH_READY','retain exact wire representation and one-part monitoring'),
 ('pagebuf','writeJournalPartPages','Reuse fixed leaf buffer and exact index capacity','opt-in multipart journal file reuse','20000 refs: 5.40 to 2.43 MB/op; -25.1% paired','PATCH_READY','confirm freshly published pages on independent media'),
 ('partxml','handleCompleteMultipartUpload','Decode directly into commit input shape','fully buffered completion XML','32 parts: +3.8% paired (all slower); small allocation gain','NO_BENEFIT','retain for reference; do not stack by default'),
]
with (p/'FINDINGS.tsv').open('a') as f,(p/'PATCH_INDEX.tsv').open('a') as idx:
 for i,(short,sym,what,pre,metric,status,next_) in enumerate(rows,1):
    id=f'MA14-{i:03}'
    rel='alternatives/flat.patch' if chosen_heap and i==2 else f'patches/{short}.patch'
    print(id,pin,sym,what,'LOW','performance',pre,metric,'native affected metadata path','MA14/raw/summary.tsv','high within lane',status,next_,sep='\t',file=f)
    print(id,pin,'MA14/'+rel,hashlib.sha256((unit/rel).read_bytes()).hexdigest(),'isolated; exact format and error semantics','MA14/code/run.sh and integration.sh',status,next_,sep='\t',file=idx)
c=p/'COVERAGE.tsv'; out=[]
for l in c.read_text().splitlines():
 a=l.split('\t')
 if a[0]=='MA14':
    a[7:10]=['REVIEWED','MA14/README.md',pin]
 elif a[0]=='MA15':
    a[1]=pin
    a[3:5]=['27846','29962']
    a[9]=pin
 out.append('\t'.join(a))
c.write_text('\n'.join(out)+'\n')
