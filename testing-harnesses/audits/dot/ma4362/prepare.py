from pathlib import Path,PurePosixPath
import subprocess,sys,tarfile
source,trial,identity,archive,dest,second,template,out=map(Path,sys.argv[1:])
with tarfile.open(archive) as tar:
    seen=set()
    for member in tar:
        if not member.isfile():continue
        full=PurePosixPath(member.name)
        assert not full.is_absolute() and len(full.parts)>1 and ".." not in full.parts
        p=dest.joinpath(*full.parts[1:])
        assert p not in seen
        p.parent.mkdir(parents=True,exist_ok=True)
        p.touch(exist_ok=False);seen.add(p)
        q=second.joinpath(*full.parts[1:])
        q.parent.mkdir(parents=True,exist_ok=True)
        q.touch(exist_ok=False)
    assert len(seen)==29126,len(seen)
g=out.parent/'candidate-full.go.txt'
subprocess.run(['patch','--batch','-o',str(g),str(source),str(trial)],check=True)
assert subprocess.check_output(['git','hash-object',str(g)],text=True).strip()==identity.read_text().strip()
def extract(s,new):
    start=s.index('func discoverSyncFiles(');stop=s.index('// syncDirectory is M6C',start)
    return s[start:stop].replace('func discoverSyncFiles(','func '+new+'(')
source_text=source.read_text()
i=source_text.index('type dirSyncSkip struct');j=source_text.index('\n}',i)+2
out.write_text(template.read_text()+'\n'+source_text[i:j]+'\n'+extract(source_text,'stockDiscover')+extract(g.read_text(),'candidateDiscover'))
g.unlink()
