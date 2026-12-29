import pathlib,sys,subprocess,hashlib,json,os
base=pathlib.Path(sys.argv[1]);qdir=base/'zs-qemu3364';out=base/'zs-qemu-images3364';out.mkdir(exist_ok=True);rawsrc=base/'zs-vhd3360/ext2.raw';go=base/'zs-dot.xdz0Ui/toolchain/go/bin/go';raw=rawsrc.read_bytes();gb=go.read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(raw)=='a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80'
M=1<<20;size=64*M;assert len(gb)<28*M;source=out/'guest.raw'
with source.open('wb')as f:f.truncate(size);f.seek(0);f.write(raw);f.seek(16*M);f.write(gb);f.seek(52*M);f.write(raw)
def filehash(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(M),b''):h.update(b)
 return h.hexdigest()
source_sha=filehash(source);env=dict(os.environ,LD_LIBRARY_PATH=str(qdir/'root/usr/lib/x86_64-linux-gnu')+':'+str(qdir/'root/lib/x86_64-linux-gnu'));exe=qdir/'root/usr/bin/qemu-img'
def run(*args):return subprocess.check_output([str(exe),*map(str,args)],env=env,stderr=subprocess.PIPE)
version=run('--version').decode().splitlines()[0];variants=[('vhd-dynamic','vpc','subformat=dynamic,force_size=on'),('vhd-fixed','vpc','subformat=fixed,force_size=on'),('vhdx-dynamic-1m','vhdx','subformat=dynamic,block_size=1M'),('vhdx-dynamic-8m','vhdx','subformat=dynamic,block_size=8M'),('vhdx-fixed-2m','vhdx','subformat=fixed,block_size=2M'),('vdi-dynamic','vdi','static=off'),('vdi-fixed','vdi','static=on')]
res=[]
for name,fmt,opt in variants:
 p=out/(name+'.img')
 if p.exists():p.unlink()
 run('convert','-f','raw','-O',fmt,'-o',opt,source,p);info=json.loads(run('info','--output=json','-f',fmt,p));assert info['virtual-size']==size
 restored=out/'verify.raw'
 if restored.exists():restored.unlink()
 run('convert','-f',fmt,'-O','raw',p,restored);assert filehash(restored)==source_sha and restored.stat().st_size==size;restored.unlink()
 res.append(dict(name=name,file=p.name,format=fmt,options=opt,wire_sha=filehash(p),wire_bytes=p.stat().st_size,allocated=p.stat().st_blocks*512,logical_sha=source_sha,virtual=size,qemu_info=info,exact=True))
p=out/'vhdx-undefined.img'
if p.exists():p.unlink()
run('create','-f','vhdx','-o','subformat=dynamic,block_size=1M,block_state_zero=off',p,'64M');restored=out/'verify.raw';run('convert','-f','vhdx','-O','raw',p,restored);zero=hashlib.sha256(bytes(M));h=hashlib.sha256()
for _ in range(64):h.update(bytes(M))
assert filehash(restored)==h.hexdigest();restored.unlink();res.append(dict(name='vhdx-undefined',file=p.name,format='vhdx',options='subformat=dynamic,block_size=1M,block_state_zero=off',wire_sha=filehash(p),wire_bytes=p.stat().st_size,allocated=p.stat().st_blocks*512,logical_sha=h.hexdigest(),virtual=size,undefined_zero_policy=True,qemu_info=json.loads(run('info','--output=json','-f','vhdx',p)),exact=True))
print(json.dumps(dict(version=version,source_sha=source_sha,source_size=size,source_allocated=source.stat().st_blocks*512,source_raw_sha=sha(raw),go_sha=sha(gb),go_bytes=len(gb),source_offsets=[0,16*M,52*M],receipts=res),indent=2))
