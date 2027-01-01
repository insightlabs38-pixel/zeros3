import pathlib,sys,json,hashlib,struct
root=pathlib.Path(sys.argv[1]);lib=pathlib.Path(sys.argv[2]).read_text();lib=lib[:lib.index('\nA,B=load_file_proxy()')]
lib=lib.replace('def reconcile(a,b,k,cap_fraction=.2):','def reconcile(a,b,k,cap_fraction=.2,header_size=40,expected=None,expected_count=None,flip=None):')
lib=lib.replace('full=40*len(b)+40;target=commit(b);header=40','full=40*len(b)+header_size;target=commit(b) if expected is None else expected;header=header_size;ec=len(b) if expected_count is None else expected_count')
lib=lib.replace('if len(a)==len(b) and commit(a)==target:return dict(exact=True,cells=0,wire=header,full=full)','if len(a)==ec and commit(a)==target:return dict(exact=True,cells=0,wire=header,full=full,got=set(a))')
lib=lib.replace('w=wire(eB.next(),len(b),i)','w=wire(eB.next(),len(b),i)\n  if i==flip:w=w[:-1]+bytes([w[-1]^1])')
lib=lib.replace('if len(got)==len(b) and commit(got)==target:','if len(got)==ec and commit(got)==target:')
lib=lib.replace('return dict(exact=True,cells=len(cells),wire=header+used,full=full)','return dict(exact=True,cells=len(cells),wire=header+used,full=full,got=got)')
ns={};exec(compile(lib,'rateless5181_native','exec'),ns)
manifest=json.loads((root/'receipt.json').read_text());arms=[]
for r in manifest:
 b=(root/r['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha256'];assert hashlib.sha256(b[:-32]).digest()==b[-32:] and b[:6]==b'ZRCI1\n'
 end=b.index(b'\n',6)+1;h=json.loads(b[6:end]);raw=b[end:-32];assert len(raw)==h['count']*40
 assert all(h[k]==r[k] for k in ('id','generation','commitment','count'))
 rows=[raw[i:i+40] for i in range(0,len(raw),40)]
 assert all(a[:32]<v[:32] for a,v in zip(rows,rows[1:]))
 arms.append((set(rows),b[:end],b[-32:],b,r))
for idx in (0,1):
 a=arms[1-idx][0];b,head,tail,full,r=arms[idx]
 results=[]
 for i in range(5):
  key=hashlib.sha256(b'ZeroS3 reference session'+struct.pack('>I',i)).digest()
  v=ns['reconcile'](a,b,key,.25,len(head)+32)
  got=v.pop('got',None)
  if got is not None:
   d=head+b''.join(sorted(got));assert hashlib.sha256(d).digest()==tail and d+tail==full
   v['native_receipt_exact']=True
  results.append(v)
 print(json.dumps(dict(receiver=r['file'],count=len(b),common=len(a&b),diff=len(a^b),full_native=len(full),sha=r['sha256'],results=results)),flush=True)
 key=b'validation'*3
 for label,kw in [('wrong_digest',dict(expected=bytes(32))),('wrong_count',dict(expected_count=len(b)+1)),('corrupt_symbol',dict(flip=0))]:
  v=ns['reconcile'](a,b,key,.25,len(head)+32,**kw)
  assert not v['exact'];print(json.dumps(dict(receiver=r['file'],control=label,refused=True,wire=v['wire'])),flush=True)
