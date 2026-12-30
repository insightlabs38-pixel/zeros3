import pathlib,sys,gzip,hashlib,json
root=pathlib.Path(sys.argv[1]);rows=json.loads(pathlib.Path('studies/4196/out/result.json').read_text())
def tokens(f,full=False):
 p=(root/f['name']).read_bytes();assert hashlib.sha256(p).hexdigest()==f['wireSHA'];raw=gzip.decompress(p)
 lines=raw.splitlines(keepends=True);out=[];i=0
 while i<len(lines):
  h=lines[i].rstrip(b'\r\n');i+=1;out.append(h[1:] if full else h[1:].split(None,1)[0]);n=0
  while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
  i+=1;m=0;ql=0
  while m<n or ql==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;ql+=1
  assert m==n
 return out
a,b=[next(q for q in rows if q['name']==n) for n in ('Ecoli_10K_methylated_R1.fastq.gz','Ecoli_10K_methylated_R2.fastq.gz')]
x,y=tokens(a),tokens(b);u,v=tokens(a,True),tokens(b,True);assert len(x)==len(y)==len(u)==len(v)==10000
print(json.dumps(dict(a=a['name'],b=b['name'],exactDeclaredFirstTokenOrdinalAlignment=sum(u==v for u,v in zip(x,y)),exactFullHeaderOrdinalAlignment=sum(i==j for i,j in zip(u,v)),fullHeaderSequenceSHA=hashlib.sha256(b"\0".join(u)).hexdigest(),otherFullHeaderSequenceSHA=hashlib.sha256(b"\0".join(v)).hexdigest(),count=len(x),tokenSequenceSHA=hashlib.sha256(b'\0'.join(x)).hexdigest(),otherSequenceSHA=hashlib.sha256(b'\0'.join(y)).hexdigest()),indent=2))
