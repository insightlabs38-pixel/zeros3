"""Exact upstream libfsrefs block-unit fixtures, not complete volume images."""
import pathlib,sys,hashlib,json,re,urllib.request
rev='a78d5dcae129d6fdd2b464e5ebfd0411d1bfa444';root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);fs=pathlib.Path(__file__).with_name('fixtures');fs.mkdir(exist_ok=True);rows=[]
for kind in ('volume_header','superblock','checkpoint','metadata_block_header','block_reference','data_run'):
 name='fsrefs_test_'+kind+'.c';p=root/name;url=f'https://raw.githubusercontent.com/libyal/libfsrefs/{rev}/tests/{name}'
 if not p.exists():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
 src=p.read_bytes();arrays=[]
 for n,size,a in re.findall(r'uint8_t\s+(fsrefs_test_\w+_data\d+)\[\s*(\d+)\s*\]\s*=\s*\{(.*?)\};',src.decode(),re.S):
  b=bytes(int(x,16) for x in re.findall(r'0x[0-9a-fA-F]{2}',a));assert len(b)==int(size);q=fs/(n+'.bin');q.write_bytes(b);arrays.append(dict(file=q.name,size=len(b),sha=hashlib.sha256(b).hexdigest()))
 assert arrays;rows.append(dict(kind=kind,url=url,revision=rev,sourceSHA=hashlib.sha256(src).hexdigest(),arrays=arrays))
print(json.dumps(dict(rows=rows),separators=(',',':')))
