#!/usr/bin/env python3
"""Replay a pinned active-input manifest from an authorized local Git checkout.

No network access, fetch, ref mutation or credentials. Missing Git objects must
be provided through the authorized connector or ordinary checkout access.
"""
import argparse, hashlib, json, pathlib, subprocess, tempfile, os, io, tarfile, re
ROOT="testing-harnesses/audits/dot/"
def blob_sha(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def path_parts(v):
    q=pathlib.PurePosixPath(v)
    if q.is_absolute() or not q.parts or ".." in q.parts or "\\" in v or "\0" in v:raise ValueError("unsafe manifest path")
    return q.parts
def inside(root,v):
    q=root.joinpath(*path_parts(v))
    # Manifest targets are scratch-owned. Refuse symlink traversal instead of
    # following it to an unexpected existing file or directory.
    at=root
    for part in path_parts(v):
        at=at/part
        if at.is_symlink():raise ValueError("symlink in output path: "+v)
    return q
def exact_hex(v):
    if not isinstance(v,str) or not re.fullmatch(r"[0-9a-f]{40}",v):raise ValueError("invalid object identity")
    return v
def read_manifest(path,expected):
    b=path.read_bytes()
    if expected and blob_sha(b)!=exact_hex(expected):raise ValueError("manifest blob mismatch")
    d=json.loads(b);exact_hex(d["owner"]);exact_hex(d["blob"])
    seen=set();rows=[]
    for r in d["rows"]:
        local,remote,want=r["local"],r["remote"],exact_hex(r["sha"])
        path_parts(local);path_parts(remote)
        if not remote.startswith(ROOT):raise ValueError("remote path outside audit namespace")
        if local in seen:raise ValueError("duplicate local mapping")
        seen.add(local);rows.append((local,remote,want))
    return d,rows
def git(repo,*args):return subprocess.check_output(["git","-C",str(repo),*args])
def tree_map(repo,commit):
    result={}
    for line in git(repo,"ls-tree","-rz",commit,ROOT).split(b"\0"):
        if not line:continue
        head,name=line.split(b"\t",1);mode,kind,sha=head.split()
        if kind==b"blob":result[name.decode()]=sha.decode()
    return result
def atomic_write(path,b):
    path.parent.mkdir(parents=True,exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent,prefix=".restore-",delete=False) as f:
        tmp=pathlib.Path(f.name)
        try:
            f.write(b);f.flush();os.fsync(f.fileno())
        except BaseException:
            tmp.unlink(missing_ok=True);raise
    try:os.replace(tmp,path)
    finally:tmp.unlink(missing_ok=True)
def main():
    p=argparse.ArgumentParser()
    p.add_argument("--manifest",type=pathlib.Path,required=True);p.add_argument("--manifest-blob")
    p.add_argument("--repo",type=pathlib.Path);p.add_argument("--commit")
    p.add_argument("--out",type=pathlib.Path,required=True);p.add_argument("--owner-out",type=pathlib.Path)
    p.add_argument("--check-only",action="store_true");a=p.parse_args()
    d,rows=read_manifest(a.manifest,a.manifest_blob)
    if a.out.is_symlink():raise ValueError("output root is symlink")
    root=a.out.resolve()
    # First validate every destination path and every existing file without writes.
    bad=[];matches=0
    for local,remote,want in rows:
        q=inside(root,local)
        if q.is_file() and blob_sha(q.read_bytes())==want:matches+=1
        else:bad.append((local,remote,want))
    if a.check_only:
        print(json.dumps(dict(checkpoint=d.get("checkpoint"),rows=len(rows),matches=matches,mismatch=[x[0] for x in bad])))
        return 0 if not bad else 2
    if not a.repo or not a.commit:raise ValueError("--repo and exact --commit are required to restore")
    commit=exact_hex(a.commit)
    if git(a.repo,"rev-parse",commit+"^{commit}").decode().strip()!=commit:raise ValueError("commit mismatch")
    tree=tree_map(a.repo,commit)
    for local,remote,want in rows:
        if tree.get(remote)!=want:raise ValueError("published tree mismatch: "+remote)
    # Restore only absent/changed paths, in bounded immutable archive batches.
    # Any recipe or artifact with non-text bytes is carried verbatim.
    count=0
    for k in range(0,len(bad),64):
        batch=bad[k:k+64];paths=sorted({r[1] for r in batch})
        data=git(a.repo,"archive",commit,"--",*paths)
        with tarfile.open(fileobj=io.BytesIO(data),mode="r:") as tf:
            content={}
            for remote in paths:
                m=tf.getmember(remote)
                if not m.isfile():raise ValueError("non-file archive item")
                content[remote]=tf.extractfile(m).read()
            for local,remote,want in batch:
                b=content[remote]
                if blob_sha(b)!=want:raise ValueError("fetched blob mismatch: "+remote)
                atomic_write(inside(root,local),b);count+=1
    for local,remote,want in rows:
        if blob_sha(inside(root,local).read_bytes())!=want:raise ValueError("postrestore mismatch: "+local)
    if a.owner_out:
        # Owner output is explicit and must live under the chosen scratch root.
        owner_rel=a.owner_out.relative_to(root)
        q=inside(root,owner_rel.as_posix())
        b=git(a.repo,"show",d["owner"]+":zeros3.go")
        if blob_sha(b)!=d["blob"]:raise ValueError("owner blob mismatch")
        atomic_write(q,b)
    print(json.dumps(dict(checkpoint=d.get("checkpoint"),rows=len(rows),already_exact=matches,restored=count,owner=d["owner"],blob=d["blob"])))
    return 0
if __name__=="__main__":raise SystemExit(main())
