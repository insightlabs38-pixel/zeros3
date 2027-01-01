# Exact extracted incumbent fragment encoder plus candidate page wrapper.
from pathlib import Path
import ast,hashlib,json,os,subprocess,tempfile,sys
import pyarrow as pa
root=Path(sys.argv[1]);go=Path(sys.argv[2]);src=(root/'owner247/zeros3.go').read_text()
a=src.index('const (\n\trepSNtagLiteral = 0x00'); b=src.index('// Port source: zeros3-z3/snappyz3/predict.go\n// EncodeRef',a)
fragment=src[a:b]
node=ast.parse((root/'studies/5120/make.py').read_text())
helper=next(ast.literal_eval(x.value) for x in node.body if isinstance(x,ast.Assign) and any(isinstance(y,ast.Name) and y.id=='helper' for y in x.targets))
main='''package main
import("encoding/binary";"slices";"os";"fmt";"path/filepath")
const repSNMaxPredict=1<<16
'''+fragment+helper+'''
func main(){for _,p:=range os.Args[1:]{b,e:=os.ReadFile(p);if e!=nil{panic(e)};out:=pqEncodeSnappyFragments(b);if e=os.WriteFile(p+".sn",out,0600);e!=nil{panic(e)};fmt.Println(filepath.Base(p),len(b),len(out))}}
'''
print(json.dumps({'kind':'source','owner_git':'022cfe98d3b9732637255e36028201648bcdcb7b','fragment_sha256':hashlib.sha256(fragment.encode()).hexdigest(),'wrapper_sha256':hashlib.sha256(helper.encode()).hexdigest(),'pyarrow':pa.__version__}))
with tempfile.TemporaryDirectory(prefix='zs-snappy-reference-') as d:
 d=Path(d);(d/'main.go').write_text(main);g=go/'bin/go'
 env=dict(os.environ,GOMAXPROCS='1',GOTOOLCHAIN='local',GOPROXY='off',GOCACHE='/tmp/zs-dec31-gocache')
 subprocess.run([str(g),'build','-o',str(d/'encode'),str(d/'main.go')],check=True,env=env)
 files=[];pins={x['Name']:x for x in json.loads((root/'studies/5061/out/source.json').read_text())} if False else None
 # Source manifest contains lower-case keys on disk; use actual pinned corpus.
 raw=json.loads((root/'studies/5061/out/source.json').read_text())
 if isinstance(raw,dict):raise ValueError('source manifest unexpectedly changed')
 pins={x.get('Name',x.get('name')):x for x in raw}
 for name in ['cmd/compile/internal/ssa/opGen.go','cmd/compile/internal/ssa/rewrite386.go','cmd/compile/internal/ssa/_gen/simdAMD64ops.go','cmd/cgo/gcc.go']:
  b=(go/'src'/name).read_bytes();pin=pins[name];sha=hashlib.sha256(b).hexdigest()
  assert sha==pin.get('SHA256',pin.get('sha256'))
  p=d/Path(name).name;p.write_bytes(b);files.append(p)
 import random
 rng=random.Random(5121)
 for n in [0,1,17,65535,65536,65537,131071,131072,131073,1048583]:
  for arm in ['random','periodic','zero','mixed']:
   if arm=='random': b=rng.randbytes(n)
   elif arm=='periodic': b=(bytes(range(251))*((n+250)//251))[:n]
   elif arm=='zero':b=bytes(n)
   else:
    template=rng.randbytes(65536);b=(template*((n+65535)//65536))[:n]
   p=d/f'{arm}-{n}';p.write_bytes(b);files.append(p)
 subprocess.run([str(d/'encode'),*map(str,files)],stdout=subprocess.DEVNULL,check=True)
 for p in files:
  b=p.read_bytes();c=Path(str(p)+'.sn').read_bytes();out=pa.decompress(c,decompressed_size=len(b),codec='snappy').to_pybytes()
  assert out==b,p.name
  print(json.dumps({'kind':'actual' if p.suffix=='.go' else 'boundary','fixture':p.name,'raw':len(b),'encoded':len(c),'sha256':hashlib.sha256(b).hexdigest(),'exact':True}))
