import pathlib,io,zipfile,hashlib,json,sys,gzip,struct,numpy as np
base=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(exist_ok=True)
h=base/'zs-har3332/har.zip';raw=h.read_bytes();assert hashlib.sha256(raw).hexdigest()=='c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031';z=zipfile.ZipFile(io.BytesIO(raw));z=zipfile.ZipFile(io.BytesIO(z.read('UCI HAR Dataset.zip')));train=z.read('UCI HAR Dataset/train/X_train.txt');assert hashlib.sha256(train).hexdigest()=='9c1246099c8d5463779eec5a3845cc3898df9d8c715441ab2a1232d4421fc42f';data=np.loadtxt(io.BytesIO(train));assert data.shape==(7352,561);x=data[np.linspace(0,len(data)-1,2048,dtype='i4')]
fashion=(base/'zs-fashion3319/t10k-images-idx3-ubyte.gz').read_bytes();assert hashlib.sha256(fashion).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';r=gzip.decompress(fashion);assert struct.unpack('>IIII',r[:16])==(2051,10000,28,28)
result=[]
for name,a in [('fashion-u8',np.frombuffer(r,dtype='u1',offset=16).reshape(10000,784)[:4096]),('HAR-f32',x.astype('<f4')),('HAR-f64',x.astype('<f8'))]:
 b=a.tobytes();p=dest/(name+'.raw');p.write_bytes(b);result.append(dict(name=name,file=p.name,rows=a.shape[0],dimension=a.shape[1],bytes=len(b),sha=hashlib.sha256(b).hexdigest()))
print(json.dumps(result,indent=2))
