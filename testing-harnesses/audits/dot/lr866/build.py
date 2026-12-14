#!/usr/bin/env python3
from hashlib import sha256
from contextlib import closing
import json
from pathlib import Path
import shutil
import sqlite3
import tarfile

workspace=Path(__file__).resolve().parents[1]
base=workspace/"lr866"
out=base/"tmp"/"snap"
out.mkdir(parents=True,exist_ok=True)
raw=base/"raw"
families={
 "curl":[workspace/"lr737"/"fixture"/f"curl-8.{i}.0.tar.gz" for i in range(19,25)],
 "libarchive":[workspace/"lr803"/"fixture"/f"libarchive-3.8.{i}.tar.gz" for i in range(7,10)],
}
ext={".c",".h",".cpp",".hpp",".cxx",".txt",".md",".rst",".cmake"}

def tree(path, only=None):
    result={}
    with tarfile.open(path,"r:gz") as f:
        for t in f:
            _,_,p=t.name.partition("/")
            if not t.isfile() or not 300<=t.size<=32<<10 or Path(p).suffix not in ext:
                continue
            if only is not None and p not in only:
                continue
            if not p or p in result:
                raise ValueError("invalid repeated archive member")
            b=f.extractfile(t).read()
            if len(b)!=t.size:
                raise ValueError("short tar member")
            result[p]=b
    return result

def dbproof(file,expected):
    data=file.read_bytes()
    if len(data)>12<<20:
        raise ValueError("database allocation exceeded fixture bound")
    with closing(sqlite3.connect(f"file:{file}?mode=ro",uri=True)) as db:
        assert db.execute("PRAGMA integrity_check").fetchall()==[("ok",)]
        rows=db.execute("SELECT path,body,sha FROM release ORDER BY path").fetchall()
        assert len(rows)==len(expected)
        h=sha256()
        for p,b,s in rows:
            assert b==expected[p] and sha256(b).digest()==s
            k=p.encode()
            h.update(len(k).to_bytes(4,"little"));h.update(k);h.update(s)
    return (len(data),sha256(data).hexdigest(),h.hexdigest())

proofs=[]
for fam,paths in families.items():
    first=tree(paths[0])
    selected=set()
    count=0
    for k in sorted(first,key=lambda k:sha256(k.encode()).digest()):
        b=first[k]
        if count+len(b)>5<<20:
            continue
        selected.add(k)
        count+=len(b)
    assert count>=2<<20 and len(selected)>=350
    file=out/(fam+"-writer.tmp")
    if file.exists():
        file.unlink()
    prior={}
    with closing(sqlite3.connect(file)) as db:
        db.execute("PRAGMA page_size=4096")
        db.execute("PRAGMA journal_mode=DELETE")
        db.execute("PRAGMA auto_vacuum=NONE")
        db.execute("CREATE TABLE release(path TEXT PRIMARY KEY, body BLOB NOT NULL, sha BLOB NOT NULL) WITHOUT ROWID")
        for i,arc in enumerate(paths):
            cohort=tree(arc,selected)
            add={k:v for k,v in cohort.items() if prior.get(k)!=v}
            remove=set(prior)-set(cohort)
            if i>0:
                assert add or remove,"release has no edits"
            with db:
                db.executemany("DELETE FROM release WHERE path=?",[(k,) for k in sorted(remove)])
                db.executemany("INSERT OR REPLACE INTO release VALUES(?,?,?)",[(k,add[k],sha256(add[k]).digest()) for k in sorted(add)])
            for shape in ("incremental","vacuum"):
                dest=out/f"{fam}-{shape}-{i}.db"
                temp=dest.with_suffix(".publish")
                if temp.exists():
                    temp.unlink()
                if shape=="incremental":
                    shutil.copyfile(file,temp)
                else:
                    db.execute("VACUUM INTO ?",(str(temp),))
                size,digest,table=dbproof(temp,cohort)
                temp.replace(dest)
                proofs.append({"fixture":dest.name,"release":arc.name,"cohort":len(cohort),
                     "changed":len(add),"deleted":len(remove),"bytes":size,"sha256":digest,"logical_rows":table})
            assert proofs[-1]["logical_rows"]==proofs[-2]["logical_rows"]
            prior=cohort
    file.unlink()
assert len(proofs)==18
tmp=raw/"fixtures.tmp"
tmp.write_text(json.dumps({"sqlite":sqlite3.sqlite_version,"page_bytes":4096,"exact_db_snapshots":18,"fixtures":proofs},indent=2)+"\n")
tmp.replace(raw/"fixtures.json")
