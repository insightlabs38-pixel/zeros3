import pathlib,sys,hashlib,json,re,urllib.request
rev='a78d5dcae129d6fdd2b464e5ebfd0411d1bfa444';src=pathlib.Path(sys.argv[1]);src.mkdir(exist_ok=True);root=pathlib.Path(__file__).with_name('fixtures');rows=[]
for kind in ('ministore_node','node_header','node_record'):
 name='fsrefs_test_'+kind+'.c';p=src/name
 if not p.exists():p.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/libyal/libfsrefs/{rev}/tests/{name}',timeout=30).read())
 orig=p.read_bytes();s=re.sub(r'/\*.*?\*/','',orig.decode(),flags=re.S)
 for n,size,a in re.findall(r'uint8_t\s+(fsrefs_test_\w+_data\d+)\[\s*(\d+)\s*\]\s*=\s*\{(.*?)\};',s,re.S):
  b=bytes(int(x,16) for x in re.findall(r'0x[0-9a-fA-F]{2}',a));assert len(b)==int(size);q=root/(n+'.bin');q.write_bytes(b);rows.append(dict(file=q.name,source=f'https://github.com/libyal/libfsrefs/blob/{rev}/tests/{name}',sourceSHA=hashlib.sha256(orig).hexdigest(),size=len(b),sha=hashlib.sha256(b).hexdigest()))
p=root/'fsrefs_test_ministore_node_data1.bin';b=bytearray(p.read_bytes());b[130]=1;b[134]=2;q=root/'fsrefs_test_ministore_node_upstream_v3_control.bin';q.write_bytes(b);rows.append(dict(file=q.name,source='Upstream exact test mutation bytes130=1,134=2',size=len(b),sha=hashlib.sha256(b).hexdigest()))
print(json.dumps(rows,separators=(',',':')))
