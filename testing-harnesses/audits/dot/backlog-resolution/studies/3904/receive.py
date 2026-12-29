import pathlib,sys,json,hashlib,struct,zlib,uuid,subprocess,os
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));tool=base/'zs-gpt3426/root'
directory=pathlib.Path(sys.argv[3])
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
import tempfile
out=[]
for i,p in enumerate(pins):
 data=[]
 for j,r in enumerate(p['ranges']):
  v=(directory/f'{i}-{j}.bin').read_bytes();assert len(v)==r['length'] and sha(v)==r['sha'];data.append(v)
 assert data[0][510:512]==b'\x55\xaa'
 a=header(data[1],p['sector']);b=header(data[3],p['sector']);assert a==p['header'] and b==p['backup']
 assert data[2]==data[4] and rows(data[2],a)==p['rows'] and rows(data[4],b)==p['rows']
 # This sparse file is metadata-only; partition payload holes are explicitly
 # unverified. External sfdisk table result is a separate compatibility control.
 with tempfile.TemporaryDirectory() as t:
  f=pathlib.Path(t)/'metadata-only.img'
  with f.open('wb')as w:
   w.truncate(p['size'])
   for r,v in zip(p['ranges'],data):w.seek(r['offset']);w.write(v)
  x=external(f,p['sector']);assert x==p['external']
 out.append(dict(sector=p['sector'],selected=sum(map(len,data)),rows=p['rows'],external=x))
print(json.dumps(out,sort_keys=True,separators=(',',':')))
