"""Regenerate post-MA4240 exact Go inputs without running any test."""
import argparse
import fcntl
import importlib.util
import json
from pathlib import Path
import shutil
import tempfile

here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("ma4240",here.parent/"ma4240/restore.py")
previous=importlib.util.module_from_spec(spec)
spec.loader.exec_module(previous)
old=previous.old
root=previous.root
G,T=previous.G,previous.T
wanted=json.loads((here/"expected.json").read_text())
parents={"ma4230":["ma4222"],"ma4236":["ma4198","ma4220"],"ma4238":["ma4226"],"ma4244":["ma4216"],"ma4252":["ma4236"]}

def regenerate(stage,tmp,done,prev_done,earlier_done):
    if stage in done:
        return
    if stage not in wanted:
        previous.rebuild(stage,tmp,earlier_done,prev_done)
        return
    for p in parents[stage]:
        regenerate(p,tmp,done,prev_done,earlier_done)
    d=tmp/stage
    d.mkdir()
    def copy(a,b):
        shutil.copyfile(a,d/b)
    if stage=="ma4230":
        copy(tmp/"ma4222"/G,G)
        old.py("ma4230/probe.py",tmp/"ma4222"/T,d/T)
        copy(root/"ma4230/client_test.go","zeros3_ma4230_client_test.go")
    if stage=="ma4236":
        old.py("ma4236/generate.py",tmp/"ma4198"/G,d/"precursor.go")
        old.py("ma4236/probe.py",d/"precursor.go",tmp/"ma4198/zeros3_ma4198_stock_test.go",tmp/"ma4220"/T,
               d/G,d/"zeros3_ma4236_stock_test.go",d/T)
        (d/"zeros3_ma4236_cache_test.go").write_text((root/"ma4220/cache_test.go").read_text().replace("ma4220SetCache","ma4236SetCache"))
    if stage=="ma4238":
        old.py("ma4238/generate.py",tmp/"ma4226"/G,d/G)
        old.py("ma4238/probe.py",tmp/"ma4226"/T,d/T)
    if stage=="ma4244":
        old.py("ma4216/generate.py",old.owner,d/"precursor.go",d/"zeros3_ma4244_serialized_test.go")
        p=d/"zeros3_ma4244_serialized_test.go"
        p.write_text(p.read_text().replace("ma4216StockRecipe","ma4244SerializedRecipe"))
        old.py("ma4244/generate.py",d/"precursor.go",d/"unstamped.go",d/"zeros3_ma4244_stock_test.go")
        old.run("patch","--silent","--batch","-o",d/G,old.owner,root/"ma4244/candidate-single-parquet-parse-bounded-pad.patch")
        old.py("ma4244/probe.py",tmp/"ma4216"/T,d/T)
        old.py("ma4118/helpers.py",root/"ma4090/ma4090_test.go",d/"zeros3_ma4244_footprint_test.go")
        copy(root/"ma4244/matrix_test.go","zeros3_ma4244_matrix_test.go")
    if stage=="ma4252":
        old.py("ma4252/generate.py",tmp/"ma4236"/G,d/G)
        old.py("ma4252/probe.py",tmp/"ma4236"/T,d/T)
        for n in ("stock","cache"):
            copy(tmp/f"ma4236/zeros3_ma4236_{n}_test.go",f"zeros3_ma4252_{n}_test.go")
    old.fmt(*(d/n for n in sorted(wanted[stage])))
    for n,expected in wanted[stage].items():
        got=old.sha(d/n)
        if got!=expected:
            raise RuntimeError(f"{stage}/{n}: input hash mismatch {got}")
    done.add(stage)

def main():
    a=argparse.ArgumentParser(description=__doc__)
    a.add_argument("--restore-missing",action="store_true")
    a.add_argument("stages",nargs="+",choices=sorted(wanted))
    args=a.parse_args()
    lock=None
    try:
        if args.restore_missing:
            lock=(root/"native-stage-0329.lock").open("a+b")
            fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        with tempfile.TemporaryDirectory(prefix="zeros3-4264-inputs-",dir="/tmp") as scratch:
            tmp=Path(scratch)
            done,prev_done,earlier_done=set(),set(),set()
            for stage in args.stages:
                regenerate(stage,tmp,done,prev_done,earlier_done)
            pending=[]
            for stage in sorted(done|prev_done|earlier_done):
                if (root/stage/"run.exit").read_text().strip()!="0":
                    raise RuntimeError(f"unqualified prerequisite: {stage}")
                expected=(wanted if stage in done else previous.expected if stage in prev_done else old.expected)[stage]
                for n,digest in sorted(expected.items()):
                    # Previous stages may contain legitimate links and have their
                    # own explicit installation policy. Recover our new files only.
                    if stage not in done:
                        continue
                    target=root/stage/"src"/n
                    if args.restore_missing:
                        if target.is_symlink() or target.parent.is_symlink() or target.parent.parent.is_symlink():
                            raise RuntimeError(f"refuse a symlink destination: {stage}/{n}")
                        if target.exists() and (not target.is_file() or old.sha(target)!=digest):
                            raise RuntimeError(f"refuse conflicting source: {stage}/{n}")
                    pending.append((stage,n,digest,target))
            for stage,n,digest,target in pending:
                status=old.install_if_absent(tmp/stage/n,target) if args.restore_missing else "verified"
                print(stage,n,status,digest)
    finally:
        if lock: lock.close()

if __name__=="__main__":
    main()
