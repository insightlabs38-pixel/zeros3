import pathlib,sys,hashlib,json,types
s=pathlib.Path(sys.argv[1]).read_text()
code=s.split('const archiveReader = `',1)[1].split('`',1)[0]
ns={'__name__':'reference'};exec(compile(code,'embedded-reader','exec'),ns)
Reader,flatten=ns['Reader'],ns['flatten']
rows=json.loads(pathlib.Path('/tmp/zs-resume/studies/3649/out/producers.json').read_text())
r=next(x for x in rows if not x['external_full'])
wire=pathlib.Path(r['path']).read_bytes();assert hashlib.sha256(wire).hexdigest()==r['wire_sha']
pattern=bytes.fromhex(r['pattern']);record=pattern*(65536//len(pattern));assert len(record)==65536
a=types.SimpleNamespace(head={'features':['volume-repeat']});rd=Reader.__new__(Reader);calls=[]
def data(a0,rec):
    assert a0 is a and rec==7
    calls.append(rec);return record
rd.data=data
row=[31,r['logical']-31,'r',7,137,len(record)]
for at in (31,32,31+65535,31+65536,31+65537,r['logical']//2,r['logical']-4097,r['logical']-1):
    n=min(4097,r['logical']-at);calls.clear()
    parts=list(rd.range(a,row,at,at+n));got=b''.join(b for _,b in parts)
    expected=bytes(record[(137+at-31+i)%len(record)] for i in range(n))
    assert got==expected and len(calls)==1 and parts[0][0]==at
    assert all(x[0]+len(x[1])==y[0] for x,y in zip(parts,parts[1:]))
# The same original row is clipped into two retained fragments around a real interval.
lo=r['logical']//2;hi=lo+4096
out=flatten([(a,row),(a,[lo,hi-lo])])
assert [(x[0],x[1]) for x in out]==[(31,lo),(hi,r['logical'])]
for start,end,arc,original in out:
    at=end-31;n=31;got=b''.join(b for _,b in rd.range(arc,original,at,end))
    assert got==bytes(record[(137+at-31+i)%len(record)] for i in range(n))
# Explicit feature, phase and record-length validation.
for bad in ([31,4096,'r',7,len(record),len(record)],[31,4096,'r',7,0,len(record)-1]):
    try:list(rd.range(a,bad,31,4096))
    except ValueError:pass
    else:raise AssertionError('invalid repeat row accepted')
a.head['features']=[]
try:list(rd.range(a,row,31,4096))
except ValueError:pass
else:raise AssertionError('missing feature')
print(json.dumps(dict(logical=r['logical'],record_sha256=hashlib.sha256(record).hexdigest(),selected=8,clipped=2,refused=3),sort_keys=True))
