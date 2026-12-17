#!/usr/bin/env python3
"""Synthetic negative recovery controls; never touches a real receipt."""
from pathlib import Path
import hashlib
import json
import shutil
import subprocess
import sys
import tempfile

with tempfile.TemporaryDirectory() as directory:
    stage=Path(directory)
    tools=stage/"run-tools";tools.mkdir()
    checker=tools/"inspect-checked-phases.py"
    shutil.copyfile(Path(__file__).with_name(checker.name),checker)
    pin=stage/"owner-df119120";(pin/"upstream").mkdir(parents=True)
    source=b"package main\n"
    (pin/"upstream/zeros3.go").write_bytes(source)
    engine=hashlib.sha1(f"blob {len(source)}\0".encode()+source).hexdigest()
    (pin/"manifest.json").write_text(json.dumps({"engine":engine,"revision":"fixture"}))
    root=stage/"ma0";raw=root/"raw";raw.mkdir(parents=True)
    log=raw/"stock-focus.log"
    receipt=raw/"stock-focus.log.stock-focus.sha256"
    (root/"run.exit").write_text("0\n")
    def store(content):
        log.write_bytes(content)
        receipt.write_text("d"*64+" "+hashlib.sha256(content).hexdigest()+"\n")
    def inspect(expected,labels="stock-focus",*extra):
        p=subprocess.run([sys.executable,str(checker),"ma0","--require",labels,*extra],capture_output=True,check=False)
        assert p.returncode==expected,(p.returncode,p.stdout,p.stderr)
        return json.loads(p.stdout)
    store(b"--- PASS: TestChosen\nPASS\n");inspect(0)
    log.write_bytes(b"changed receipt payload\n");assert inspect(1)["bad_receipts"]
    store(b"testing: warning: no tests to run\nPASS\n");assert inspect(1)["bad_receipts"]
    store(b"--- PASS: TestChosen\nPASS\n");assert inspect(1,"stock-focus,race")["missing_required"]==["race"]
    receipt.write_text("truncated marker\n");assert inspect(1)["bad_receipts"]
    store(b"--- PASS: TestChosen\nPASS\n")
    assert inspect(1,"stock-focus","--require-run-pin")["launcher_owner_pin"]=="unrecorded"
    launcher=root/"run.sh"
    launcher.write_text(f'pin=owner-df121122/upstream; engine={engine}\n')
    assert inspect(1)["launcher_owner_pin"]=="mismatched"
    launcher.write_text('pin=owner-df119120/upstream; engine='+'0'*40+'\n')
    assert inspect(1)["launcher_owner_pin"]=="mismatched"
    launcher.write_text(f'pin=owner-df119120/upstream; engine={engine}\n')
    assert inspect(0,"stock-focus","--require-run-pin")["launcher_owner_pin"]=="matched"
    print("exact log, changed log, empty-pass, missing race, truncated marker, absent pin, wrong owner, wrong engine, matched pin: exact")
