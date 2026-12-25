"""Read-only verifier for the isolated experimental portable reference (not a ZeroS3 native format)."""
import gzip,hashlib,json,lzma,struct,sys,tarfile
def sha(data):return hashlib.sha256(data).hexdigest()
def decode(p,row):
 c=row['codec'];decoded=p if c==0 else gzip.decompress(p) if c==1 else lzma.decompress(p,format=lzma.FORMAT_ALONE) if c==2 else None
 assert decoded is not None and len(decoded)==row['raw']
 return decoded
with tarfile.open(sys.argv[1],'r:') as t:
 def read(name):
  m=t.getmember(name);assert m.isfile();f=t.extractfile(m);assert f is not None;return f.read()
 directory=read('ref/directory.json')
 assert sha(directory)==read('ref/directory.sha256').decode()
 d=json.loads(directory);assert d['format']=='ZeroS3-order-reference-v1'
 rows=d['members'];assert len({r['path'] for r in rows})==len(rows)
 stored={}
 for r in rows:
  b=read(r['path']);assert len(b)==r['stored'] and sha(b)==r['sha256'];stored[r['path']]=b
 def only(kind):
  matches=[r for r in rows if r['kind']==kind];assert len(matches)==1;return decode(stored[matches[0]['path']],matches[0])
 header=json.loads(only('header'));recs=only('records')
 assert header['external_records']==0 and len(recs)==40*d['records']==40*header['records']
 records=[(recs[i:i+32].hex(),struct.unpack('>I',recs[i+32:i+36])[0]) for i in range(0,len(recs),40)]
 content={}
 for r in rows:
  if r['kind'] not in ('data','metadata'):continue
  raw=decode(stored[r['path']],r)
  ids=r.get('ord') if r['kind']=='data' else list(range(r['first'],r['first']+r['count']))
  assert len(ids)==r['count'];at=0
  for n in ids:
   assert 0<=n<len(records) and n not in content
   h,size=records[n];chunk=raw[at:at+size];assert len(chunk)==size and sha(chunk)==h;content[n]=chunk;at+=size
  assert at==len(raw)
 assert len(content)==len(records)
 # Reconstruct all catalog file bodies and retained snapshots from the complete experimental tar.
 files={};snaps={};curr=None
 for r in sorted((r for r in rows if r['kind']=='catalog'),key=lambda x:x['first']):
  for line in decode(stored[r['path']],r).splitlines():
   item=json.loads(line);kind=item['t']
   if kind=='file':
    parts=item['parts'];assert len(parts)%2==0
    ids=[]
    for i in range(0,len(parts),2):
     start,count=parts[i:i+2];assert start>=0 and count>0;ids.extend(range(start,start+count))
    body=b''.join(content[j] for j in ids);assert len(body)==item['size']
    h=sha(body);assert h==item.get('sha256',records[ids[0]][0] if ids else sha(b''))
    assert item['n'] not in files;files[item['n']]=h
   elif kind=='snapshot':
    base=item.get('base','');curr=dict(snaps[base]) if base else {};assert item['id'] not in snaps;snaps[item['id']]=curr
   elif kind=='key':assert curr is not None;curr[item['k']]=files[item['f']]
   elif kind=='gone':assert curr is not None;curr.pop(item['k'],None)
   else:raise ValueError('reference snapshot reader unexpected native line kind')
 # Receipt uses canonical key order and original whole body hashes.
 result={k:sha(''.join(key+'\x00'+v+'\n' for key,v in sorted(items.items())).encode()) for k,items in snaps.items()}
 print(json.dumps(result,sort_keys=True))
