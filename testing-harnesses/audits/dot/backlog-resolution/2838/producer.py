"""Actual complex spectra with exact component and finite-pair norm oracles."""
from pathlib import Path
import hashlib,json,sys
import numpy as np,zarr,h5py
from zarr.codecs import BytesCodec,ZstdCodec,GzipCodec
sha=lambda b:hashlib.sha256(b).hexdigest()
out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
source=Path('/tmp/zs-resume/studies/2343/fixtures/latest.h5')
assert sha(source.read_bytes())=='4e566b414a5a77b257e5c0257691fd5d94d95463fe9827f98105142930b7e1e6'
with h5py.File(source,'r') as f:weather=f['air'][:16].astype(np.float64)
spectrum=np.fft.rfft2(weather,axes=(-2,-1))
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
def complexfacts(a):
    shape=a.shape;real=a.real;imag=a.imag
    finite=np.isfinite(real)&np.isfinite(imag)
    nan=np.isnan(real)|np.isnan(imag)
    inf=(~nan)&(np.isinf(real)|np.isinf(imag))
    rf=facts(real);im=facts(imag)
    r=facts(real[finite]);i=facts(imag[finite])
    return dict(elements=a.size,finite_pairs=int(finite.sum()),nan_pairs=int(nan.sum()),infinite_pairs=int(inf.sum()),
                real=rf,imag=im,finite_pair_norm_coefficient_hex=format(int(r['norm_coefficient_hex'],16)+int(i['norm_coefficient_hex'],16),'x'),norm_exponent=r['norm_exponent'])
result={}
for dtype,name,encoder,endian,shards in [('complex64','c64-gzip-big',[GzipCodec(level=3)],'big',None),('complex128','c128-shard',[ZstdCodec(level=3)],'little',(8,16,18))]:
    a=np.asarray(spectrum,dtype=dtype).copy()
    # Actual spectral data except these controlled exact IEEE pairs.
    components=a.view(f'<f{a.dtype.itemsize//2}').reshape(-1,2)
    components[0]=[np.nan,1];components[1]=[np.inf,-np.inf];components[2]=[-0.0,0.0];components[3]=[0.0,-0.0]
    path=out/name
    zarr.create_array(store=str(path),data=a,chunks=(4,8,9),shards=shards,compressors=encoder,serializer=BytesCodec(endian=endian),fill_value=0j,overwrite=True)
    b=np.asarray(zarr.open_array(path,mode='r')[:])
    assert np.array_equal(b.view(f'u{a.dtype.itemsize//2}'),a.view(f'u{a.dtype.itemsize//2}'))
    files=[dict(path=str(f.relative_to(path)),bytes=f.stat().st_size,sha256=sha(f.read_bytes())) for f in sorted(path.rglob('*')) if f.is_file()]
    result[name]=dict(dtype=dtype,files=files,regions={'whole':complexfacts(b),'strided':complexfacts(b[1:15:2,1:25:3,2:27:4]),'empty':complexfacts(b[:0])})
print(json.dumps(result,indent=2,sort_keys=True))
