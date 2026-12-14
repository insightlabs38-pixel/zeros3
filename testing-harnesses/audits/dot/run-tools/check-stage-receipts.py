#!/usr/bin/env python3
"""Check published/native prerequisites without fabricating local success receipts."""
import argparse
import json
from pathlib import Path
import subprocess
import sys

def readiness(queue, names):
    states = {item["stage"]: item["status"] for item in queue}
    return {name: states.get(name, "untracked") for name in names}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("workspace",type=Path)
    p.add_argument("stages",nargs="+")
    p.add_argument("--pins",type=Path)
    a=p.parse_args()
    root=a.workspace.resolve()
    source=root/"recovery-pack-audit/resume-maintenance.py"
    result=subprocess.run([sys.executable,str(source),str(root),"--json",
        *(("--pins",str(a.pins.resolve())) if a.pins else ())],check=True,capture_output=True,text=True)
    states=readiness(json.loads(result.stdout),a.stages)
    for name,state in states.items():
        print(f"{name}: {state}")
    return 0 if all(s in {"durable_reuse","native_complete_unpublished"} for s in states.values()) else 75

if __name__=="__main__":
    raise SystemExit(main())
