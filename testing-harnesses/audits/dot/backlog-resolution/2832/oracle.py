"""Independent exact binary32 facts of actual external arrays."""
from pathlib import Path
import hashlib,json,sys
import numpy as np,zarr
src=Path(sys.argv[1]);manifest=json.loads((src.parent/'manifest.json').read_bytes())
def facts(a):
    bits=np.asarray(a,dtype='<f4').view('<u4').ravel()
    exp=(bits>>23)&255;frac=bits&0x7fffff;sign=bits>>31;finite=exp!=255
    coeff=0
    for e in np.unique(exp[finite]):
        m=frac[exp==e].astype(np.uint64)
        if e:m+=1<<23
        # A 4,096-row sum of squared binary32 mantissas fits uint64.
        val=sum(int(np.sum(x*x,dtype=np.uint64)) for x in np.array_split(m,max(1,(len(m)+4095)//4096)))
        coeff+=val<<(2*max(int(e)-1,0))
    f=bits[finite].view('<f4')
    nz=int(np.sum(bits==0x80000000));pz=int(np.sum(bits==0))
    minbits=maxbits=0
    if len(f):
        lo=np.min(f);hi=np.max(f)
        minbits=int(np.asarray(lo,dtype='<f4').view('<u4'));maxbits=int(np.asarray(hi,dtype='<f4').view('<u4'))
        if lo==0:minbits=0x80000000 if nz else 0
        if hi==0:maxbits=0 if pz else 0x80000000
    return dict(elements=len(bits),finite=int(finite.sum()),nan=int(np.sum((exp==255)&(frac!=0))),positive_inf=int(np.sum((exp==255)&(frac==0)&(sign==0))),negative_inf=int(np.sum((exp==255)&(frac==0)&(sign!=0))),positive_zero=pz,negative_zero=nz,min_bits=minbits,max_bits=maxbits,norm_coefficient=format(coeff,'x'))
result={}
for receipt in manifest:
    name=receipt['name'];p=src/name
    assert hashlib.sha256((p/'zarr.json').read_bytes()).hexdigest()==receipt['metadata_sha256']
    for f in receipt['files']:
        raw=(p/f['path']).read_bytes();assert len(raw)==f['bytes'] and hashlib.sha256(raw).hexdigest()==f['sha256']
    a=zarr.open_array(p,mode='r')[:]
    out=facts(a);out['sha256']=hashlib.sha256(np.asarray(a,dtype='<f4').tobytes()).hexdigest();result[name]=out
base=zarr.open_array(src/'t5-zstd-base',mode='r')[:256,:]
stored=facts(np.concatenate([base,base],axis=0));missing=(1<<25)*32-stored['elements'];fill=facts(np.array([3.5],dtype='<f4'))
stored['elements']+=missing;stored['finite']+=missing
stored['norm_coefficient']=format(int(stored['norm_coefficient'],16)+missing*int(fill['norm_coefficient'],16),'x')
for k,op in [('min_bits',min),('max_bits',max)]:
    a=np.asarray(stored[k],dtype='<u4').view('<f4').item();b=3.5
    stored[k]=int(np.asarray(op(a,b),dtype='<f4').view('<u4'))
result['huge-sparse']=stored
print(json.dumps(result,sort_keys=True,indent=2))
