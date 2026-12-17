import os, sys, tarfile, zipfile
C='/tmp/df109c'
TOOLS=['pkg/tool/linux_amd64/compile','pkg/tool/linux_amd64/link','pkg/tool/linux_amd64/vet','bin/go']
for v in ['1.25.0','1.25.4','1.26.0']:
    d=f'{C}/data/elf/{v}'; os.makedirs(d,exist_ok=True)
    with tarfile.open(f'{C}/gobin/go{v}.linux-amd64.tar.gz') as t:
        for m in t:
            for tool in TOOLS:
                if m.name=='go/'+tool: open(f'{d}/{os.path.basename(tool)}','wb').write(t.extractfile(m).read())
    d=f'{C}/data/pe/{v}'; os.makedirs(d,exist_ok=True)
    with zipfile.ZipFile(f'{C}/gobin/go{v}.windows-amd64.zip') as z:
        for tool in TOOLS:
            n='go/'+tool.replace('linux_amd64','windows_amd64')+'.exe'
            open(f'{d}/{os.path.basename(n)}','wb').write(z.read(n))
for v in ['1.9.0','1.9.1','1.10.0']:
    for p,ext in [('linux_amd64',''),('windows_amd64','.exe')]:
        d=f'{C}/data/tf-{p[:3]}/{v}'; os.makedirs(d,exist_ok=True)
        with zipfile.ZipFile(f'{C}/tf/tf{v}.{p}.zip') as z: open(f'{d}/terraform{ext}','wb').write(z.read('terraform'+ext))
