import numpy as np, netCDF4, h5py
def bits(r,w):  # bins as the codec makes them: class entropy per 4096-block + raw bits
    r=r.astype(np.int64).ravel()[:4096*200]; r=r[:len(r)//4096*4096].reshape(-1,4096)
    z=np.where(r<0,~r,r); c=np.zeros(r.shape,int); nz=z>0; c[nz]=np.floor(np.log2(z[nz].astype(float))).astype(int)+1
    t=0
    for b in c: 
        h=np.bincount(b); p=h[h>0]/4096; t+=-(p*np.log2(p)).sum()+b.mean()
    return t/len(c)
def screen(n,a,w,lags):  # a: time,y,x ints
    T=a.shape[0]; out={}
    lor=lambda d: d[...,1:,1:]-d[...,:-1,1:]-d[...,1:,:-1]+d[...,:-1,:-1]
    dx=lambda d: d[...,1:,1:]-d[...,1:,:-1]
    out['dx']=bits(dx(a[max(lags):]),w); out['lorenzo2d']=bits(lor(a[max(lags):]),w)
    for l in lags:
        d=a[max(lags):]-a[max(lags)-l:T-l]
        out[f't{l}']=bits(d,w); out[f't{l}+dx']=bits(dx(d),w); out[f't{l}+lor']=bits(lor(d),w)
    print(n,a.shape,{k:round(v,2) for k,v in out.items()},'of',w)
def fl(a): u=a.astype('<f4').view('<u4').astype(np.int64); return np.where(u>>31,0x7fffffff-u,u)
s=netCDF4.Dataset('data/dl/sst.nc'); s.set_auto_maskandscale(False); screen('sst int16',s['sst'][-60:].astype(np.int64),16,[1,12])
for n,v in(('air','air'),('gpcp','precip')): screen(n+' f4',fl(h5py.File(f'data/dl/{n}.nc')[v][-100:]),32,[1,12])
