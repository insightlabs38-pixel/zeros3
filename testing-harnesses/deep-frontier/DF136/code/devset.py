# DF136 development set: devset.py OUT. NAME.json is the recipe of the unedited stream, NAME.vN.bin what the producer wrote.
# MANIFEST.tsv: NAME.vN, bytes, sha256, recipe (- none), kind (src: described; ctl: the same edits over bytes nobody can describe, or a wrong claim).
import numpy as np, json, base64, hashlib, sys, os, io, subprocess, tempfile, random, glob
out=sys.argv[1]; os.makedirs(out,exist_ok=True); man=[]
b64=lambda b: base64.b64encode(bytes(b)).decode()
lit=lambda b: {"literal":b64(b)}
def tab(n,row,fields,template=None,**k):
    t={"row":row,"fields":fields}
    if template is not None: t["template"]=b64(template)
    return {"bytes":n,"table":t,**k}
rnd=lambda n,r,**k: {"bytes":n,"random":r,**k}
def pcg(g,**k):
    s=g.bit_generator.state["state"]; return dict(generator="pcg64",state=[hex(s["state"])],inc=hex(s["inc"]),**k)
def phil(g,**k):
    s=g.bit_generator.state; v=sum(int(x)<<(64*i) for i,x in enumerate(s["state"]["counter"]))+1
    return dict(generator="philox4x64",state=[hex(v>>(64*i)&(2**64-1)) for i in range(4)],key=[hex(int(x)) for x in s["state"]["key"]],**k)
def emit(name,segs,*vs,kind="src"):
    if segs is not None: json.dump({"segments":segs},open(f"{out}/{name}.json","w"))
    for i,d in enumerate(vs):
        d=bytes(d); open(f"{out}/{name}.v{i}.bin","wb").write(d); man.append((f"{name}.v{i}",len(d),hashlib.sha256(d).hexdigest(),name if segs is not None else "-",kind))
def npy(a):
    f=io.BytesIO(); np.save(f,a); b=f.getvalue(); return b,b[:len(b)-a.nbytes]
E=np.random.default_rng(99) # where the edits fall: known to nobody afterwards
N=1_500_000
def field(seed,n=N):
    g=np.random.default_rng(seed); r=pcg(g,**{"as":"<f8"}); return g.random(n),r
text=b"".join(open(f,"rb").read() for f in sorted(glob.glob("/usr/include/*.h")))
elf=open("/usr/bin/gcc","rb").read()
# scattered replacements: missing values (NaN) in a Monte Carlo field at four densities, the 1% one also over opaque bytes
for tag,p in (("p001",1e-4),("p01",1e-3),("p1",1e-2),("p10",1e-1)):
    a,r=field(int(p*1e6)); m=E.random(N)<p; a[m]=np.nan; b,h=npy(a); emit("nan-"+tag,[lit(h),rnd(a.nbytes,r)],b)
o=np.frombuffer(os.urandom(8*N),"<f8").copy(); o[E.random(N)<1e-2]=np.nan; emit("ctl-nan-p1",None,o.tobytes(),kind="ctl")
# scattered corrections: new values, no two alike
a,r=field(5); i=np.flatnonzero(E.random(N)<1e-2); a[i]=np.round(a[i]*7,6); b,h=npy(a); emit("fix-p1",[lit(h),rnd(a.nbytes,r)],b)
# clipping to [0.05,0.95]: 10% of a float32 field becomes two constants
g=np.random.Generator(np.random.Philox(3)); r=phil(g,**{"as":"<f4"}); f=g.random(2*N,dtype=np.float32); b,h=npy(np.clip(f,.05,.95)); emit("clip-f4",[lit(h),rnd(f.nbytes,r)],b)
# clustered: calibration blocks replaced by measured (ordinary) bytes
a,r=field(6); b=bytearray(a.tobytes())
for k in range(24):
    at=int(E.integers(0,len(b)-70000)); s=int(E.integers(0,len(elf)-65536)); n=int(E.integers(2000,65536)); b[at:at+n]=elf[s:s+n]
emit("blocks-elf",[rnd(a.nbytes,r)],b)
# rows inserted and deleted, and an excerpt of rows in another order
a,r=field(7); R=a.reshape(-1,10); keep=np.sort(E.choice(len(R),len(R)-600,replace=False)); emit("rows-dropped",[rnd(a.nbytes,r)],R[keep].tobytes())
parts=[R[s:s+4000].tobytes() for s in E.permutation(np.arange(0,len(R)-4000,4000))[:20]]; emit("excerpt",[rnd(a.nbytes,r)],b"".join(parts))
b=bytearray(a.tobytes())
for k in range(120):
    at=int(E.integers(0,len(b))); s=int(E.integers(0,len(text)-400)); b[at:at]=text[s:s+int(E.integers(1,400))]
emit("indel-text",[rnd(a.nbytes,r)],b)
# structured rows: described ids and grid indices beside one measured column
nx,ny,nz=120,100,30; n=nx*ny*nz; dt=np.dtype([("id","<u8"),("i","<u4"),("j","<u4"),("k","<u4"),("t","<f4")]); c=np.zeros(n,dt); q=np.arange(n)
c["id"]=q+10**12; c["i"]=q%nx; c["j"]=q//nx%ny; c["k"]=q//(nx*ny)
c["t"]=(np.sin(q%nx/9.)*4+np.cos(q//nx%ny/7.)*3+E.normal(0,.02,n)+20).round(2)
emit("cells-measured",[tab(c.nbytes,24,[dict(at=0,type="<u8",start=10**12,step=1),dict(at=8,type="<u4",step=1,cycle=nx),dict(at=12,type="<u4",step=1,repeat=nx,cycle=ny),dict(at=16,type="<u4",step=1,repeat=nx*ny)])],c.tobytes())
# dense: a C grid whose compiler fused the multiply-add: the description is right but for last bits
t=tempfile.mkdtemp(); open(t+"/p.c","w").write("#include <stdio.h>\n#include <stdlib.h>\nint main(int c,char**v){long n=atol(v[1]);float x0=atof(v[2]),dx=atof(v[3]);for(long i=0;i<n;i++){float x=x0+(float)i*dx;fwrite(&x,4,1,stdout);}return 0;}")
subprocess.run(["gcc","-O2","-mfma","-ffp-contract=fast","-o",t+"/p",t+"/p.c","-lm"],check=True)
x0,dx=np.float32(-1.9),np.float32(.0017); b=subprocess.run([t+"/p",str(2*N),repr(float(x0)),repr(float(dx))],capture_output=True,check=True).stdout
emit("grid-fused",[tab(len(b),4,[dict(type="<f4",start=repr(float(x0)),step=repr(float(dx)))])],b)
# mixed file: header, coordinate axis, noise field with gaps, a real table, trailer; six versions of it, and the same edits over opaque bytes
def history(noise):
    x=np.linspace(0,1,400_000,endpoint=False); f=noise.copy(); notes=text[:600_000]; vs=[]; H=np.random.default_rng(12)
    for v in range(6):
        vs.append(b"SIMDUMP2"+x.tobytes()+f.tobytes()+notes+b"END!"); f=f.copy(); i=H.integers(0,len(f),400); f[i]=np.nan
        s=int(H.integers(0,len(f)-3000)); f[s:s+int(H.integers(100,3000))]*=.5; p=int(H.integers(0,len(notes))); notes=notes[:p]+b"run %d: recalibrated\n"%v+notes[p:]
    return vs
a,r=field(8); vs=history(a)
emit("history",[lit(b"SIMDUMP2"),tab(3_200_000,8,[dict(type="<f8",start=0,step=repr(1/400_000))]),rnd(a.nbytes,r)],*vs)
emit("ctl-history",None,*history(np.frombuffer(os.urandom(8*N),"<f8")),kind="ctl")
# MT19937, 0.1% missing
R=np.random.RandomState(4); s=R.get_state(); a=R.random_sample(N); a[E.random(N)<1e-3]=0; emit("mt-p01",[rnd(a.nbytes,dict(generator="mt19937",state=[int(x) for x in s[1]],pos=int(s[2]),**{"as":"<f8"}))],a.tobytes())
# uneconomic or wrong: half replaced by opaque bytes; a seed that never made these bytes; a compressed copy of a described field
a,r=field(9); b=a.tobytes(); emit("half-opaque",[rnd(len(b),r)],b[:len(b)//2]+os.urandom(len(b)//2))
emit("wrong-seed",[rnd(len(b),field(10,8)[1])],b,kind="ctl")
import zlib; emit("deflated",[rnd(len(b),r)],zlib.compress(b,1),kind="ctl")
open(f"{out}/MANIFEST.tsv","w").writelines("%s\t%d\t%s\t%s\t%s\n"%m for m in man); print(len(man),"objects",sum(m[1] for m in man))
