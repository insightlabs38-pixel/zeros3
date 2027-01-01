import pathlib,json,hashlib,struct,sys
root=pathlib.Path(sys.argv[1]);lib=pathlib.Path(sys.argv[2]).read_text()
# Reuse the independently tested algorithm definitions, not its prior file fixture.
lib=lib[:lib.index('\nA,an,asize=inv(')]
ns={};exec(compile(lib,'fixed_reconcile5179','exec'),ns)
receipts=json.loads((root/'receipt.json').read_text())
sets=[];meta=[]
for r in receipts:
 b=(root/r['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha256'];assert b[:6]==b'ZRCI1\n' and hashlib.sha256(b[:-32]).digest()==b[-32:]
 end=b.index(b'\n',6)+1;h=json.loads(b[6:end]);assert all(h[k]==r[k] for k in ['id','generation','commitment','count'])
 raw=b[end:-32];assert len(raw)==h['count']*40
 tuples=[raw[i:i+40] for i in range(0,len(raw),40)]
 assert all(int.from_bytes(t[32:],'little')>0 for t in tuples) and all(a[:32]<b[:32] for a,b in zip(tuples,tuples[1:]))
 sets.append(set(tuples));meta.append((b[:end],b[-32:],b));print(json.dumps(dict(source=r['file'],count=len(tuples),receipt_bytes=len(b),receipt_digest=r['sha256'],commitment=r['commitment'],exact=True)))
for idx in (0,1):
 a,b=sets[1-idx],sets[idx];head,tail,raw=meta[idx];full=len(raw);total=len(head)+32;got=None;attempts=[]
 for m in (16,32,128,512,2048,8192,32768):
  if total+ns['S'].size*m+8>=full:break
  p=ns['sketch'](b,m);total+=len(p)+8;got=ns['decode'](a,p,len(b),ns['commitment'](b));attempts.append(dict(cells=m,bytes=len(p),exact=got is not None))
  if got is not None:
   reconstruct=head+b''.join(sorted(got));assert hashlib.sha256(reconstruct).digest()==tail and reconstruct+tail==raw
   break
 if got is None:total+=full
 print(json.dumps(dict(sender=receipts[1-idx]['file'],receiver=receipts[idx]['file'],common=len(a&b),symmetric_diff=len(a^b),native_full_receipt=full,iblt_total=total,recovered_exact=got is not None,attempts=attempts,prefix=ns['prefix'](a,b))))
