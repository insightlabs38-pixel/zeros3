import sys,os,gzip,tarfile,shutil
d,o=sys.argv[1:3]
for f in 'spk argo eeg nifti sift minilm traj cifar control'.split(): os.makedirs(f"{o}/{f}",exist_ok=True)
c=lambda n,f: shutil.copy(f"{d}/{n}",f"{o}/{f}/")
c("de440s.bsp","spk"); c("argo.nc","argo"); c("sift_query.fvecs","sift"); c("minilm.safetensors","minilm")
for r in "123": c(f"S001R0{r}.edf","eeg")
open(f"{o}/nifti/zstat1.nii","wb").write(gzip.open(f"{d}/zstat1.nii.gz").read())
t=tarfile.open(f"{d}/mdat.tgz")
for m in t:
    if m.isfile() and m.size>40000 and m.name.rsplit(".",1)[-1] in("dcd","trr","ncdf","nc"): open(f"{o}/traj/{os.path.basename(m.name)}","wb").write(t.extractfile(m).read())
t=tarfile.open(f"{d}/cifar.tgz","r|gz")
for m in t:
    if m.name.endswith("data_batch_1.bin") or m.name.endswith("data_batch_2.bin"):
        open(f"{o}/cifar/{os.path.basename(m.name)}","wb").write(t.extractfile(m).read()); break
