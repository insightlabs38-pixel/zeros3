#!/usr/bin/env python3
"""Prove stable keys on relocation and invalidation on changed bytes/options."""
import subprocess
import sys
from pathlib import Path
import tempfile
tool=Path(__file__).with_name("hash-phase-inputs.py")
def key(*a,ok=True):
    p=subprocess.run([sys.executable,str(tool),*a],capture_output=True,text=True,check=False)
    assert (p.returncode==0)==ok,(p.returncode,p.stdout,p.stderr)
    return p.stdout.strip()
with tempfile.TemporaryDirectory() as d:
    root=Path(d)
    a,b=root/"one",root/"two"
    a.mkdir();b.mkdir()
    x,y=a/"source.go",b/"different-name.go"
    x.write_bytes(b"package main\n");y.write_bytes(x.read_bytes())
    a1=key("--file",f"source={x}","--value","go=1.27")
    assert a1==key("--value","go=1.27","--file",f"source={y}")
    assert a1!=key("--file",f"source={y}","--value","go=1.27.1")
    assert a1!=key("--file",f"second={y}","--value","go=1.27")
    y.write_bytes(b"package main\n\n")
    assert a1!=key("--file",f"source={y}","--value","go=1.27")
    key("--file",f"source={x}","--file",f"source={x}",ok=False)
print("logical labels + bytes stable across relocation and invalidated by actual differences")
