from pathlib import Path
import datetime as dt,hashlib,json,struct,tarfile,zstandard,collections
d=Path(__file__).parent
root=Path('/tmp/zs-resume/oci-fixtures')
z=root/'0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst'
m=root/'e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6.json'
desc=json.loads(m.read_bytes())['layers'][0];sha=lambda b:'sha256:'+hashlib.sha256(b).hexdigest()
assert sha(m.read_bytes())=='sha256:'+m.stem
with z.open('rb') as f:
 f.seek(-40,2);off,n,raw,typ,magic=struct.unpack('<4Q8s',f.read(40));assert magic==b'GnUlInUx' and typ==1
 f.seek(off);b=zstandard.ZstdDecompressor().decompress(f.read(n),max_output_size=raw)
assert sha(b)==desc['annotations']['io.containers.zstd-chunked.manifest-checksum']
toc={x['name'].rstrip('/'):x for x in json.loads(b)['entries']}
with tarfile.open(z.with_suffix('.tar')) as f:tar={m.name.rstrip('/'):m for m in f}
assert set(tar)==set(toc)
counts=collections.Counter();diff=[];pax=collections.Counter();omitted=collections.Counter()
for name,a in tar.items():
 t=toc[name];typ={'0':'reg','5':'dir','2':'symlink','1':'hardlink','3':'char','4':'block','6':'fifo'}[a.type.decode()]
 checks={'type':(typ,t['type']),'mode':(a.mode&0o7777,t.get('mode',0)&0o7777),'uid':(a.uid,t.get('uid',0)),'gid':(a.gid,t.get('gid',0)),'size':(a.size,t.get('size',0)),'link':(a.linkname,t.get('linkName','')),'devmajor':(a.devmajor,t.get('devMajor',0)),'devminor':(a.devminor,t.get('devMinor',0))}
 ts=t.get('modtime')
 if ts:
  checks['mtime']=(a.mtime,dt.datetime.fromisoformat(ts.replace('Z','+00:00')).timestamp())
 else:omitted['mtime']+=1
 for k in ('uid','gid','size','mode','linkName','devMajor','devMinor','userName','groupName','xattrs'):
  if k not in t:omitted[k]+=1
 for k,(x,y) in checks.items():
  if x!=y:diff.append((name,k,x,y));counts['different_'+k]+=1
  else:counts['equal_'+k]+=1
 pax.update(a.pax_headers)
 if a.uname and a.uname!=t.get('userName',''):diff.append((name,'uname',a.uname,t.get('userName','')));counts['different_uname']+=1
 if a.gname and a.gname!=t.get('groupName',''):diff.append((name,'gname',a.gname,t.get('groupName','')));counts['different_gname']+=1
result={'paths':len(tar),'counts':dict(counts),'omitted':dict(omitted),'pax':dict(pax),'differences':diff}
(d/'results.json').write_text(json.dumps(result,indent=1,default=str)+'\n')
print('actual metadata fields:',counts);print('omissions',omitted,'pax',pax,'differences',diff[:30])
