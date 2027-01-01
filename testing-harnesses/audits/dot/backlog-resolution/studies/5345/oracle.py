import pathlib,json,numpy as np,hashlib
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
X,Q,L=ns['sift'];X=X[:4096]
perm=np.random.default_rng(5342).permutation(len(X));random=np.zeros(len(X),np.int8);random[perm[len(X)//2:]]=1
axis=int(np.argmax(np.var(L,axis=0,dtype=np.float64)));space=np.zeros(len(X),np.int8);space[np.argsort(X[:,axis],kind='stable')[len(X)//2:]]=1
d={'source_sha':hashlib.sha256(X.tobytes()).hexdigest(),'query_sha':hashlib.sha256(Q.tobytes()).hexdigest(),'axis':axis,'random':random.tolist(),'spatial':space.tolist()}
(base/'5345/out/plan.json').write_text(json.dumps(d,separators=(',',':'))+'\n')
print(len(X),len(Q),axis)
