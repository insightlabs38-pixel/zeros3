import pathlib,sys,json,hashlib,struct,zlib,uuid,subprocess,os
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]))['receipts'];tool=base/'zs-gpt3426/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tool}/usr/lib/x86_64-linux-gnu:{tool}/lib/x86_64-linux-gnu')
def sha(b):return hashlib.sha256(b).hexdigest()
def header(buf,sector):
 assert buf[:8]==b'EFI PART';n,crc=struct.unpack_from('<II',buf,12);assert 92<=n<=sector
 d=bytearray(buf[:n]);d[16:20]=bytes(4);assert zlib.crc32(d)==crc
 cur,backup,first,last=struct.unpack_from('<QQQQ',buf,24)
 ent,count,size,check=struct.unpack_from('<QIII',buf,72)
 return dict(current=cur,backup=backup,first=first,last=last,disk_guid=str(uuid.UUID(bytes_le=buf[56:72])),entries=ent,count=count,size=size,crc=check)
def rows(buf,h):
 assert len(buf)==h['count']*h['size'] and zlib.crc32(buf)==h['crc']
 out=[]
 for i in range(h['count']):
  b=buf[i*h['size']:(i+1)*h['size']]
  if not any(b[:16]):continue
  first,last,attr=struct.unpack_from('<QQQ',b,32)
  out.append(dict(index=i+1,type=str(uuid.UUID(bytes_le=b[:16])),uuid=str(uuid.UUID(bytes_le=b[16:32])),start=first,size=last-first+1,attrs=attr,name=b[56:128].decode('utf-16le').split('\0',1)[0]))
 return out
def external(path,sector):
 def run(*args):return subprocess.run([str(tool/'usr/sbin/sfdisk'),'--sector-size',str(sector),*args,str(path)],env=env,capture_output=True,check=True).stdout
 run('--verify');t=json.loads(run('--json'))['partitiontable']
 return dict(sector=t['sectorsize'],id=t['id'].lower(),partitions=[dict(type=x['type'].lower(),uuid=x['uuid'].lower(),start=x['start'],size=x['size'],name=x['name']) for x in t['partitions']])
def produce():
 out=[]
 for p in pins:
  f=base/'zs-gpt3427'/p['file'];assert f.stat().st_size==p['wire_bytes'];assert hashlib.file_digest(f.open('rb'),'sha256').hexdigest()==p['wire_sha']
  sec=p['sector'];size=p['wire_bytes'];last=size//sec-1
  with f.open('rb')as src:
   def read(off,n):src.seek(off);b=src.read(n);assert len(b)==n;return b
   a=header(read(sec,sec),sec);b=header(read(last*sec,sec),sec)
   assert a['current']==b['backup'] and a['backup']==b['current'] and a['disk_guid']==b['disk_guid']
   ar=read(a['entries']*sec,a['count']*a['size']);br=read(b['entries']*sec,b['count']*b['size']);assert ar==br
   r=rows(ar,a);assert r==rows(br,b)
   ranges=[(0,sec),(sec,sec),(a['entries']*sec,len(ar)),(last*sec,sec),(b['entries']*sec,len(br))]
   assert all(off+i<=size for off,i in ranges)
   spans=[dict(offset=off,length=n,sha=sha(read(off,n))) for off,n in ranges]
  ext=external(f,sec);assert ext['id']==a['disk_guid'] and ext['partitions']==[{k:x[k] for k in ('type','uuid','start','size','name')}for x in r]
  out.append(dict(file=p['file'],size=size,sector=sec,source_sha=p['wire_sha'],header=a,backup=b,rows=r,external=ext,ranges=spans))
 return out
if __name__=='__main__':print(json.dumps(produce(),sort_keys=True,separators=(',',':')))
