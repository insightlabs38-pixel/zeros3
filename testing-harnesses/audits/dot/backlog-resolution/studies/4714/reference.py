"""Compare exact source-point locator and authenticated block synopsis economics."""
import pathlib,sys,json,hashlib,struct,zlib
root=pathlib.Path(sys.argv[1]);s=pathlib.Path('studies/4708/reference.py').read_text();ns={};exec(s[:s.index("out=[]\nfor r in src['rows']:")],ns);sha=lambda b:hashlib.sha256(b).hexdigest();src=json.load(open('studies/4708/out/reference.json'))['rows'];queries=json.load(open('studies/4711/out/reference.json'))['rows']
def v(n):
 b=bytearray()
 while n>=128:b.append(128|(n&127));n>>=7
 b.append(n);return b
def field(b):return v(len(b))+b
out=[]
for r,q in zip(src,queries):
 p=root/r['profile'];blocks=[];latest={};walrows=[];summary=bytearray(b'LDBB1');locator=bytearray(b'LDBK1')
 def add(k,seq,t,value,loc):
  if k not in latest or latest[k][0]<seq:latest[k]=(seq,t,value,loc)
 for t in r['tables']:
  b=(p/f"{t['number']:06}.ldb").read_bytes();assert sha(b)==t['sha']
  for x in t['blocks']:
   at,n=x['offset'],x['bytes'];dc=ns['block'](b,at,n);assert sha(dc)==x['sha'];rs=[(ns['ik'](k),w) for k,w in ns['entries'](dc)];h=sha(b[at:at+n+5]);i=len(blocks);blocks.append((t['number'],at,n+5,h));summary+=v(t['number'])+v(at)+v(n+5)+bytes.fromhex(h)+field(rs[0][0][0])+field(rs[-1][0][0])+v(max(k[1] for k,w in rs))
   for j,((key,seq,typ),value) in enumerate(rs):add(key,seq,typ,value,(0,i,j))
 for w in r['wal']:
  b=(p/f"{w['number']:06}.log").read_bytes();records,_=ns['logs'](b)
  for rec in records:
   for (k,seq,t),value in ns['batch'](rec):
    i=len(walrows);walrows.append((k,seq,t,value));add(k,seq,t,value,(1,i,0))
 # Include key, winner sequence and source/record pointer but not value bytes,
 # hashes, or obsolete rows. Tombstones retained to bind exact visible version.
 prev=b'';locator+=v(len(latest))
 for k,(seq,t,val,loc) in sorted(latest.items()):
  n=0
  while n<min(len(prev),len(k)) and prev[n]==k[n]:n+=1
  locator+=v(n)+field(k[n:])+v(seq)+bytes([t,loc[0]])+v(loc[1])+v(loc[2]);prev=k
 # Decode actual bytes; verify all fields against original independently resolved winners.
 raw=bytes(locator);i=5;count,i=ns['var'](raw,i);decoded={};prev=b''
 for _ in range(count):
  pre,i=ns['var'](raw,i);tail,i=ns['field'](raw,i);assert pre<=len(prev);k=prev[:pre]+tail;seq,i=ns['var'](raw,i);typ,kind=raw[i:i+2];i+=2;j,i=ns['var'](raw,i);m,i=ns['var'](raw,i);assert not decoded or k>prev;decoded[k]=(seq,typ,(kind,j,m));prev=k
 assert i==len(raw) and decoded=={k:(seq,t,loc) for k,(seq,t,value,loc) in latest.items()}
 selected=readBlocks=0;found=0
 for x in q['points']:
  k=bytes.fromhex(x['key']);rec=decoded.get(k);result=None
  if rec:
   seq,t,(kind,j,m)=rec
   if t==1:
    if kind==1:
     key,seq2,t2,value=walrows[j];assert key==k and seq2==seq and t2==t;result=value
    else:
     table,at,n,h=blocks[j]
     with (p/f"{table:06}.ldb").open('rb') as f:f.seek(at);raw=f.read(n)
     assert sha(raw)==h;rs=ns['entries'](ns['block'](raw,0,n-5));key,value=rs[m];assert ns['ik'](key)==(k,seq,t);selected+=n;readBlocks+=1;result=value
  assert (result is not None)==x['found'] and (sha(result) if result is not None else '')==x['sha'];found+=result is not None
 out.append(dict(profile=r['profile'],winnerKeys=len(latest),blocks=len(blocks),queryCount=len(q['points']),found=found,blockSummaryBytes=len(summary),blockSummaryZlib=len(zlib.compress(summary,9)),locatorBytes=len(locator),locatorZlib=len(zlib.compress(locator,9)),locatorAndBlockSummaryZlib=len(zlib.compress(summary+locator,9)),sequencePrunedInput=q['rankBytes'],exactLocatorInput=selected,sequencePrunedBlocks=q['rankBlocks'],exactLocatorBlocks=readBlocks))
print(json.dumps(dict(rows=out),separators=(',',':')))
