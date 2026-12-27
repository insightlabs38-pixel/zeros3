import pathlib,hashlib,subprocess,tempfile,os,json,re
p=pathlib.Path(__file__).parent
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2514-src/zeros3.go');assert hashlib.sha256(base.read_bytes()).hexdigest()=='1bdacbdbdb847df08b2acbea9473dc8a9b29e1bd93f903b65f33aad368245698'
s=base.read_text()
# Exact previous scanner extraction, only narrow variable-frame admission variant.
old=s
s=s.replace('h[25] != 0x12 || h[26] != 0','(h[25] != 0x12 && h[25] != 0x53 && h[25] != 0xd3) || h[26] != 0',1)
s=s.replace('h[0] != 5 || h[2]&5 != 5','(h[0] != 5 && h[0] != 6) || h[2]&5 != 5',1)
a=s.index('func cframePhysicalChunk(')
z=s.index('\n}',a)
s=s[:a]+s[a:z].replace('return n, n >= 32 && n <= remaining','if h[0] == 6 { count:=int64(binary.LittleEndian.Uint32(h[8:12])); if h[30]&1==0 || count==0 || count>(n-32)/4 {return 0,false} }; return n, n >= 32 && n <= remaining')+s[z:]
const=['cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed']
pre=(p.parent/'2506/preflight-content.py').read_text()
# Reuse original harness literal extraction via AST, not execute original experiment.
import ast
tree=ast.parse(pre)
vals={}
for n in tree.body:
 if isinstance(n,ast.Assign) and any(isinstance(x,ast.Name) and x.id in ('main','runner') for x in n.targets):
  vals[n.targets[0].id]=ast.literal_eval(n.value)
f={}
data=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2509')
for name in ('object','batch8','batch32','batch128'):
 f[name+'-old']=str(data/(name+'.b2'));f[name+'-new']=str(data/(name+'-changed.b2'))
for r in json.loads((p/"fresh.json").read_text()):
 f[r["name"]+"-old"]=r["old"]["path"];f[r["name"]+"-new"]=r["new"]["path"]
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780/zs-native-stage-tmp') as d:
 d=pathlib.Path(d);(d/'paths.json').write_text(json.dumps(f))
 for label,src in [('stock2506',old),('outer-variable',s)]:
  a=src.index('var gearTable = buildGearTable()');z=src.index('type cdcChunker struct',a)
  c='\n'.join(re.search(r'^\s*'+k+r'\s*=.*$',src,re.M).group().strip() for k in const)
  go=vals['main'].replace('CONSTANTS',c)+src[a:z]+vals['runner'];(d/'scanner.go').write_text(go)
  print(label,hashlib.sha256(go.encode()).hexdigest(),flush=True);subprocess.run(['go','run',str(d/'scanner.go'),str(d/'paths.json')],check=True)
