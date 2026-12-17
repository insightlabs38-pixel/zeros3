#!/usr/bin/env python3
"""Read-only recovery check. Verifies receipt/log pairs; does not replay tests."""
from pathlib import Path
import argparse
import hashlib
import json
import re

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("stage",nargs="+",help="one or more maNNNN stage names")
    p.add_argument("--owner",default="owner-df119120",help="pinned owner directory")
    p.add_argument("--require",default="",help="comma-separated phase labels required for a selected seal")
    p.add_argument("--require-run-pin",action="store_true",help="require the stage launcher to explicitly name this owner and engine")
    o=p.parse_args()
    if not re.fullmatch(r"owner-df[0-9]+",o.owner):
        raise SystemExit("select a known pinned owner directory")
    root=Path(__file__).resolve().parent.parent
    pin=root/o.owner
    spec=json.loads((pin/"manifest.json").read_text())
    engine=(pin/"upstream/zeros3.go").read_bytes()
    got=hashlib.sha1(f"blob {len(engine)}\0".encode()+engine).hexdigest()
    if got!=spec["engine"]:
        raise SystemExit("wrong engine bytes for the supplied pin")
    labels={x for x in o.require.split(",") if x}
    failed=False
    for name in o.stage:
        if not re.fullmatch(r"ma[0-9]+",name):
            raise SystemExit("invalid stage name")
        stage=root/name
        raw=stage/"raw"
        ok={}
        bad=[]
        if stage.is_symlink() or raw.is_symlink():
            raise SystemExit("stage and receipt directory must not be symlinks")
        launcher=stage/"run.sh"
        launcher_pin="unrecorded"
        owns_stage=False
        if not launcher.is_symlink() and launcher.is_file():
            script=launcher.read_text()
            ids=set(re.findall(r"(?<![a-zA-Z0-9_-])owner-df[0-9]+(?![a-zA-Z0-9_-])",script))
            if ids:
                owns_stage=ids=={o.owner} and bool(re.search(r"\b"+re.escape(got)+r"\b",script))
                launcher_pin="matched" if owns_stage else "mismatched"
        if launcher_pin=="mismatched" or (o.require_run_pin and not owns_stage):
            bad.append("launcher-owner-pin")
        for receipt in sorted(raw.glob("*.log.*.sha256")):
            prefix,phase=receipt.name.rsplit(".log.",1)
            label=phase.removesuffix(".sha256")
            if label.endswith("-artifact"):
                continue
            if receipt.is_symlink():
                bad.append(receipt.name)
                continue
            try:
                fields=receipt.read_text().strip().split()
            except (OSError, UnicodeError):
                bad.append(receipt.name)
                continue
            if len(fields)!=2:
                bad.append(receipt.name)
                continue
            f=raw/(prefix+".log")
            key,expected=fields
            if (f.is_symlink() or not f.is_file() or
                not re.fullmatch(r"[0-9a-f]{64}",key) or
                not re.fullmatch(r"[0-9a-f]{64}",expected) or digest(f)!=expected):
                bad.append(receipt.name)
            elif re.search(r"(?:^|[-_])(?:focus|race)$",label) and "testing: warning: no tests to run" in f.read_text(errors="replace").splitlines():
                bad.append(receipt.name)
            else:
                ok[label]={"log":f.name,"input_fingerprint":key,"log_sha256":expected}
        mark=stage/"run.exit"
        exit_ok=mark.is_file() and not mark.is_symlink() and mark.read_text().strip()=="0"
        missing=sorted(labels-ok.keys())
        state="recorded_complete" if exit_ok and ok and not missing and not bad else "needs_review"
        print(json.dumps({"stage":name,"owner_checked":spec["revision"],"result":state,
                          "phase_receipts":ok,"bad_receipts":bad,"missing_required":missing,"launcher_owner_pin":launcher_pin},sort_keys=True))
        failed |= state!="recorded_complete"
    return int(failed)

if __name__=="__main__":
    raise SystemExit(main())
