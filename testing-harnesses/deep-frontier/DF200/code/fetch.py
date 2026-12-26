import json,sys,urllib.request,zipfile,tarfile,os,subprocess,concurrent.futures as cf
# fetch.py OUT PKG V1 V2 ...: unpack the pure or linux wheel of each release under OUT/NN
out,pkg,vs=sys.argv[1],sys.argv[2],sys.argv[3:]
def one(a):
    i,v=a
    j=json.load(urllib.request.urlopen(f"https://pypi.org/pypi/{pkg}/{v}/json"))
    u=[x for x in j["urls"] if x["packagetype"]=="bdist_wheel" and ("none-any" in x["filename"] or "cp312-manylinux" in x["filename"] and "x86_64" in x["filename"])][0]
    f=f"/tmp/lab/dl/{u['filename']}"
    if not os.path.exists(f): urllib.request.urlretrieve(u["url"],f)
    d=f"{out}/{i:02d}"; os.makedirs(d,exist_ok=True)
    zipfile.ZipFile(f).extractall(d)
    img=f"{out}/{i:02d}.img"
    subprocess.run(f"truncate -s 400M {img}.t && E2FSPROGS_FAKE_TIME=1700000000 mke2fs -q -t ext4 -U 11111111-2222-3333-4444-555555555555 -E hash_seed=11111111-2222-3333-4444-555555555555,lazy_itable_init=0 -O ^has_journal -d {d} {img}.t && mv {img}.t {img}",shell=True,check=True)
    subprocess.run(f"tar --sort=name --mtime=@1700000000 --owner=0 --group=0 -cf {out}/{i:02d}.tar -C {d} .",shell=True,check=True)
    return i,u["filename"]
with cf.ThreadPoolExecutor(4) as e: print(list(e.map(one,enumerate(vs))))
