"""Actual Go compiler test corpus for legacy BCJ filters; no synthetic opcodes."""
import hashlib,json,os,pathlib,re,subprocess,sys,tempfile
base=pathlib.Path(sys.argv[1]);go=base/'zs-dot.xdz0Ui/toolchain/go/bin/go';root=go.parent.parent
from inverse import stream
rows=[]
with tempfile.TemporaryDirectory(prefix='zs-bcj-3699-',dir=base) as td:
 d=pathlib.Path(td)
 for arch,flt,align in [('arm','arm',4),('ppc64','powerpc',4)]:
  out=[];manifest=[]
  # Compile real, standalone Go compiler tests. Preserve accepted order and
  # independent payload hashes; no runtime or compiler cache needed.
  for p in sorted((root/'test').glob('*.go')):
   raw=p.read_bytes()
   if len(raw)>100000 or b'import ' in raw or not re.search(rb'(?m)^package main\s*$',raw):continue
   if b'// errorcheck' in raw or b'// skip' in raw:continue
   dst=d/'obj.o'
   env=dict(os.environ,GOOS='linux',GOARCH=arch,GOTOOLCHAIN='local',GOPROXY='off',GOROOT=str(root),GOARM='7')
   r=subprocess.run([str(go),'tool','compile','-trimpath',str(root)+'=>GOROOT','-p','main','-o',str(dst),str(p)],env=env,capture_output=True)
   if r.returncode:continue
   b=dst.read_bytes()
   if len(b)<1024:continue
   # Align each object boundary explicitly. We do not claim this is a linked ELF.
   out.append(b+b'\0'*((-len(b))%align))
   manifest.append(dict(file=p.name,source_sha=hashlib.sha256(raw).hexdigest(),object_sha=hashlib.sha256(b).hexdigest(),size=len(b)))
   if len(manifest)>=32:break
  assert len(manifest)>=12,(arch,len(manifest))
  payload=b''.join(out)
  for off in (0,4096,4294963200):
   options=['--threads=1','--check=crc64',f'--{flt}=start={off}','--lzma2=dict=64KiB']
   wire=subprocess.check_output(['xz','-c',*options],input=payload)
   assert subprocess.check_output(['xz','-dc'],input=wire)==payload
   # Decode only the LZMA2 raw stage from an independently generated raw chain.
   filtered_wire=subprocess.check_output(['xz','--format=raw','-c',f'--{flt}=start={off}','--lzma2=dict=64KiB'],input=payload)
   filtered=subprocess.check_output(['xz','--format=raw','-dc','--lzma2=dict=64KiB'],input=filtered_wire)
   assert len(filtered)==len(payload)
   cases=[]
   for tail in (0,1,2,3):
    original=payload if tail==0 else payload[:65536]+payload[65536:65536+tail]
    altered=filtered if tail==0 else subprocess.check_output(['xz','--format=raw','-dc','--lzma2=dict=64KiB'],input=subprocess.check_output(['xz','--format=raw','-c',f'--{flt}=start={off}','--lzma2=dict=64KiB'],input=original))
    for step in (1,3,7,63,4096,65537):
     assert stream(arch,altered,off,step)==original
    cases.append(dict(tail=tail,bytes=len(original),original_sha=hashlib.sha256(original).hexdigest(),filtered_sha=hashlib.sha256(altered).hexdigest(),fragment_steps=[1,3,7,63,4096,65537]))
   try:stream(arch,filtered,off+1,7);raise AssertionError('misaligned accepted')
   except ValueError:pass

   plain=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=payload)
   rows.append(dict(architecture=arch,filter=flt,offset=off,source=manifest,logical=len(payload),payload_sha=hashlib.sha256(payload).hexdigest(),filtered_sha=hashlib.sha256(filtered).hexdigest(),wire_sha=hashlib.sha256(wire).hexdigest(),changed=sum(a!=b for a,b in zip(payload,filtered)),wire=len(wire),no_filter_wire=len(plain),verified=True,fragment_cases=cases))
print(json.dumps(dict(go=subprocess.check_output([str(go),'version'],text=True).strip(),xz=subprocess.check_output(['xz','--version'],text=True).strip(),rows=rows),indent=2))
