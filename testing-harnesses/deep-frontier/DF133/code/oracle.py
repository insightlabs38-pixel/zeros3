# External oracle: real producers (NumPy, CPython, Java, struct) write files; the recipe beside each is what the producer knows.
import numpy as np, random, json, base64, hashlib, sys, os, io, subprocess, struct, tempfile
out=sys.argv[1]; big=int(sys.argv[2]) if len(sys.argv)>2 else 1
seed=int(sys.argv[3]) if len(sys.argv)>3 else 7
os.makedirs(out,exist_ok=True); man=[]
def b64(b): return base64.b64encode(bytes(b)).decode()
def emit(name,data,segs):
    data=bytes(data); open(f"{out}/{name}.bin","wb").write(data)
    json.dump({"segments":segs},open(f"{out}/{name}.json","w")); man.append((name,len(data),hashlib.sha256(data).hexdigest()))
def npy(a):
    f=io.BytesIO(); np.lib.format.write_array(f,a); b=f.getvalue(); return b, b[:len(b)-a.nbytes]
def lit(b): return {"literal":b64(b)}
def tab(n,row,fields,template=None,skip=0):
    t={"row":row,"fields":fields}
    if template is not None: t["template"]=b64(template)
    s={"bytes":n,"table":t}
    if skip: s["skip"]=skip
    return s
def rnd(n,r,skip=0):
    s={"bytes":n,"random":r}
    if skip: s["skip"]=skip
    return s
def pcg(g,name="pcg64",**k):
    s=g.bit_generator.state["state"]; return dict(generator=name,state=[str(s["state"])],inc=str(s["inc"]),**k)
def phil(g,**k):
    s=g.bit_generator.state; c=[int(x) for x in s["state"]["counter"]]; assert s["buffer_pos"]==4
    v=sum(x<<(64*i) for i,x in enumerate(c))+1 # NumPy increments before each block
    return dict(generator="philox4x64",state=[str(v>>(64*i)&(2**64-1)) for i in range(4)],key=[str(int(x)) for x in s["state"]["key"]],**k)
def mt(state,pos,**k): return dict(generator="mt19937",state=[int(x) for x in state],pos=int(pos),**k)
N=200_003*big
# numerical grids
a=np.arange(5,5+3*N,3,dtype="<i8"); b,h=npy(a); emit("arange-i8",b,[lit(h),tab(a.nbytes,8,[dict(type="<i8",start=5,step=3)])])
a=np.arange(N,dtype=">i2" ) if N<2**15 else (np.arange(N)%65536).astype(">u2"); emit("ramp-be-u2",a.tobytes(),[tab(a.nbytes,2,[dict(type=">u2",start=0,step=1)])])
a=np.arange(-N,0,1,dtype="<i4"); emit("arange-neg-i4",a.tobytes(),[tab(a.nbytes,4,[dict(type="<i4",start=-N,step=1)])])
a=np.arange(0.1,0.1+0.3*N,0.3)[:N]; d=(0.1+0.3)-0.1; emit("arange-f8",a.tobytes(),[tab(a.nbytes,8,[dict(type="<f8",start=0.1,step=repr(d))])])
s0=np.float32(0.1); d=np.float32(np.float32(0.1+0.3)-s0); a=np.arange(0.1,0.1+0.3*N,0.3,dtype=np.float32)[:N]
emit("arange-f4",a.tobytes(),[tab(a.nbytes,4,[dict(type="<f4",start=repr(float(s0)),step=repr(float(d)))])])
for t in ("<f8","<f4",">f4"):
    a,st=np.linspace(-1.7,3.3,N,retstep=True,dtype=t); f=dict(type=t,start=-1.7,step=repr(float(st)))
    if "4" in t: f["compute"]="f8"
    w=a.itemsize; b,h=npy(a); emit("linspace-"+t[1:]+("be" if t[0]==">" else ""),b,[lit(h),tab(a.nbytes-w,w,[f]),lit(a[-1:].tobytes())])
nx,ny,nz=97,61,37*big
x=np.arange(nx)*0.25+1.5; y=np.arange(ny)*0.125-4; z=np.arange(nz)*1e-3+0.0
Z,Y,X=np.meshgrid(z,y,x,indexing="ij"); a=np.stack([X,Y,Z],-1)
emit("mesh-xyz-f8",a.tobytes(),[tab(a.nbytes,24,[dict(at=0,type="<f8",start=1.5,step=.25,cycle=nx),dict(at=8,type="<f8",start=-4,step=.125,repeat=nx,cycle=ny),dict(at=16,type="<f8",start=0,step=1e-3,repeat=nx*ny)])])
emit("mesh-x-only-f8",X.tobytes(),[tab(X.nbytes,8,[dict(type="<f8",start=1.5,step=.25,cycle=nx)])])
n=nx*ny*nz; c=np.arange(n,dtype=np.uint32); # structured cells: id, i, j, k, flag
dt=np.dtype([("id","<u8"),("i","<u2"),("j","<u2"),("k","<u4"),("m","S4"),("t","<f4")]); a=np.zeros(n,dt)
a["id"]=np.arange(n)+10**12; a["i"]=c%nx; a["j"]=c//nx%ny; a["k"]=c//(nx*ny); a["m"]=b"CELL"; a["t"]=np.float32(20)+np.float32(.5)*(c//nx%ny).astype(np.float32)
tpl=bytearray(24); tpl[16:20]=b"CELL"
emit("cells-struct",a.tobytes(),[tab(a.nbytes,24,[dict(at=0,type="<u8",start=10**12,step=1),dict(at=8,type="<u2",step=1,cycle=nx),dict(at=10,type="<u2",step=1,repeat=nx,cycle=ny),dict(at=12,type="<u4",step=1,repeat=nx*ny),dict(at=20,type="<f4",start=20,step=.5,repeat=nx,cycle=ny)],tpl)])
pat=bytes((i*131+(i>>3))&255 for i in range(1000)); emit("pattern",pat*(N//200)+pat[:77],[tab(1000*(N//200)+77,1000,[],pat)])
# seekable generators, from bit_generator.state
M=N*8+5
g=np.random.default_rng(seed); r=pcg(g); emit("numpy-pcg64-bytes",g.bytes(M),[rnd(M,r)])
g=np.random.default_rng(seed+1); r=pcg(g,**{"as":"<f8"}); a=g.random(N); b,h=npy(a); emit("numpy-pcg64-f8",b,[lit(h),rnd(a.nbytes,r)])
g=np.random.default_rng(seed+2); r=pcg(g,**{"as":"<f4"}); a=g.random(N,dtype=np.float32); emit("numpy-pcg64-f4",a.tobytes(),[rnd(a.nbytes,r)])
g=np.random.default_rng(seed+3); r=pcg(g,**{"as":"<f8","low":-2.5,"scale":2.5+7.1}); a=g.uniform(-2.5,7.1,N); emit("numpy-pcg64-uniform",a.tobytes(),[rnd(a.nbytes,r)])
g=np.random.default_rng(seed+4); r=pcg(g); a=g.integers(0,256,M,dtype=np.uint8); emit("numpy-pcg64-u1",a.tobytes(),[rnd(M,r)])
g=np.random.Generator(np.random.PCG64DXSM(seed)); r=pcg(g,"pcg64dxsm"); emit("numpy-dxsm-bytes",g.bytes(M),[rnd(M,r)])
g=np.random.Generator(np.random.Philox(seed)); r=phil(g); emit("numpy-philox-bytes",g.bytes(M),[rnd(M,r)])
g=np.random.Generator(np.random.Philox(key=5,counter=np.array([2**64-3,2**64-1,2**64-1,9],dtype=np.uint64))); r=phil(g,**{"as":"<f8"}); a=g.random(N); emit("numpy-philox-carry-f8",a.tobytes(),[rnd(a.nbytes,r)])
# mixed container: header, coordinates, field, trailer
g=np.random.default_rng(seed+5); r=pcg(g,**{"as":"<f4"}); f=g.random(nx*ny*nz,dtype=np.float32)
b=b"SIMDUMP1"+struct.pack("<3I",nx,ny,nz)+x.tobytes()+y.tobytes()+z.tobytes()+f.tobytes()+b"END!"
emit("dump-mixed",b,[lit(b[:20]),tab(x.nbytes,8,[dict(type="<f8",start=1.5,step=.25)]),tab(y.nbytes,8,[dict(type="<f8",start=-4,step=.125)]),tab(z.nbytes,8,[dict(type="<f8",start=0,step=1e-3)]),rnd(f.nbytes,r),lit(b"END!")])
# MT19937: CPython and NumPy legacy
R=random.Random(seed); R.random(); st=R.getstate()[1]; emit("py-mt-randbytes",R.randbytes(M-M%4),[rnd(M-M%4,mt(st[:624],st[624]))])
R=random.Random(seed+1); st=R.getstate()[1]; n=min(N,400_000*big); emit("py-mt-random-f8",struct.pack(f"<{n}d",*[R.random() for _ in range(n)]),[rnd(8*n,mt(st[:624],st[624],**{"as":"<f8"}))])
R=np.random.RandomState(seed); st=R.get_state(); a=R.random_sample(N); emit("numpy-mt-f8",a.tobytes(),[rnd(a.nbytes,mt(st[1],st[2],**{"as":"<f8"}))])
R=np.random.RandomState(seed+9); R.bytes(4*1000); st=R.get_state(); b=R.bytes(M+3); emit("numpy-mt-bytes",b,[rnd(len(b),mt(st[1],st[2]))])
R=random.Random(25); st=R.getstate()[1]; k=4*(N//2); s=R.randbytes(3*k); emit("py-mt-stream-r2",s[2*k:],[rnd(k,mt(st[:624],st[624]),skip=2*k)])
# java.util.SplittableRandom
j=tempfile.mkdtemp(); open(j+"/S.java","w").write('import java.util.*;import java.io.*;public class S{public static void main(String[] a)throws Exception{var r=new SplittableRandom(Long.parseLong(a[0]));int n=Integer.parseInt(a[1]);byte[] b=new byte[n];r.nextBytes(b);System.out.write(b);System.out.flush();}}')
b=subprocess.run(["java",j+"/S.java",str(seed),str(M)],capture_output=True,check=True).stdout
emit("java-splittable",b,[rnd(M,dict(generator="splitmix64",state=[seed]))])
open(f"{out}/MANIFEST.tsv","w").writelines("%s\t%d\t%s\n"%m for m in man); print(len(man),"objects",sum(m[1] for m in man))
