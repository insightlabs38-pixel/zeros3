"""Actual producer arrays, numeric type/edge/region oracle for native facts."""
from pathlib import Path
import hashlib,json,sys
import numpy as np,zarr,h5py
from zarr.codecs import BytesCodec,ZstdCodec,GzipCodec
sha=lambda b:hashlib.sha256(b).hexdigest()
src=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
base=np.asarray(zarr.open_array(src/'t5-zstd-base',mode='r')[:],dtype='<f4')
ref=json.loads(Path('/tmp/zs-resume/studies/2832/out/oracle.json').read_text())
assert sha(base.tobytes())==ref['t5-zstd-base']['sha256']
x=base[:513,:19]
with h5py.File('/tmp/zs-resume/studies/2343/fixtures/latest.h5','r') as f:weather=f['air'][:8].ravel()[:513*19].reshape(513,19)
def float_edge(a):
    size=a.dtype.itemsize;u=a.view(f'<u{size}')
    patterns={2:[0,0x8000,1,0x8001,0x7bff,0xfbff,0x7c00,0xfc00,0x7e01],
              4:[0,0x80000000,1,0x80000001,0x7f7fffff,0xff7fffff,0x7f800000,0xff800000,0x7fc00001],
              8:[0,0x8000000000000000,1,0x8000000000000001,0x7fefffffffffffff,0xffefffffffffffff,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000001]}
    u.flat[:9]=patterns[size];return a
arr={}
arr['f16-big']=float_edge(x.astype('<f2'))
arr['f32-shard']=float_edge(x.copy())
arr['f64-shard']=float_edge(x.astype('<f8'))
arr['i16-weather']=weather.astype('<i2')
arr['i64-bits']=x.view('<u4').astype('<i8')*1000000003
arr['i64-bits'].flat[:4]=[-(1<<63),(1<<63)-1,0,-1]
arr['u64-bits']=x.astype('<f8').view('<u8').copy()
arr['u64-bits'].flat[:4]=[(1<<64)-1,0,1,1<<63]
arr['bool-weather']=weather>0
arr['u8-weather']=np.asarray(weather&255,dtype='u1')
def facts(a):
    kind=a.dtype.kind;size=a.dtype.itemsize
    width=8*size;mask=(1<<width)-1;sign=1<<(width-1)
    values=a.astype(a.dtype.newbyteorder('<'),copy=False).view(f'<u{size}').ravel()
    finite=nan=posinf=neginf=pz=nz=coef=0;minbits=maxbits=None;lo=hi=None
    if kind=='f':eb,fb,bias={2:(5,10,15),4:(8,23,127),8:(11,52,1023)}[size];base_exp=2*(1-bias-fb)
    else:base_exp=0
    for v in values:
        v=int(v)
        if kind=='f':
            exp=(v>>fb)&((1<<eb)-1);frac=v&((1<<fb)-1)
            if exp==(1<<eb)-1:
                if frac:nan+=1
                elif v&sign:neginf+=1
                else:posinf+=1
                continue
            finite+=1
            if v&~sign==0:
                if v&sign:nz+=1
                else:pz+=1
            order=(~v&mask) if v&sign else v|sign
            m=frac+(1<<fb if exp else 0);coef+=m*m<<(2*max(exp-1,0))
        else:
            finite+=1
            if v==0:pz+=1
            n=v-(1<<width) if kind=='i' and v&sign else v
            order=n;coef+=n*n
        if lo is None or order<lo:lo=order;minbits=v
        if hi is None or order>hi:hi=order;maxbits=v
    return dict(elements=len(values),finite=finite,nan=nan,positive_inf=posinf,negative_inf=neginf,positive_zero=pz,negative_zero=nz,
                min_bits='' if minbits is None else format(minbits,f'0{size*2}x'),max_bits='' if maxbits is None else format(maxbits,f'0{size*2}x'),
                norm_coefficient_hex=format(coef,'x'),norm_exponent=base_exp)
regions={'whole':(slice(None),slice(None)),'strided':(slice(1,511,3),slice(2,19,4)),'empty':(slice(0,0),slice(None))}
result={}
for name,a in arr.items():
    path=out/name
    codec=[] if name=='u64-bits' else [GzipCodec(level=3)] if name=='f16-big' or name=='i16-weather' else [ZstdCodec(level=3)]
    endian='big' if name in ('f16-big','i16-weather','i64-bits') else 'little'
    shards=(256,16) if 'shard' in name else None
    z=zarr.create_array(store=str(path),data=a,chunks=(128,8),shards=shards,compressors=codec,serializer=BytesCodec(endian=endian),fill_value=False if a.dtype.kind=='b' else 0,overwrite=True)
    read=np.asarray(zarr.open_array(path,mode='r')[:])
    assert np.array_equal(read.view(f'u{a.dtype.itemsize}'),a.view(f'u{a.dtype.itemsize}'))
    files=[]
    for f in sorted(path.rglob('*')):
        if f.is_file():files.append(dict(path=str(f.relative_to(path)),bytes=f.stat().st_size,sha256=sha(f.read_bytes())))
    result[name]=dict(dtype=str(a.dtype),files=files,regions={n:facts(read[idx]) for n,idx in regions.items()})
huge={}
for name,part,total in [('whole',base[:256,:],(1<<25)*32),('strided',base[:256:2,:32:2],(1<<24)*16)]:
    pair=np.concatenate([part,part],axis=0);d=facts(pair)
    missing=total-d['elements'];fill=facts(np.array([3.5],dtype='<f4'))
    d['elements']+=missing;d['finite']+=missing
    d['norm_coefficient_hex']=format(int(d['norm_coefficient_hex'],16)+missing*int(fill['norm_coefficient_hex'],16),'x')
    for k,op in [('min_bits',min),('max_bits',max)]:
        a=np.asarray(int(d[k],16),dtype='<u4').view('<f4').item()
        d[k]=format(int(np.asarray(op(a,3.5),dtype='<f4').view('<u4')),'08x')
    huge[name]=d
result['huge-f32']=dict(dtype='float32',files=[],regions=huge)
print(json.dumps(result,sort_keys=True,indent=2))
