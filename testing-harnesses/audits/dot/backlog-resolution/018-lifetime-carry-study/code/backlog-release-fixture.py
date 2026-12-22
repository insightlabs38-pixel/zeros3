"""Create an owned immutable-revision source-history workload.

The data is from the caller's checkout only. No network, no remote writes.
Store one copy of each blob and emit chronological changed-key rows.
"""
import argparse
import pathlib
import subprocess

p = argparse.ArgumentParser()
p.add_argument("repo")
p.add_argument("pin")
p.add_argument("output")
args = p.parse_args()
out = pathlib.Path(args.output)
out.mkdir(parents=True, exist_ok=False)
def git(*params):
    return subprocess.check_output(["git", "-C", args.repo, *params])

# Fixed independent revision selection; 12 chronological samples, no
# outcome-dependent revisions. Restrict to paths present throughout so
# the trace does not invent unsupported deletion semantics.
revs = list(reversed(git("rev-list","--first-parent","--max-count=96",args.pin).decode().splitlines()[::8]))
if len(revs)<4:
    raise SystemExit("insufficient retained first-parent history")
records = []
for rev in revs:
    rows = {}
    for entry in git("ls-tree","-l",rev).decode().splitlines():
        meta,name=entry.split("\t",1)
        mode,kind,oid,size=meta.split()
        if kind!="blob":
            continue
        size=int(size)
        if name=="zeros3.go" and size<=8*1024*1024 or (
            name.endswith(".go") or name in ("go.mod","README.md","LICENSE")
        ) and size<=128*1024:
            rows[name]=(oid,size)
    records.append(rows)
paths=set.intersection(*(set(x) for x in records))
seen=set()
required={}
for tree in records:
    for key in paths:
        oid,size=tree[key]
        required[oid]=size
if sum(required.values())>200*1024*1024:
    # Avoid overspending the experiment's disposable disk budget.
    # Deterministic lexical path admission, not outcome-based.
    allowed=[]; cost=0; known=set()
    for key in sorted(paths,key=lambda x:(x!="zeros3.go",x)):
        d={tree[key][0]:tree[key][1] for tree in records}
        extra=sum(size for oid,size in d.items() if oid not in known)
        if cost+extra>200*1024*1024:
            continue
        allowed.append(key);cost+=extra;known.update(d)
    paths=set(allowed)
manifest=[];counts=[];prior={}
for i,tree in enumerate(records):
    n=0
    for key in sorted(paths):
        oid,size=tree[key]
        if prior.get(key)==oid:
            continue
        path=out/oid
        if oid not in seen:
            data=git("cat-file","blob",oid)
            if len(data)!=size:
                raise ValueError("blob length mismatch")
            path.write_bytes(data);seen.add(oid)
        manifest.append(f"{key}\t{i}\t{revs[i]}\t{oid}\t{size}\t{path.resolve()}")
        prior[key]=oid;n+=1
    counts.append(n)
(out/"manifest.tsv").write_text("\n".join(manifest)+"\n")
(out/"script.txt").write_text(",".join(f"putN:{n},passN:2,prune:2,clock:12h,passN:2" for n in counts if n)+",dissect:end,conv,dissect:fin")
(out/"revisions.txt").write_text("\n".join(revs)+"\n")
print("revisions",len(revs),"paths",len(paths),"changed_versions",len(manifest),"unique_blob_bytes",sum((out/x).stat().st_size for x in seen))
