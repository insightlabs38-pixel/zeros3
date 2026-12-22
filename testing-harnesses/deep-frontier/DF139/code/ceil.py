import sys,numpy as np,zlib,zstandard,time
from pcodec import standalone,ChunkConfig
f,dt=sys.argv[1:3]; b=open(f,'rb').read(); R=65536
off=int(sys.argv[3]) if len(sys.argv)>3 else 0
recs=[b[i:i+R] for i in range(off,len(b)-R+1,R)]; recs=recs[::max(1,len(recs)//24)]
n=sum(map(len,recs)); w=np.dtype(dt).itemsize; z=zstandard.ZstdCompressor(19)
def sh(r): return np.frombuffer(r,np.uint8).reshape(-1,w).T.tobytes()
def p(r):
    a=np.frombuffer(r,dt); a=a.astype(a.dtype.newbyteorder('=')) 
    return len(standalone.simple_compress(a,ChunkConfig(compression_level=8)))
print("%-22s zlib6 %.3f zstd19 %.3f shuf+zstd19 %.3f pco8 %.3f"%(f.split('/')[-1],sum(len(zlib.compress(r,6)) for r in recs)/n,sum(len(z.compress(r)) for r in recs)/n,sum(len(z.compress(sh(r))) for r in recs)/n,sum(map(p,recs))/n))
