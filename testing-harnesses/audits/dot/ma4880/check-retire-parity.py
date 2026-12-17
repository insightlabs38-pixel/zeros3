"""Hold if the original retire-all suite regresses vs the untouched owner."""
import os, re, subprocess, sys
from pathlib import Path

out,stock,candidate=map(Path,sys.argv[1:])
pattern="^Test(AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|DF121RestoreDifferential)$"
all_status={}
for name,binary in [("stock",stock),("candidate",candidate)]:
    proc=subprocess.run([str(binary),"-test.count=1","-test.v","-test.run",pattern],
                        env=dict(os.environ,ZEROS3_G1_RETIRE_ALL="1"),
                        stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    log=proc.stdout.decode()
    (out/f"retire-{name}.log").write_text(log)
    print(f"=== {name} exit {proc.returncode} ===",flush=True)
    print(log,flush=True)
    statuses={name:status for status,name in re.findall(r"^--- (PASS|FAIL|SKIP): (Test[^ ]+) ",log,re.M)}
    all_status[name]=statuses,proc.returncode
expected={"TestAuthorityClosureSyncReplication","TestAuthorityReplicationToNewAndOldDestinations","TestDF121RestoreDifferential"}
s,rc=all_status["stock"]
assert set(s)==expected and all_status["candidate"]==(s,rc)
if rc==0:
    assert set(s.values())=={"PASS"}
    print("RETIRE_ALL_COMPATIBILITY: both arms passed")
else:
    assert rc==1
    assert s=={name:"FAIL" if name=="TestAuthorityClosureSyncReplication" else "PASS" for name in expected}
    for name in ("stock","candidate"):
        f=(out/f"retire-{name}.log").read_text()
        assert "fixture base bytes are missing" in f
    print("RETIRE_ALL_COMPATIBILITY: no new failure; both arms reproduce the original pre-replication fixture failure")
