from pathlib import Path
import hashlib,sys,tarfile

def sample(paths,scope):
    h=lambda x:hashlib.sha256(x.encode()).digest()
    selected=sorted(set(paths),key=lambda x:(h(x),x))[:1440]
    if len(selected)!=1440:raise ValueError("insufficient distinct names")
    return [scope+"/"+p for p in sorted(selected)]
if __name__=="__main__":
    archive,goroot,out=sys.argv[1:]
    root=Path(goroot)/"src"
    go=sample((p.relative_to(root).as_posix() for p in root.rglob("*.go") if p.is_file()),"go")
    with tarfile.open(archive) as t:
        zero=sample((m.name.split("/",1)[1] for m in t if m.isfile() and m.name.split("/",1)[1].startswith(("docs/","testing-harnesses/"))),"z")
    Path(out).write_text("\n".join(go+zero)+"\n")
