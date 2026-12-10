from pathlib import Path
import hashlib
import subprocess
import tarfile

m=Path(__file__).resolve().parent
cfg=[v.split('\t') for v in (m/'inputs.tsv').read_text().splitlines()]
suffixes={'.c','.h','.md','.sh','.py','.rs','.go','.txt','.conf','.lua'}
for family in ("curl","jq","nginx"):
    repo=m/'tmp'/family
    repo.mkdir(exist_ok=True)
    subprocess.run(['git','-C',repo,'init','-q','--object-format=sha1'],check=True)
    git=['git','-C',repo]
    requests={}
    with subprocess.Popen(git+['fast-import','--quiet','--done'],stdin=subprocess.PIPE) as proc:
        assert proc.stdin is not None
        for f,owner,tag,pin in cfg:
            if f!=family:continue
            count=added=0
            with tarfile.open(m/'archives'/f'{tag}.tar.gz','r:gz') as arc:
                entries=sorted(arc.getmembers(),key=lambda e:e.name)
                for e in entries:
                    path=e.name.split('/',1)[-1]
                    if not e.isfile() or not 512<=e.size<=128<<10 or Path(path).suffix not in suffixes:
                        continue
                    if '\n' in path or '\r' in path:
                        raise ValueError(path)
                    payload=arc.extractfile(e).read()
                    assert len(payload)==e.size
                    dig=hashlib.sha1(b'blob '+str(len(payload)).encode()+b'\0'+payload).hexdigest()
                    count+=1
                    if dig in requests:continue
                    added+=1
                    requests[dig]=path
                    proc.stdin.write(f'blob\ndata {len(payload)}\n'.encode()+payload+b'\n')
            print("archive",family,tag,pin,count,added)
        proc.stdin.write(b'done\n')
        proc.stdin.close()
        if proc.wait():raise RuntimeError("fast-import failed")
    argv=git+['pack-objects','--stdout','--window=32','--depth=32','--threads=1','--no-reuse-delta','--no-reuse-object']
    request=''.join(f'{digest} {path}\n' for digest,path in requests.items()).encode()
    for form in ('ofs','ref'):
        pack=m/'fixtures'/f'natural-{family}-{form}.pack'
        with pack.open('wb') as f:
            subprocess.run(argv+(['--delta-base-offset'] if form=='ofs' else []),input=request,stdout=f,check=True)
        verified=subprocess.check_output(git+['index-pack','--strict',str(pack)],text=True).strip()
        print("fixture",family,form,len(requests),pack.stat().st_size,hashlib.sha256(pack.read_bytes()).hexdigest(),verified)
