import glob,sys,os,numpy as np
S=os.environ['S']; R=[];F=[]
for p in sorted(glob.glob(S+'/out/fit-*')):
    for l in open(p):
        x=l.split()
        if len(x)==16: R.append([float(y) for y in x[1:]]); F.append(p.split('/')[-1].split('-',2)[2])
R=np.array(R);F=np.array(F)
sz,n,dep,nodes,r0,r1,i0,i1,w0,w1,rel,mod,y,wm,wy=R.T
A=np.c_[np.ones(len(R)),nodes,r0+r1,(i0+i1)/1e3,(w0+w1)/1e3,rel>0,rel]
names='fixed node rec KBinfl KBraw relany relrec'.split()
held=np.isin(F,['tekton-crd','tfjscore-flavours','vue-dist','awssdk-s3'])
def fit(m,cols,y=y):
    w=1/np.maximum(y,150); X=A[:,cols]*w[:,None]; 
    act=list(range(len(cols))); 
    while True:
        c,*_=np.linalg.lstsq(X[m][:,act],(y*w)[m],rcond=None)
        if (c>=0).all(): break
        act.pop(int(np.argmin(c)))
    out=np.zeros(len(cols)); out[act]=c; return out
err=lambda f,m: (np.sqrt(np.mean(np.log(np.maximum(f,50)/y)[m]**2)),np.median((f/y)[m]))
print(len(R),'reads; current model rms log err, median ratio: train %.2f %.2f held %.2f %.2f'%(err(mod,~held)+err(mod,held)))
for cols in ([0,1,2,3,4,5],[0,1,2,3,4,6],[0,1,2,3,4,5,6]):
    c=fit(~held,cols); f=A[:,cols]@c
    print(' '.join('%s=%.1f'%(names[k],v) for k,v in zip(cols,c)),'| train %.2f %.2f held %.2f %.2f'%(err(f,~held)+err(f,held)))
    c=fit(held|~held,cols); print('   all:',' '.join('%s=%.1f'%(names[k],v) for k,v in zip(cols,c)))
nr=rel==0
print('no relative records: model/measured by depth and size'); 
for d in (0,1,2):
    for k in (4096,65536):
        for q,m in(('plain',(rel==0)),('rel',rel>0)):
            z=m&(dep==d)&(n==k)
            if z.sum()>4: print(' d%d %dK %-5s n%4d model %5.0f measured %5.0f (median %5.0f)'%(d,k/1024,q,z.sum(),mod[z].mean(),y[z].mean(),np.median(y[z])))
B=np.c_[np.ones(len(R)),wm,rel>0,(rel>0)*sz/1e3]; w=1/np.maximum(wy,300); m=n==4096
c,*_=np.linalg.lstsq((B*w[:,None])[m],(wy*w)[m],rcond=None); print('whole us = %.0f + %.2f model + %.0f if relative + %.2f/KB relative'%tuple(c))
