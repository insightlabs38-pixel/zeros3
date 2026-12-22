import sys,gzip,tarfile,numpy as np,h5py,os
d,o=sys.argv[1:3]; R=lambda n:open(f"{d}/{n}","rb").read()
for n in("N37W122","N46E007"): open(f"{o}/dem/{n}.hgt","wb").write(gzip.decompress(R(n+".hgt.gz")))
t=tarfile.open(f"{d}/yesno.tgz")
for m in t:
    b=os.path.basename(m.name)
    if b.endswith(".wav") and not b.startswith("._"): open(f"{o}/wav/{b}","wb").write(t.extractfile(m).read())
for n,v in(("air","air"),("gpcp","precip")): np.save(f"{o}/ocean/{n}.npy",h5py.File(f"{d}/{n}.nc")[v][-400:].astype('<f4'))
g=np.frombuffer(R("glove.part")[:16000000],'<f4').reshape(-1,25); np.save(f"{o}/vec/glove.npy",g); np.save(f"{o}/vec/glove64.npy",g[:60000].astype('<f8'))
