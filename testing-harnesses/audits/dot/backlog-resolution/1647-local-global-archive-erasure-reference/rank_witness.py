from hybrid import *
x=set(random.Random(79).sample(range(K+M),32));a=matrix(16)
r=[r for r in range(M) if K+r not in x];m=sorted(i for i in x if i<K)
print('structurally possible',geom(16,x),'data missing',len(m),'available parity',len(r),'rank',len(independent(a,r,m)))
z=a[np.ix_(r,m)].copy();rank=0
for col in range(len(m)):
    i=next((i for i in range(rank,len(z)) if z[i,col]),None)
    if i is None:continue
    z[[rank,i]]=z[[i,rank]]
    z[rank]=vmul(inv(int(z[rank,col])),z[rank])
    for j in range(rank+1,len(z)):
        if z[j,col]:z[j]^=vmul(int(z[j,col]),z[rank])
    rank+=1
print('independent dense row elimination rank',rank)
assert rank==31
