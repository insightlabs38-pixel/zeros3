"""GA4GH refget sequence identity and actual UCSC annotation alias binding."""
import gzip,pathlib,hashlib,base64,json,re,sys
root=pathlib.Path(sys.argv[1])
def canonical(p):
 raw=p.read_bytes();data=gzip.decompress(raw) if p.suffix=='.gz' else raw
 lines=data.splitlines()
 headers=[x for x in lines if x.startswith(b'>')]
 if len(headers)>1:raise ValueError('expected one sequence')
 sequence=b''.join(re.sub(rb'[^a-zA-Z]',b'',x) for x in lines if not x.startswith(b'>')).upper()
 assert sequence and all(65<=c<=90 for c in sequence)
 return raw,sequence
def digest(seq):return 'SQ.'+base64.urlsafe_b64encode(hashlib.sha512(seq).digest()[:24]).decode()
def ref(p):
 raw,s=canonical(p)
 return dict(file=p.name,sourceSHA=hashlib.sha256(raw).hexdigest(),length=len(s),md5=hashlib.md5(s).hexdigest(),refget=digest(s),canonicalSHA=hashlib.sha256(s).hexdigest())
assert digest(b'ACGT')=='SQ.aKF498dAxcJAqme6QYQ7EZ07-fiw8Kw2'
sources={p.name:ref(p) for p in root.iterdir() if p.name.endswith(('.fa','.fa.gz','_MT.txt'))}
for x in sources.values():print(json.dumps(dict(kind='source',**x),sort_keys=True))
h=sources['hg38_chrM.fa.gz'];m=sources['mm10_chrM.fa.gz'];old=sources['hg19_chrM.fa.gz']
assert h['refget']==sources['NC_012920.1.fa']['refget']==sources['ensembl_human_MT.txt']['refget']
assert m['refget']==sources['NC_005089.1.fa']['refget']==sources['ensembl_mouse_MT.txt']['refget']
assert len({h['refget'],m['refget'],old['refget']})==3
for assembly,base in [('hg38',h),('mm10',m),('hg19',old)]:
 p=root/(assembly+'_chrM_annotations.json');obj=json.loads(p.read_bytes());rows=obj['ncbiRefSeq'];seq=canonical(root/(assembly+'_chrM.fa.gz'))[1]
 assert obj['genome']==assembly
 bed=[]
 for v in rows:
  assert v['chrom']=='chrM';a,b=v['txStart'],v['txEnd'];assert 0<=a<b<=len(seq)
  bed.append((a,b,v['name'],v['strand']))
 bed.sort()
 wire=b''.join(f'chrM\t{a}\t{b}\t{name}\t0\t{strand}\n'.encode() for a,b,name,strand in bed)
 (root/(assembly+'.bed')).write_bytes(wire)
 ranges=[(0,1),(0,0),(len(seq)-1,len(seq)),(0,len(seq))]+[(a,b) for a,b,_,_ in bed]
 for a,b in ranges:
  selected=[v[2] for v in bed if a<b and v[0]<b and v[1]>a]
  print(json.dumps(dict(kind='region',assembly=assembly,reference=base['refget'],start=a,end=b,overlap=selected,sliceSHA=hashlib.sha256(seq[a:b]).hexdigest()),sort_keys=True))
 print(json.dumps(dict(kind='annotation',assembly=assembly,annotationSHA=hashlib.sha256(p.read_bytes()).hexdigest(),bedSHA=hashlib.sha256(wire).hexdigest(),records=len(bed),reference=base['refget']),sort_keys=True))
