# DF136 held-out set, written before any engine code existed and run only after the freeze: producers, edits, inserted data and
# seeds that development did not use. heldset.py OUT, same layout as devset.py.
import numpy as np, json, base64, hashlib, sys, os, io, subprocess, tempfile, random, glob, struct
out=sys.argv[1]; os.makedirs(out,exist_ok=True); man=[]
b64=lambda b: base64.b64encode(bytes(b)).decode()
lit=lambda b: {"literal":b64(b)}
tab=lambda n,row,fields,**k: {"bytes":n,"table":{"row":row,"fields":fields},**k}
rnd=lambda n,r,**k: {"bytes":n,"random":r,**k}
def emit(name,segs,*vs,kind="src"):
    if segs is not None: json.dump({"segments":segs},open(f"{out}/{name}.json","w"))
    for i,d in enumerate(vs):
        d=bytes(d); open(f"{out}/{name}.v{i}.bin","wb").write(d); man.append((f"{name}.v{i}",len(d),hashlib.sha256(d).hexdigest(),name if segs is not None else "-",kind))
t=tempfile.mkdtemp(); E=random.Random("df136 held out")
docs=b"".join(open(f,"rb").read() for f in sorted(glob.glob("/usr/share/common-licenses/*")) if not os.path.islink(f)); so=open(sorted(glob.glob("/usr/lib/x86_64-linux-gnu/libstdc++.so.6*"))[-1],"rb").read()
# 1 Java: SplittableRandom doubles, every 250th sample replaced by a sensor reading, three gaps cut out
open(t+"/S.java","w").write("""import java.util.*;import java.nio.*;public class S{public static void main(String[] a){var r=new SplittableRandom(4242L);var q=new Random(5);int n=1700001;var b=ByteBuffer.allocate(8*n).order(ByteOrder.LITTLE_ENDIAN);
for(int i=0;i<n;i++){double d=r.nextDouble();if(q.nextInt(250)==0)d=Math.rint(q.nextGaussian()*100)/8;b.putDouble(d);}System.out.write(b.array(),0,8*n);System.out.flush();}}""")
b=subprocess.run(["java",t+"/S.java"],capture_output=True,check=True).stdout
emit("java-sensor",[rnd(len(b),{"generator":"splitmix64","state":[4242],"as":"<f8"})],b[:3_000_000]+b[3_100_000:7_000_008]+b[7_000_808:12_000_000]+b[12_900_000:])
# 2 Go: PCG words with records patched in by a load generator: 64-byte headers every 4 KiB
open(t+"/g.go","w").write('package main\nimport ("bufio";"encoding/binary";"fmt";"math/rand/v2";"os")\nfunc main(){r:=rand.New(rand.NewPCG(31,7));w:=bufio.NewWriter(os.Stdout);b:=make([]byte,4096);for i:=range 3000{for j:=0;j<4096;j+=8{binary.LittleEndian.PutUint64(b[j:],r.Uint64())};copy(b,fmt.Sprintf("BLK %010d len=4096 host=load-%02d gen=pcg ok              ",i,i%7));w.Write(b)};w.Flush()}')
b=subprocess.run(["go","run",t+"/g.go"],capture_output=True,check=True,env={**os.environ,"GO111MODULE":"off"}).stdout
emit("go-blocks",[rnd(len(b),dict(generator="gopcg",state=[str(31<<64|7)]))],b)
# 3 node: a time axis that a clock correction shifts by one ulp here and there, with a resync jump
b=subprocess.run(["node","-e","const n=1250000,a=new Float64Array(n);for(let i=0;i<n;i++)a[i]=100+i*0.001;const u=new BigInt64Array(a.buffer);let s=9;for(let i=0;i<n;i++){s=(s*1103515245+12345)%2147483648;if(s%40==0)u[i]+=1n;}for(let i=900000;i<900500;i++)a[i]=NaN;process.stdout.write(Buffer.from(a.buffer))"],capture_output=True,check=True).stdout
emit("js-clock",[tab(len(b),8,[dict(type="<f8",start=100,step="0.001")])],b)
# 4 NumPy PCG64DXSM float32 weights, magnitude-pruned (30% zeros): dense
g=np.random.Generator(np.random.PCG64DXSM(77)); s=g.bit_generator.state["state"]; a=g.random(2_500_000,dtype=np.float32); r=dict(generator="pcg64dxsm",state=[hex(s["state"])],inc=hex(s["inc"]),**{"as":"<f4"})
p=a.copy(); p[p<.3]=0; emit("pruned-f4",[rnd(a.nbytes,r)],p.tobytes())
# 5 point records: described index and grid position, measured intensity (int16) and class label (uint8) of an authentic picture-like field
n=600_000; dt=np.dtype([("x","<f4"),("y","<f4"),("i","<i2"),("c","u1"),("f","u1"),("n","<u4")]); c=np.zeros(n,dt); q=np.arange(n)
c["x"]=np.float32(0)+np.float32(.5)*(q%800).astype("<f4"); c["y"]=np.float32(-10)+np.float32(.5)*(q//800).astype("<f4"); c["n"]=q
v=np.frombuffer((so*2)[:n],"u1"); c["i"]=np.convolve(v,np.ones(9)/9,"same").astype("<i2"); c["c"]=np.digitize(c["i"],[20,60,120,200])
emit("points-measured",[tab(c.nbytes,16,[dict(at=0,type="<f4",start=0,step=.5,cycle=800),dict(at=4,type="<f4",start=-10,step=.5,repeat=800),dict(at=12,type="<u4",step=1)])],c.tobytes())
# 6 NumPy Philox workers' shards, re-cut and interleaved with authentic library code
seg=[];st=[]
for w in range(3):
    g=np.random.Generator(np.random.Philox(1234).jumped(w)); q=g.bit_generator.state; k=sum(int(x)<<(64*i) for i,x in enumerate(q["state"]["counter"]))+1
    seg.append(rnd(3_000_000,dict(generator="philox4x64",state=[hex(k>>(64*i)&(2**64-1)) for i in range(4)],key=[hex(int(x)) for x in q["state"]["key"]]))); st.append(g.bytes(3_000_000))
b=b""
for k in range(40):
    w=E.randrange(3); at=E.randrange(0,2_700_000); b+=st[w][at:at+E.randrange(1000,300_000)]; s=E.randrange(0,len(so)-50_000); b+=so[s:s+E.randrange(10,30_000)]
emit("shards-code",seg,b)
# 7 CPython MT19937 load file, five versions: appends, a deleted span, sparse stamps; and the same program over opaque bytes
def history(x,more):
    vs=[]; x=bytearray(x)
    for v in range(5):
        vs.append(bytes(x))
        for _ in range(60): at=E.randrange(len(x)-40); x[at:at+16]=b"stamp%03d%08d"%(v,E.randrange(10**8))
        at=E.randrange(len(x)-9000); del x[at:at+E.randrange(100,8000)]; at=E.randrange(len(x)); s=E.randrange(len(docs)-9000); x[at:at]=docs[s:s+E.randrange(500,9000)]
        x+=more[v*400_000:(v+1)*400_000]
    return vs
R=random.Random("held load"); st=R.getstate()[1]; b=R.randbytes(8_000_000); m=R.randbytes(2_000_000)
emit("py-load",[rnd(10_000_000,dict(generator="mt19937",state=list(st[:624]),pos=st[624]))],*history(b,m))
emit("ctl-load",None,*history(os.urandom(8_000_000),os.urandom(2_000_000)),kind="ctl")
# 8 C: a table written as big-endian doubles where every 1000th row is a checksum of the rows before it
open(t+"/c.c","w").write("""#include <stdio.h>
#include <stdint.h>
#include <string.h>
int main(){uint64_t h=1469598103934665603ULL;for(long i=0;i<1200000;i++){double x=3.0+(double)i*0.25;uint64_t u;memcpy(&u,&x,8);h=(h^u)*1099511628211ULL;if(i%1000==999)u=h;u=__builtin_bswap64(u);fwrite(&u,8,1,stdout);}return 0;}""")
subprocess.run(["gcc","-O2","-ffp-contract=off","-o",t+"/c",t+"/c.c"],check=True); b=subprocess.run([t+"/c"],capture_output=True,check=True).stdout
emit("c-checksums",[tab(len(b),8,[dict(type=">f8",start=3,step=.25)])],b)
# controls: a described stream xored with a key stream, a shuffle of its elements, a library with a wrong table claim, a small file
g=np.random.default_rng(1); s=g.bit_generator.state["state"]; r=dict(generator="pcg64",state=[hex(s["state"])],inc=hex(s["inc"])); w=np.frombuffer(g.bytes(8_000_000),"<u8")
emit("ctl-xored",[rnd(w.nbytes,r)],(w^np.frombuffer(os.urandom(w.nbytes),"<u8")).tobytes(),kind="ctl")
emit("ctl-shuffled",[rnd(w.nbytes,r)],np.random.default_rng(2).permutation(w).tobytes(),kind="ctl")
emit("ctl-library",[tab(len(so),8,[dict(type="<u8",step=1)])],so,kind="ctl")
b=bytearray(w[:2000].tobytes()); b[500:520]=b"hand edited by a user"[:20]; emit("small-edit",[rnd(len(b),r)],b)
open(f"{out}/MANIFEST.tsv","w").writelines("%s\t%d\t%s\t%s\t%s\n"%m for m in man); print(len(man),"objects",sum(m[1] for m in man))
