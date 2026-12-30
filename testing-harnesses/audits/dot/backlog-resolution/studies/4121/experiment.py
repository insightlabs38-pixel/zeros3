import pathlib,sys,json,hashlib,random,collections,importlib.util
import pysam
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');f=importlib.util.module_from_spec(spec);spec.loader.exec_module(f)
def sha(b):return hashlib.sha256(b).hexdigest()
def model(recs):
 out=[];off=0;names=set()
 for header,body,runs in recs:
  words=header[1:].split()
  if not words or words[0] in names or not body or not runs:raise ValueError('name/empty record')
  if any(c<33 or c>126 for c in body):raise ValueError('non-graphic body byte')
  name=words[0];names.add(name);off+=len(header)
  width,eol,count=runs[0];ending=bytes.fromhex(eol)
  if ending not in (b"\n",b"\r\n",b""):raise ValueError("unqualified line ending")
  if width<=0 or count<=0 or not ending and (count!=1 or len(runs)!=1):raise ValueError('first geometry')
  row=(name,len(body),off,width,width+(len(ending) if ending else 1));out.append(row)
  for j,(n,e,c) in enumerate(runs):
   end=bytes.fromhex(e);final=j==len(runs)-1
   if n<=0 or c<=0:raise ValueError('empty line')
   if n!=width or end!=ending:
    if not final or c!=1 or n>width or end not in (ending,b''):raise ValueError('nonuniform')
   off+=(n+len(end))*c
 return b''.join(b'\t'.join([r[0],*(str(n).encode()for n in r[1:])])+b'\n'for r in out)
def verify(path,raw,expected,rng):
 result={}
 recs=f.parse(raw);body={h[1:].split()[0].decode():v for h,v,_ in recs if h[1:].split()}
 # The generated standard index is an independent producer, not our model.
 pysam.faidx(str(path));actual=pathlib.Path(str(path)+'.fai').read_bytes()
 assert actual==expected,(str(path),actual,expected)
 n=0
 with pysam.FastaFile(str(path))as rd:
  for name in rd.references:
   v=body[name];assert rd.get_reference_length(name)==len(v)
   for size in (1,7,4096,65536):
    length=min(size,len(v))
    for off in (0,len(v)-length,rng.randrange(len(v)-length+1)):
     got=rd.fetch(name,off,off+length).encode();assert got==v[off:off+length];n+=1
 return {'sha':sha(raw),'faiSHA':sha(actual),'faiBytes':len(actual),'records':len(recs),'queries':n}
def main(root):
 root=pathlib.Path(root);rng=random.Random(4121);results=[]
 for kind in ('unmasked','masked'):
  d=root/kind;x=json.loads((root/(kind+'.json')).read_text())
  for q in x['sources']:
   path=d/q['raw']['path'];raw=path.read_bytes();assert sha(raw)==q['raw']['sha']
   result=verify(path,raw,model(f.parse(raw)),rng);result['source']=kind+'/'+q['raw']['path'];results.append(result)
 controls={
 'lf':b'>one some text\nACGT\nAC\n>two\nNN\n',
 'crlf':b'> spaced name\r\nACGT\r\nAC\r\n>two\r\nNN\r\n',
 'unterminated':b'>one\nACGT\nACGT',
 'varying-middle':b'>one\nACGT\nAC\nACGT\n',
 'duplicate':b'>one\nACGT\n>one other\nAC\n',
 'blank':b'>one\nACGT\n\nAC\n',
 'mixed-ending':b'>one\nACGT\r\nACGT\n',
 'empty-record':b'>empty\n>one\nACGT\n',
 'cr-only':b'>one\rACGT\rAC\r',
 'mixed-internal':b'>one\nACGT\r\nACGT\nACGT\r\n',
 'single-unterminated':b'>one\nACGT',
 'single-unterminated-crlf':b'>one\r\nACGT',
 'sequence-space':b'>one\nAC GT\n',
 'sequence-tab':b'>one\nAC\tGT\n',
 }
 reports=[]
 for name,raw in controls.items():
  path=root/(name+'.fa');path.write_bytes(raw);recs=f.parse(raw)
  try:expected=model(recs);eligible=True;reason=''
  except ValueError as e:eligible=False;reason=str(e);expected=None
  try:pysam.faidx(str(path));external=True;actual=pathlib.Path(str(path)+'.fai').read_bytes()
  except Exception as e:external=False;actual=b''
  if eligible and external:assert expected==actual,(name,expected,actual)
  if eligible and not external:reports.append({'name':name,'external':external,'modelEligible':eligible,'why':'external rejected provisional model'});continue
  exact=None;ignored=0
  if external:
   by={}
   for h,v,_ in recs:
    key=h[1:].split()[0].decode()
    if key not in by:by[key]=v
   try:
    exact=True
    with pysam.FastaFile(str(path))as rd:
     ignored=len(recs)-len(rd.references)
     for n in rd.references:
      v=by[n]
      for i in range(len(v)):
       if rd.fetch(n,i,i+1).encode()!=v[i:i+1]:exact=False
   except Exception:exact=False
   if eligible:assert exact,(name,'standard selection')
  reports.append({'name':name,'external':external,'modelEligible':eligible,'why':reason,'actualFAI':actual.decode(),'firstNamedByteRangesExact':exact,'omittedRecordCount':ignored})
 return {'pysam':pysam.__version__,'actualFiles':len(results),'actualRecords':sum(r['records']for r in results),'actualQueries':sum(r['queries']for r in results),'indexBytes':sum(r['faiBytes']for r in results),'results':results,'controls':reports}
if __name__=='__main__':print(json.dumps(main(sys.argv[1]),sort_keys=True,separators=(',',':')))
