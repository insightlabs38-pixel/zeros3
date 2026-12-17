from pathlib import Path
import hashlib
import re
import sys
out=Path(sys.argv[1])
raw=out/"raw"
log=raw/"owner-focus.log.owner-focus.attempt.mVc9fU"
expected=("DF118RetireGraceFromRetirement","DF118CleanRule","DF118EconomicCleaner","DF118OnlineBundleHold","DF22RemoteOffloadReadRecallCollect")
for path,receipt in [(log,"legacy-focus-group-log.sha256"),(out/"tmp"/"owner-focus.test","legacy-focus-binary.sha256")]:
    assert hashlib.file_digest(path.open("rb"),"sha256").hexdigest()==(raw/receipt).read_text().strip(),path
assert re.fullmatch("[0-9a-f]{40}\\n",(raw/"legacy-focus-engine.blob").read_text())
assert (raw/"engine.blob").read_bytes()==(raw/"legacy-focus-engine.blob").read_bytes()
assert len((raw/"legacy-focus-input.sha256").read_text().split())>=2
lines=log.read_text().splitlines()
passed=set()
failed=[]
for line in lines:
    if line.startswith("--- PASS: Test"):passed.add(line.split()[2].removeprefix("Test"))
    if line.startswith("--- FAIL: Test"):failed.append(line.split()[2])
assert passed==set(expected),sorted(passed)
assert failed==["TestMA4956DecisionMapExact"],failed
assert any("Bundles:0" in line for line in lines if "need genuine offload" in line)
for name in expected:
    print("Reused PASS: Test"+name)
print("Original executable and five passing groups match the unchanged engine stamp.")
