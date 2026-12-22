# Held-out set, fixed before its first run on engine blob FROZEN (see README): producers, layouts and seeds not used in
# development, plus controls. heldout.py OUT -> OUT/*.bin, *.json, MANIFEST.tsv (declarable), CONTROLS.tsv (claim must be refused).
import numpy as np, random, json, base64, hashlib, sys, os, io, subprocess, struct, tempfile, zlib, zipfile, gzip
out=sys.argv[1]; os.makedirs(out,exist_ok=True); man=[]; ctl=[]
b64=lambda b: base64.b64encode(bytes(b)).decode()
def emit(name,data,segs,to=man):
    data=bytes(data); open(f"{out}/{name}.bin","wb").write(data); json.dump({"segments":segs},open(f"{out}/{name}.json","w"))
    to.append((name,len(data),hashlib.sha256(data).hexdigest()))
lit=lambda b: {"literal":b64(b)}
def tab(n,row,fields,template=None,**k):
    t={"row":row,"fields":fields}
    if template is not None: t["template"]=b64(template)
    return {"bytes":n,"table":t,**k}
rnd=lambda n,r,**k: {"bytes":n,"random":r,**k}
def pcg(g,name="pcg64",**k):
    s=g.bit_generator.state["state"]; return dict(generator=name,state=[hex(s["state"])],inc=hex(s["inc"]),**k)
tmp=tempfile.mkdtemp()
def c_prog(src,flags,*args):
    open(tmp+"/p.c","w").write(src); subprocess.run(["gcc",*flags,"-o",tmp+"/p",tmp+"/p.c","-lm"],check=True)
    return subprocess.run([tmp+"/p",*map(str,args)],capture_output=True,check=True).stdout
# 1 np.indices: three stacked int64 index arrays in one .npy
sh=(53,71,211); a=np.indices(sh); f=io.BytesIO(); np.save(f,a); h=f.getvalue()[:-a.nbytes]; n=a.nbytes//3
emit("np-indices",f.getvalue(),[lit(h)]+[tab(n,8,[dict(type="<i8",step=1,repeat=int(np.prod(sh[i+1:])),cycle=sh[i])]) for i in range(3)])
# 2 legacy VTK structured points, big endian, coordinate vectors and a scalar field drawn from a generator, by struct/NumPy
nx,ny,nz=83,59,67; P=np.zeros((nz,ny,nx,3),">f4"); P[...,0]=np.arange(nx)*np.float64(.05); P[...,1]=(np.arange(ny)*np.float64(.05)-1.5)[:,None]; P[...,2]=(np.arange(nz)*np.float64(.1))[:,None,None]
hd=b"# vtk DataFile Version 3.0\ngrid\nBINARY\nDATASET STRUCTURED_GRID\nDIMENSIONS %d %d %d\nPOINTS %d float\n"%(nx,ny,nz,nx*ny*nz)
v=lambda at,start,step,**k: dict(at=at,type=">f4",compute="f8",start=start,step=step,**k)
emit("vtk-points-be",hd+P.tobytes()+b"\n",[lit(hd),tab(P.nbytes,12,[v(0,0,.05,cycle=nx),v(4,-1.5,.05,repeat=nx,cycle=ny),v(8,0,.1,repeat=nx*ny)]),lit(b"\n")])
# 3 NPZ (stored ZIP) of a time axis and a uniform field: member headers, CRCs and directory are literals
g=np.random.default_rng([2026,12]); r=pcg(g,**{"as":"<f4"}); u=g.random((613,2048),dtype=np.float32); t=np.linspace(0,30,613*64,endpoint=False)
f=io.BytesIO(); np.savez(f,time=t,field=u); b=f.getvalue(); i=b.index(t.tobytes()); j=b.index(u.tobytes())
emit("npz-two-arrays",b,[lit(b[:i]),tab(t.nbytes,8,[dict(type="<f8",start=0,step=repr(30/(613*64)))]),lit(b[i+t.nbytes:j]),rnd(u.nbytes,r),lit(b[j+u.nbytes:])])
# 4 labels: np.tile / np.repeat class ids with sample ids (int32 pairs), ImageNet-like index file
n=1_281_167; L=np.zeros((n,2),"<i4"); L[:,0]=np.repeat(np.arange(1000),1282)[:n]; L[:,1]=np.tile(np.arange(1282),1000)[:n]
emit("label-index",L.tobytes(),[tab(L.nbytes,8,[dict(at=0,type="<i4",step=1,repeat=1282),dict(at=4,type="<i4",step=1,cycle=1282)])])
# 5 C: float grid x0+i*dx in binary32, no contraction
src="#include <stdio.h>\n#include <stdlib.h>\nint main(int c,char**v){long n=atol(v[1]);float x0=atof(v[2]),dx=atof(v[3]);for(long i=0;i<n;i++){float x=x0+(float)i*dx;fwrite(&x,4,1,stdout);}return 0;}"
x0,dx=np.float32(-3.7),np.float32(0.0013); n=1_900_001; b=c_prog(src,["-O2","-ffp-contract=off"],n,repr(float(x0)),repr(float(dx)))
s=[tab(4*n,4,[dict(type="<f4",start=repr(float(x0)),step=repr(float(dx)))])]; emit("c-grid-f4",b,s)
# control: the same program compiled to fuse the multiply-add writes other last bits; its author's description is honest but wrong
if "fma" in open("/proc/cpuinfo").read(): emit("ctl-c-grid-fma",c_prog(src,["-O2","-mfma","-ffp-contract=fast"],n,repr(float(x0)),repr(float(dx))),s,ctl)
# 6 Go math/rand/v2 PCG words, 7 the same as Float64 (a 53-bit uniform by another rule: high bits <<11>>11 / 2^53)
open(tmp+"/g.go","w").write('package main\nimport ("bufio";"encoding/binary";"math/rand/v2";"os")\nfunc main(){r:=rand.New(rand.NewPCG(97,13));w:=bufio.NewWriter(os.Stdout);var b [8]byte;for range 1100003{binary.LittleEndian.PutUint64(b[:],r.Uint64());w.Write(b[:])};w.Flush()}\n')
b=subprocess.run(["go","run",tmp+"/g.go"],capture_output=True,check=True,env={**os.environ,"GO111MODULE":"off"}).stdout
emit("go-pcg-words",b,[rnd(len(b),dict(generator="gopcg",state=[str(97<<64|13)]))])
# 8 node: Float64Array linspace
b=subprocess.run(["node","-e","const n=1300007,a=new Float64Array(n);for(let i=0;i<n;i++)a[i]=-1+i*(2/n);process.stdout.write(Buffer.from(a.buffer))"],capture_output=True,check=True).stdout
emit("js-linspace-f8",b,[tab(len(b),8,[dict(type="<f8",start=-1,step=repr(2/1300007))])])
# 9 Java SplittableRandom doubles, little endian
open(tmp+"/S.java","w").write('import java.util.*;import java.nio.*;public class S{public static void main(String[] a){var r=new SplittableRandom(-77L);int n=900001;var b=ByteBuffer.allocate(8*n).order(ByteOrder.LITTLE_ENDIAN);for(int i=0;i<n;i++)b.putDouble(r.nextDouble());System.out.write(b.array(),0,8*n);System.out.flush();}}')
b=subprocess.run(["java",tmp+"/S.java"],capture_output=True,check=True).stdout
emit("java-doubles",b,[rnd(len(b),{"generator":"splitmix64","state":[-77],"as":"<f8"})])
# 10 CPython: a shuffled-looking load file made of three randbytes calls after other draws, 11 np.random.seed + rand (legacy global state)
R=random.Random("df133 held out"); [R.random() for _ in range(777)]; st=R.getstate()[1]; b=b"".join(R.randbytes(4*k) for k in (300_001,5,900_000))
emit("py-loadfile",b,[rnd(len(b),dict(generator="mt19937",state=list(st[:624]),pos=st[624]))])
np.random.seed(20261222); np.random.randn(10); s=np.random.get_state(); a=np.random.rand(1001,1003)
emit("np-legacy-rand",a.tobytes(),[rnd(a.nbytes,dict(generator="mt19937",state=[int(x) for x in s[1]],pos=int(s[2]),**{"as":"<f8"}))])
# 12 Philox streams of four parallel workers (jumped), concatenated as a job's shards
seg=[];b=b""
for w in range(4):
    g=np.random.Generator(np.random.Philox(77).jumped(w)); q=g.bit_generator.state; v=sum(int(x)<<(64*i) for i,x in enumerate(q["state"]["counter"]))+1
    seg.append(rnd(2_000_000+8*w,dict(generator="philox4x64",state=[hex(v>>(64*i)&(2**64-1)) for i in range(4)],key=[hex(int(x)) for x in q["state"]["key"]]))); b+=g.bytes(2_000_000+8*w)
emit("np-philox-jumped",b,seg)
# 13 uniform particles with ids: interleaved, so no declarable whole (ids are a table, coordinates a generator in the same rows)
# controls: honest-looking claims that do not generate the bytes
g=np.random.default_rng(5); r=pcg(g,**{"as":"<f8"}); a=g.standard_normal(700_000); emit("ctl-normals",a.tobytes(),[rnd(a.nbytes,r)],ctl) # ziggurat, not a uniform
g=np.random.default_rng(6); r=pcg(g); a=g.integers(0,1000,1_500_000,dtype=np.uint32); emit("ctl-bounded-ints",a.tobytes(),[rnd(a.nbytes,r)],ctl)
b=os.urandom(3_000_000); emit("ctl-urandom",b,[rnd(len(b),pcg(np.random.default_rng(1)))],ctl)
b=gzip.compress(open("/usr/include/stdio.h","rb").read()*40,mtime=0); emit("ctl-gzip",b,[tab(len(b),8,[dict(type="<u8",step=1)])],ctl)
b=open("/usr/bin/gcc","rb").read(); emit("ctl-elf",b,[tab(len(b),16,[])],ctl)
a=np.sin(np.arange(900_000)*1e-3); emit("ctl-sine",a.tobytes(),[tab(a.nbytes,8,[dict(type="<f8",start=0,step=1e-3)])],ctl)
a=np.linspace(0,1,800_000); a[123_456]=np.nextafter(a[123_456],2); emit("ctl-one-ulp",a.tobytes(),[tab(a.nbytes-8,8,[dict(type="<f8",start=0,step=repr(1/799_999))]),lit(a[-1:].tobytes())],ctl)
for n,m in (("MANIFEST",man),("CONTROLS",ctl)): open(f"{out}/{n}.tsv","w").writelines("%s\t%d\t%s\n"%x for x in m)
print(len(man),"declarable",sum(x[1] for x in man),"bytes;",len(ctl),"controls")
