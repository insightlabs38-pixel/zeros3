"""Real weather 20k-cell Zarr v3, external exact regional facts."""
from pathlib import Path
import hashlib,json,sys,time
import h5py,numpy as np,zarr
from zarr.codecs import BytesCodec
sha=lambda b:hashlib.sha256(b).hexdigest()
out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
source=Path('/tmp/zs-resume/studies/2343/fixtures/latest.h5')
assert sha(source.read_bytes())=='4e566b414a5a77b257e5c0257691fd5d94d95463fe9827f98105142930b7e1e6'
with h5py.File(source,'r') as f:expected=f['air'][:]
assert expected.shape==(2920,25,53) and expected.dtype==np.dtype('<i2')
zarr.create_array(store=str(out),data=expected,chunks=(8,5,5),compressors=[],serializer=BytesCodec(endian='little'),fill_value=0,overwrite=True)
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
a=zarr.open_array(str(out),mode='r')
actual=a[:];assert np.array_equal(actual,expected)
h=hashlib.sha256();files=0;logical=0
for p in sorted(out.rglob('*')):
    if not p.is_file():continue
    b=p.read_bytes();rel=str(p.relative_to(out));files+=1;logical+=len(b)
    h.update(f'{rel}\t{len(b)}\t{sha(b)}\n'.encode())
regions={'one':(1000,12,24),'tiny':(slice(1000,1008),slice(10,15),slice(20,25)),
         'dispersed':(slice(0,2920,1000),slice(0,25,10),slice(0,53,20)),
         'medium':(slice(1000,1064),slice(None),slice(None)),
         'whole':(slice(None),slice(None),slice(None))}
result={}
for name,idx in regions.items():
    got=np.asarray(a[idx]);want=np.asarray(expected[idx]);assert np.array_equal(got,want)
    result[name]=facts(want)
print(json.dumps(dict(files=files,logical=logical,manifest_sha256=h.hexdigest(),array_sha=sha(actual.tobytes()),regions=result),sort_keys=True,indent=2))
