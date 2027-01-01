import h5py,sys,struct,numpy as np
src,out,n,q=sys.argv[1],sys.argv[2],int(sys.argv[3]),int(sys.argv[4])
f=h5py.File(src,'r')
def w(name,a):
    a=np.ascontiguousarray(a,dtype='<f4')
    with open(name,'wb') as o: o.write(struct.pack('<II',*a.shape)); o.write(a.tobytes())
tr=f['train']; w(out+'.base',tr[:n]); w(out+'.query',f['test'][:q]); print(tr.shape)
