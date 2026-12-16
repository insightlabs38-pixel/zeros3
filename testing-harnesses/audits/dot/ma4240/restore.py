"""Byte-exact DF110/111 resume inputs; never runs or repeats Go tests."""
import argparse
import fcntl
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("ma4228",here.parent/"ma4228/restore.py")
old=importlib.util.module_from_spec(spec)
spec.loader.exec_module(old)
root=old.root
expected=json.loads((here/"expected.json").read_text())
G,T="zeros3.go","audit_history_prune_typed_test.go"
parents={"ma4212":"ma4196","ma4216":"ma4204","ma4220":"ma4198",
         "ma4222":"ma4204","ma4224":"ma4218","ma4226":"ma4212"}

def rebuild(stage,tmp,old_done,done):
    if stage in done:
        return
    if stage not in expected:
        old.rebuild(stage,tmp,False,old_done)
        return
    parent=parents[stage]
    rebuild(parent,tmp,old_done,done)
    src=tmp/parent
    d=tmp/stage
    d.mkdir()
    def copy(key,replacement):
        shutil.copyfile(key,d/replacement)
    if stage=="ma4216":
        patch=root/stage/"candidate-split-parquet-recipe-input.patch"
        old.py(f"{stage}/generate.py",old.owner,d/"unstamped.go",d/"zeros3_ma4216_stock_test.go")
        old.run("patch","--silent","--batch","-o",d/G,old.owner,patch)
        old.py("ma4118/helpers.py",root/"ma4090/ma4090_test.go",d/"zeros3_ma4216_footprint_test.go")
    elif stage=="ma4220":
        copy(src/G,G)
        copy(root/"ma4220/cache_test.go","zeros3_ma4220_cache_test.go")
        copy(src/"zeros3_ma4198_stock_test.go","zeros3_ma4198_stock_test.go")
    else:
        extra=[root/"ma4224/base.inc"] if stage=="ma4224" else []
        old.py(f"{stage}/generate.py",src/G,*extra,d/G)
    old.py(f"{stage}/probe.py",src/T,d/T)
    files=sorted(expected[stage])
    if stage!="ma4220":
        old.fmt(*(d/n for n in files))
    else:
        old.fmt(d/T,d/"zeros3_ma4220_cache_test.go")
    for n in files:
        got=old.sha(d/n)
        if got!=expected[stage][n]:
            raise RuntimeError(f"{stage}/{n}: wrong input {got}")
    done.add(stage)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--restore-missing",action="store_true")
    p.add_argument("stages",nargs="+",choices=sorted(expected))
    a=p.parse_args()
    lock=None
    try:
        if a.restore_missing:
            lock=(root/"native-stage-0329.lock").open("a+b")
            fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        with tempfile.TemporaryDirectory(prefix="zeros3-inputs-4240-",dir="/tmp") as tmp:
            base=Path(tmp)
            done,old_done=set(),set()
            for stage in a.stages:
                if (root/stage/"run.exit").read_text().strip()!="0":
                    raise RuntimeError(f"{stage} not qualified")
                rebuild(stage,base,old_done,done)
            pending=[]
            for stage in sorted(old_done|done):
                if (root/stage/"run.exit").read_text().strip()!="0":
                    raise RuntimeError(f"{stage} prerequisite not qualified")
                files=expected[stage] if stage in done else old.expected[stage]
                for n,digest in sorted(files.items()):
                    src,dst=base/stage/n,root/stage/"src"/n
                    state="verified"
                    if a.restore_missing:
                        if dst.parent.is_symlink() or dst.parent.parent.is_symlink():
                            raise RuntimeError(f"Refuse symlink stage directory: {stage}")
                        if dst.is_symlink():
                            known=stage=="ma4220" and n=="zeros3_ma4198_stock_test.go"
                            if not known or dst.resolve()!=root/"ma4198/src/zeros3_ma4198_stock_test.go" or old.sha(dst)!=digest:
                                raise RuntimeError(f"Refuse unverified peer link: {stage}/{n}")
                            state="already exact verified peer"
                        elif dst.exists() and (not dst.is_file() or old.sha(dst)!=digest):
                            raise RuntimeError(f"Refuse conflicting input: {stage}/{n}")
                    pending.append((stage,n,digest,src,dst,state))
            for stage,n,digest,src,dst,state in pending:
                if a.restore_missing and state=="verified":
                    state=old.install_if_absent(src,dst)
                print(stage,n,state,digest)
    finally:
        if lock:
            lock.close()

if __name__=="__main__":
    main()
