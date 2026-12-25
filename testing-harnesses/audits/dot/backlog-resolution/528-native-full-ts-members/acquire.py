import subprocess,json,hashlib,base64,pathlib,tarfile
D=pathlib.Path('/tmp/zs-ts528-corpus')
versions=['2.1.4','2.1.1','2.0.10','2.0.9','4.3.3','4.3.2','4.0.8','3.9.10']
for v in versions:
    meta=D/(v+'.json')
    subprocess.run(['curl','--fail','--location','--silent','--show-error','--max-time','45','--output',str(meta),'https://registry.npmjs.org/typescript/'+v],check=True)
    m=json.loads(meta.read_text());assert m['name']=='typescript' and m['version']==v
    dist=m['dist'];url='https://registry.npmjs.org/typescript/-/typescript-'+v+'.tgz';assert dist['tarball']==url
    f=D/(v+'.tgz')
    subprocess.run(['curl','--fail','--location','--silent','--show-error','--max-time','100','--output',str(f),url],check=True)
    raw=f.read_bytes()
    # Official registry older versions may publish SHA-1 as well as SHA-512.
    integrity=dist.get('integrity','')
    if integrity.startswith('sha512-'):assert base64.b64encode(hashlib.sha512(raw).digest()).decode()==integrity[7:]
    else:assert dist.get('shasum')==hashlib.sha1(raw).hexdigest()
    n=total=0
    with tarfile.open(f,'r:gz') as t:
        seen=set()
        for a in t:
            if not a.isfile():continue
            assert a.name.startswith('package/') and '..' not in pathlib.PurePosixPath(a.name).parts
            assert a.name not in seen;seen.add(a.name)
            n+=1;total+=a.size
            assert n<=10000 and total<=200*2**20
    print(v,len(raw),n,total,hashlib.sha256(raw).hexdigest(),integrity or ('sha1:'+dist['shasum']),url,flush=True)
