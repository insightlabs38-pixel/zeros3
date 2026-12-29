"""Real XZ multi-filter chain qualification; independent transforms reversed."""
import hashlib,json,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);here=pathlib.Path(__file__).parent
sys.path.insert(0,str(here.parent/'3700'))
from inverse import stream
from pipeline import inverse_chain
sha=lambda b:hashlib.sha256(b).hexdigest()
def delta_inverse(raw,distance):
    out=bytearray(raw)
    for i in range(distance,len(out)):out[i]=(out[i]+out[i-distance])&255
    return bytes(out)
sources={'go-owner':pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()[:524291],
         'arm-object':(base/'zs-bcj-fixtures3701/arm-0-0.raw').read_bytes(),
         'ppc-object':(base/'zs-bcj-fixtures3701/ppc64-0-0.raw').read_bytes()}
chains=[
 [('delta',1),('delta',4)],
 [('delta',256),('delta',17),('delta',3)],
 [('arm',4096),('delta',4)], [('delta',4),('arm',4096)],
 [('powerpc',0xfffff000),('delta',8)],[('delta',8),('powerpc',0xfffff000)],
 [('arm',4096),('delta',4),('delta',17)],
 [('delta',4),('arm',4096),('delta',17)],
 [('arm',4096),('powerpc',0xfffff000)],
 [('delta',4),('arm',4096),('powerpc',0xfffff000)]]
rows=[]
for name,raw in sources.items():
 for chain in chains:
  flags=[f'--delta=dist={v}' if x=='delta' else f'--{x}=start={v}' for x,v in chain]
  opt=['--threads=1','--check=crc64',*flags,'--lzma2=dict=64KiB']
  r=subprocess.run(['xz','-c',*opt],input=raw,capture_output=True)
  o=dict(source=name,source_sha=sha(raw),size=len(raw),filters=chain,status=r.returncode)
  if r.returncode:
   o['error']=r.stderr.decode();rows.append(o);continue
  wire=r.stdout;assert subprocess.check_output(['xz','-dc'],input=wire)==raw
  encoded=subprocess.check_output(['xz','--format=raw','-c',*flags,'--lzma2=dict=64KiB'],input=raw)
  stage=subprocess.check_output(['xz','--format=raw','-dc','--lzma2=dict=64KiB'],input=encoded)
  original=stage
  for x,v in reversed(chain):
   stage=delta_inverse(stage,v) if x=='delta' else stream('arm' if x=='arm' else 'ppc64',stage,v,65537)
  assert stage==raw,(name,chain)
  for step in (17,257,4096,65537):
   assert inverse_chain(chain,original,step)==raw

  o.update(wire_sha=sha(wire),wire=len(wire),filtered_sha=sha(original),independent_exact=True,stream_fragment_arms=[17,257,4096,65537])
  rows.append(o)
print(json.dumps(rows,indent=2))
