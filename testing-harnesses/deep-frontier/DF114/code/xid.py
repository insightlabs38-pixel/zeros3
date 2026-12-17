# xid.py: logical identity of jetty-home tar.gz vs zip (file contents by sha256; not a store measurement)
import sys, tarfile, zipfile, hashlib, zlib
D=(sys.argv[1] if len(sys.argv) > 1 else '/tmp/claude-0/s/221257025015/scratchpad/f114/data/raw').rstrip('/') + '/'  # fetch114.py DATA/raw
def tarents(p):
    out={}
    with tarfile.open(p,'r:gz') as t:
        for m in t:
            if m.isfile(): out[m.name]=t.extractfile(m).read()
    return out
def zipents(p):
    out={}; meta=0; stored=0
    with zipfile.ZipFile(p) as z:
        for i in z.infolist():
            if not i.is_dir(): out[i.filename]=z.read(i); stored+=i.compress_size
    return out, stored
sets={}
for v in ['12.0.41','12.0.42']:
    t=tarents(D+f'h-jetty/{v}-jetty-home-{v}.tar.gz'); z,zs=zipents(D+f'h-xfmt/{v}-jetty-home-{v}.zip')
    th={hashlib.sha256(b).hexdigest():len(b) for b in t.values()}; zh={hashlib.sha256(b).hexdigest():len(b) for b in z.values()}
    same=sum(1 for k in t if k in z and t[k]==z[k])
    print(f'{v}\ttar_files={len(t)}\tzip_files={len(z)}\tsame_name_same_bytes={same}\ttar_raw={sum(th.values())}\tzip_raw={sum(zh.values())}\tunion_raw={sum({**th,**zh}.values())}\tzip_member_compressed={zs}\tjar_files={sum(1 for k in t if k.endswith(".jar"))}\tjar_raw={sum(len(b) for k,b in t.items() if k.endswith(".jar"))}')
    sets[v]=(th,zh)
a,b=sets['12.0.41'],sets['12.0.42']
u41={**a[0],**a[1]}; u42={**b[0],**b[1]}
new42={k:n for k,n in u42.items() if k not in u41}
print(f'cross-version\tunique_raw_41={sum(u41.values())}\tnew_raw_in_42={sum(new42.values())}\tnew_files_in_42={len(new42)}')
