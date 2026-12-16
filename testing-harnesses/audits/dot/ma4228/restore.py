"""Regenerate previously proven Go inputs, not tests or compiled binaries."""
import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

root=Path(__file__).resolve().parent.parent
os.chdir(root)
owner=root/"ma3984/upstream/zeros3.go"
gofmt=root.parent/"toolchain/go/bin/gofmt"
expected=json.loads((root/"ma4228/expected.json").read_text())
assert hashlib.sha1(f"blob {owner.stat().st_size}\0".encode()+owner.read_bytes()).hexdigest()=="f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e"

def run(*args):
    subprocess.run([str(x) for x in args],check=True)
def py(script,*a):
    run(sys.executable,root/script,*a)
def fmt(*p):
    run(gofmt,"-w",*p)
def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f,"sha256").hexdigest()

def install_if_absent(src,dst):
    if dst.is_file() and not dst.is_symlink():
        if sha(dst)==sha(src):
            return "already exact"
        raise RuntimeError(f"Refuse to overwrite different existing input {dst.relative_to(root)}")
    if dst.exists() or dst.is_symlink():
        raise RuntimeError(f"Refuse non-regular destination {dst.relative_to(root)}")
    dst.parent.mkdir(exist_ok=True,parents=True)
    with tempfile.NamedTemporaryFile(prefix=".verified-input-",dir=dst.parent,delete=False) as tmp:
        q=Path(tmp.name)
        with src.open("rb") as f:
            shutil.copyfileobj(f,tmp)
    try:
        if sha(q)!=sha(src):raise RuntimeError("copy did not retain verification")
        # No overwriting, even if some unrelated process ignored the audit lock.
        os.link(q,dst)
    finally:
        q.unlink()
    return "restored"

def candidate_4196(d,g,t):
    instrument,cold,longfew,derived,trace=[d/name for name in ("inst","cold","short","derived","trace")]
    py("ma4156/instrument.py",owner,instrument)
    py("ma4172/generate.py",instrument,g)
    py("ma4106/probe.py",root/"ma4076/ma4076_test.go",derived)
    py("ma4136/probe.py",derived,trace)
    py("ma4156/probe.py",trace,cold)
    fmt(cold)
    py("ma4172/probe.py",cold,longfew)
    fmt(longfew)
    py("ma4196/probe.py",longfew,t)

def candidate_4204(d,g,t):
    inline,ext,aligned,t1,t2=[d/name for name in ("inline","external","aligned","t1","t2")]
    py("ma4176/generate.py",owner,inline)
    py("ma4188/generate.py",inline,ext)
    py("ma4202/generate.py",ext,aligned)
    py("ma4204/generate.py",aligned,g)
    py("ma4188/probe.py",root/"ma4176/ma4176_test.go",t1)
    fmt(t1)
    py("ma4202/probe.py",t1,t2)
    fmt(t2)
    py("ma4204/probe.py",t2,t)

def candidate_4198(d,g,t):
    modes,bounded,raw=[d/name for name in ("modes","bounded","precursor")]
    py("ma4170/generate.py",owner,modes)
    py("ma4184/generate.py",modes,bounded)
    py("ma4198/generate.py",owner,bounded,raw,d/"zeros3_ma4198_stock_test.go")
    fmt(d/"zeros3_ma4198_stock_test.go")
    # Final published patch includes the checked producer stamp. Nothing is rerun.
    run("patch","--silent","--batch","-o",g,owner,root/"ma4198/candidate-bounded-raw-pack-sampler.patch")
    py("ma4198/probe.py",root/"ma4184/ma4184_test.go",t)

def rebuild(stage,base,out,done):
    if stage in done:return
    d=base/stage
    d.mkdir()
    g,t=d/"zeros3.go",d/"audit_history_prune_typed_test.go"
    if stage=="ma4196":candidate_4196(d,g,t)
    elif stage=="ma4204":candidate_4204(d,g,t)
    elif stage=="ma4198":candidate_4198(d,g,t)
    else:
        previous="ma4208" if stage=="ma4218" else "ma4196"
        rebuild(previous,base,out,done)
        gs,ts=base/previous/g.name,base/previous/t.name
        args=[root/"ma4208/geometry.inc"] if stage=="ma4208" else []
        py(f"{stage}/generate.py",gs,*args,g)
        py(f"{stage}/probe.py",ts,t)
    fmt(g,t)
    for name,digest in expected[stage].items():
        got=sha(d/name)
        if got!=digest:raise RuntimeError(f"Wrong {stage}/{name}: {got}, expected {digest}")
        if out:
            marker=root/stage/"run.exit"
            if not marker.is_file() or marker.read_text().strip()!="0":
                raise RuntimeError(f"Refuse to install missing-success-stage source {stage}")
            result=install_if_absent(d/name,root/stage/"src"/name)
        else:result="verified"
        print(stage,name,result,got)
    done.add(stage)

def main():
    a=argparse.ArgumentParser(description=__doc__)
    a.add_argument("--restore-missing",action="store_true")
    a.add_argument("stages",nargs="+",choices=sorted(expected))
    v=a.parse_args()
    lock=None
    try:
        if v.restore_missing:
            lock=(root/"native-stage-0329.lock").open("a+b")
            fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        with tempfile.TemporaryDirectory(prefix="ma4228-verified-",dir="/tmp") as tmp:
            done=set()
            for stage in v.stages:
                rebuild(stage,Path(tmp),v.restore_missing,done)
    finally:
        if lock:lock.close()
if __name__=="__main__":main()
