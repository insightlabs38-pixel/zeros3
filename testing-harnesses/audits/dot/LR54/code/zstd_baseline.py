"""Strong block-local comparators with the same catalog/checksum tax as Go."""
import csv, pathlib, random, statistics, sys, time, zlib
import numpy as np
import pyarrow as pa
from collections import Counter

def transform(b,w,mode):
    a=np.frombuffer(b,dtype='<u'+str(w))
    if mode=='xor-bss-zstd':
        d=a.copy();d[1:]^=a[:-1];a=d
    u=a.view('u1').reshape(-1,w)
    if mode=='bitshuffle-zstd':
        # 64 rows per tile confines transpose working set without weakening geometry.
        return b''.join(np.packbits(np.unpackbits(u[i:i+64],axis=1,bitorder='little').T,
             axis=None,bitorder='little').tobytes() for i in range(0,len(u),64))
    if mode in ('bss-zstd','xor-bss-zstd'): return u.T.tobytes()
    return b
def reverse(b,w,mode):
    if mode=='plain-zstd':return b
    n=len(b)//w
    if mode=='bitshuffle-zstd':
        pieces=[]
        for i in range(0,n,64):
            k=min(64,n-i)
            x=np.frombuffer(b[i*w:(i+k)*w],dtype='u1')
            a=np.unpackbits(x,bitorder='little').reshape(w*8,k).T
            pieces.append(np.packbits(a,axis=1,bitorder='little').tobytes())
        return b''.join(pieces)
    a=np.frombuffer(b,dtype='u1').reshape(w,n).T.copy()
    if mode=='xor-bss-zstd': np.bitwise_xor.accumulate(a,axis=0,out=a)
    return a.tobytes()

path=pathlib.Path(sys.argv[1])
c=pa.Codec('zstd',compression_level=3)
W=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
W.writerow('file block mode original_B blocks stored_B point_fetched_avg_B decode_p50_ns decode_p95_ns bit_checked query_checksum'.split())
for p in sorted(path.glob('*.f[36][24]')):
    raw=p.read_bytes()
    w=4 if p.suffix=='.f32' else 8
    for g in (4096,16384,65536):
        blocks=[raw[i:i+g] for i in range(0,len(raw),g)]
        rnd=random.Random(54)
        queries=[rnd.randrange(len(blocks)) for _ in range(128)]
        for mode in ('plain-zstd','bss-zstd','xor-bss-zstd','bitshuffle-zstd'):
            compressed=[]
            for b in blocks:
                z=c.compress(transform(b,w,mode)).to_pybytes()
                assert reverse(c.decompress(z,len(b)).to_pybytes(),w,mode)==b
                compressed.append((z,zlib.crc32(z)))
            ts=[];s=0
            for k in queries:
                z,check=compressed[k]
                at=time.perf_counter_ns()
                if zlib.crc32(z)!=check:raise RuntimeError('checksum')
                b=reverse(c.decompress(z,len(blocks[k])).to_pybytes(),w,mode)
                ts.append(time.perf_counter_ns()-at)
                s=(s+int.from_bytes(b[:w],'little'))%(1<<64)
            W.writerow([p.name,g,mode,len(raw),len(blocks),24+8*len(blocks)+sum(len(z)+5 for z,_ in compressed),
                        sum(len(compressed[k][0])+5 for k in queries)//len(queries),int(statistics.median(ts)), sorted(ts)[int(.95*(len(ts)-1))],len(raw),s])
