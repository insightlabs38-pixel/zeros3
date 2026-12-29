import pathlib,sys,hashlib,struct,subprocess,os,tempfile,shutil,re,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-vmdk3381';q=base/'zs-qemu3364/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{q}/usr/lib/x86_64-linux-gnu:{q}/lib/x86_64-linux-gnu')
def run(exe,*a,cwd):return subprocess.check_output([str(q/'usr/bin'/exe),*map(str,a)],cwd=cwd,env=env)
def sha(b):return hashlib.sha256(b).hexdigest()
source=(base/'zs-vmdk3374/ext2.vmdk').read_bytes();parent=(base/'zs-vhd3360/ext2.raw').read_bytes()
assert sha(source)=='578b5f75af790030113a92c4227c6e53dad53a17e65cb491781dc75b3cef31f8'
def generate(folder):
 folder.mkdir(exist_ok=True)
 p=folder/'base.vmdk';p.write_bytes(source);child=folder/'child.vmdk'
 if child.exists():child.unlink()
 run('qemu-img','create','-f','vmdk','-F','vmdk','-b','base.vmdk','-o','subformat=monolithicSparse,zeroed_grain=on','child.vmdk',cwd=folder)
 run('qemu-io','-f','vmdk','-c','write -P 0x35 128k 4k','-c','write -z 0 64k','child.vmdk',cwd=folder)
 b=bytearray(child.read_bytes());ds,dn=struct.unpack_from('<QQ',b,28);at=ds*512;desc=b[at:at+dn*512].split(b'\0')[0];desc,n=re.subn(rb'(?m)^CID=[0-9a-fA-F]{1,8}$',b'CID=0a1b2c3d',desc);assert n==1
 b[at:at+dn*512]=desc.ljust(dn*512,b'\0');child.write_bytes(b)
 assert p.read_bytes()==source
 return bytes(b)
b=generate(d)
with tempfile.TemporaryDirectory(dir=d) as t:assert b==generate(pathlib.Path(t))
def descriptor(b):
 ds,dn=struct.unpack_from('<QQ',b,28);return b[ds*512:(ds+dn)*512].split(b'\0')[0]
pdesc=descriptor(source);cdesc=descriptor(b)
def cid(desc,k):return int(re.search(rb'(?m)^'+k+rb'=([0-9a-fA-F]{1,8})$',desc).group(1),16)
assert cid(pdesc,b'CID')==cid(cdesc,b'parentCID')
ver,flags,cap,g,ds,dn,nt,rgd,gd,over,dirty,nl,comp=struct.unpack_from('<IIQQQQIQQQB4sH',b,4)
assert ver==2 and flags==7 and cap*512==len(parent) and not dirty and not comp and b'parentFileNameHint="base.vmdk"' in cdesc
ng=(cap+g-1)//g;nd=(ng+nt-1)//nt;out=bytearray();counts={'inherit':0,'zero':0,'data':0}
for i in range(nd):
 a=struct.unpack_from('<I',b,gd*512+i*4)[0];r=struct.unpack_from('<I',b,rgd*512+i*4)[0]
 t=b[a*512:a*512+nt*4];assert t==b[r*512:r*512+nt*4]
 for j,x in enumerate(struct.unpack(f'<{nt}I',t)):
  k=i*nt+j
  if k>=ng:assert x==0;continue
  at=k*g*512;n=min(g*512,len(parent)-at)
  if x==0:out.extend(parent[at:at+n]);counts['inherit']+=n
  elif x==1:out.extend(bytes(n));counts['zero']+=n
  else:assert x>=over and x*512+n<=len(b);out.extend(b[x*512:x*512+n]);counts['data']+=n
expected=bytearray(parent);expected[:65536]=bytes(65536);expected[131072:135168]=bytes([0x35])*4096
assert out==expected
with tempfile.TemporaryDirectory(dir=d)as t:
 raw=pathlib.Path(t)/'raw';run('qemu-img','convert','-m','1','-f','vmdk','-O','raw','child.vmdk',raw,cwd=d)
 assert raw.read_bytes()==out
print(json.dumps(dict(parent_wire_sha=sha(source),parent_guest_sha=sha(parent),child_wire_sha=sha(b),child_guest_sha=sha(out),parent_cid=f'{cid(pdesc,b"CID"):08x}',child_parent_cid=f'{cid(cdesc,b"parentCID"):08x}',child_bytes=len(b),counts=counts,replay='two independently generated children exactly equal after CID normalization',physical_parent_unmodified=True),indent=2))
