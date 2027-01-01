"""Verify frozen source snapshots independently; never request mutable live metadata."""
import datetime,gzip,hashlib,json,pathlib
R=pathlib.Path(__file__).resolve().parents[1]
src=json.load(open(R/'studies/4979/out/source.json'))
def sha(x):return hashlib.sha256(x).hexdigest()
def encode(v):return json.dumps(v,sort_keys=True,separators=(',',':')).encode()
events=[]
for p in src['inputs']:
 name=p['project'];path=R/'fixtures/pypi4979'/(name+'.json.gz');b=gzip.decompress(path.read_bytes());assert len(b)==p['bytes'] and sha(b)==p['sha256']
 data=json.loads(b);n=0;unknown=0
 for f in data['files']:
  if not all(k in f for k in ('upload-time','size','hashes')) or not f['hashes'].get('sha256'):
   unknown+=1;continue
  when=datetime.datetime.fromisoformat(f['upload-time'].replace('Z','+00:00'))
  dt=when-datetime.datetime(1970,1,1,tzinfo=datetime.timezone.utc);ts=(dt.days*86400+dt.seconds)*1000000+dt.microseconds
  identity=sha((name+'\0'+f['filename']+'\0'+f['hashes']['sha256']).encode())
  events.append(dict(key=name+('/wheel' if f['filename'].endswith('.whl') else '/source'),t=ts,v=int(f['size']),id=identity,project=name,filename=f['filename'],sha256=f['hashes']['sha256']));n+=1
 assert n==p['events'] and unknown==p['missing']
events.sort(key=lambda x:(x['t'],x['id']))
raw=b''.join(encode(e)+b'\n' for e in events)
assert sha(raw)==src['event_sha256'] and len(events)==src['events']
archive=(R/'fixtures/pypi4979/events.jsonl.gz').read_bytes();assert sha(archive)==src['compressed_sha256'] and gzip.decompress(archive)==raw
# The SQLite base is the exact sorted first 16,000 source identities with
# canonical JSON values; no SQLite version or page-timing dependence here.
vals={e['id']:encode(e).decode() for e in events};assert len(vals)==len(events)
keys=sorted(vals)[:16000]
wire=b''.join(encode(dict(key=k,value=vals[k]))+b'\n' for k in keys)
b=(R/'fixtures/sqlite5003/base.jsonl.gz').read_bytes();assert gzip.decompress(b)==wire
print(json.dumps(dict(pypi_sources=len(src['inputs']),events=len(events),canonical_sha=sha(raw),events_archive_sha=sha(archive),sqlite_base_rows=len(keys),sqlite_base_archive_sha=sha(b),exact=True)))
