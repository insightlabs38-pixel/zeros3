# Real local gcc/ar outputs; action metadata intentionally a research schema,
# not the Bazel REAPI protobuf or a Gradle/ccache implementation.
import hashlib, json, pathlib, subprocess, tempfile
root=pathlib.Path(__file__).parent
out=root/'corpus';out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
def save(b):
 h=sha(b);p=out/h
 if p.exists():assert p.read_bytes()==b
 else:p.write_bytes(b)
 return dict(digest=h,size=len(b))
def run(args,dir):
 r=subprocess.run(args,cwd=dir,check=True,capture_output=True);return r.stdout,r.stderr
compiler=subprocess.check_output(['gcc','--version'],text=True).splitlines()[0]
arver=subprocess.check_output(['ar','--version'],text=True).splitlines()[0]
history=[]
with tempfile.TemporaryDirectory() as td:
 d=pathlib.Path(td);(d/'obj').mkdir();(d/'dep').mkdir();(d/'common.h').write_text('#include <stdint.h>\nstatic inline uint32_t mix(uint32_t x){return (x*1664525u)+1013904223u;}\n')
 def key(kind,params,inputs):return sha(json.dumps(dict(kind=kind,params=params,inputs=inputs),sort_keys=True,separators=(',',':')).encode())
 for epoch in range(4):
  for i in range(12):
   change=epoch if i in (3,7) else 0
   source=f'#include "common.h"\nuint32_t fn{i}(uint32_t x){{return mix(x+{i*3+change}u);}}\n'
   (d/f'm{i}.c').write_text(source)
  actions=[];objects=[]
  for i in range(12):
   src=f'm{i}.c';obj=f'obj/m{i}.o';dep=f'dep/m{i}.d'
   args=['gcc','-O2','-g','-ffile-prefix-map='+td+'=/src','-MMD','-MF',dep,'-c',src,'-o',obj]
   stdout,stderr=run(args,d)
   inputs={src:sha((d/src).read_bytes()),'common.h':sha((d/'common.h').read_bytes())}
   keyargs=[a.replace(td,'/src') for a in args]
   aid=key(compiler,keyargs,inputs);outputs={p:save((d/p).read_bytes()) for p in [obj,dep]}
   outputs['stdout']=save(stdout);outputs['stderr']=save(stderr)
   actions.append(dict(action=aid,outputs=outputs));objects.append(obj)
  archive=d/'libfixture.a'
  if archive.exists():archive.unlink()
  args=['ar','rcsD','libfixture.a',*objects];stdout,stderr=run(args,d)
  aid=key(arver,args,{p:sha((d/p).read_bytes()) for p in objects})
  actions.append(dict(action=aid,outputs={'libfixture.a':save(archive.read_bytes()),'stdout':save(stdout),'stderr':save(stderr)}))
  history.append(actions)
manifest=dict(compiler=compiler,archiver=arver,history=history)
(root/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
print('epochs',len(history),'unique_actions',len({a['action'] for e in history for a in e}),'unique_bodies',len(list(out.iterdir())),'bytes',sum(p.stat().st_size for p in out.iterdir()))
