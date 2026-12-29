import pathlib,sys,json,hashlib,subprocess,random
import lzma,struct
base=pathlib.Path(sys.argv[1]);d=base/'zs-bcj-cross3618';out=d/'native3620';out.mkdir(exist_ok=True)
# Reuse exact external raw-stage parser from3619 without the standalone loop.
source=pathlib.Path(__file__).parent.parent/'3619/reference.py';s=source.read_text();a=s.index('sha=lambda');b=s.index('def decode_stream',a);exec(s[a:b],globals())
rows=[];prior=json.load(open(pathlib.Path(__file__).parent.parent/'3618/out/result.json'))
def save(arch,name,blob,kind):
 start,pre,raw=extract(blob,arch)
 rawpath=out/(name+'.raw');prepath=out/(name+'.filtered');rawpath.write_bytes(raw);prepath.write_bytes(pre)
 rows.append(dict(arch=arch,name=name,kind=kind,start=start,size=len(raw),raw=str(rawpath),filtered=str(prepath),raw_sha=sha(raw),filtered_sha=sha(pre),wire_sha=sha(blob)))
for x in prior['rows']:
 arch=x['arch'];blob=pathlib.Path(x['enc'][arch]['path']).read_bytes();save(arch,arch+'-'+x['tag'],blob,'actual cross-built')
for arch in ('arm64','riscv64'):
 for start in (4096,0xfffff000):
  p=d/'stream3619'/f'{arch}-{start}.xz';save(arch,arch+'-'+str(start),p.read_bytes(),'actual selected code')
  rand=random.Random(3620+start);raw=rand.randbytes(131072);flag='riscv'if arch=='riscv64'else arch
  blob=subprocess.check_output(['xz','-6','--threads=1','--check=crc32','--'+flag+'=start='+str(start),'--lzma2=dict=65536','-c'],input=raw);save(arch,arch+'-random-'+str(start),blob,'synthetic arbitrary bytes')
print(json.dumps(rows,indent=2))
