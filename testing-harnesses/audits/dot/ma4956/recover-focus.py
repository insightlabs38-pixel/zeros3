from pathlib import Path
import gzip
import hashlib
import os
import re
import sys
out=Path(sys.argv[1])
raw=out/"raw"
log=raw/"owner-focus.log.owner-focus.attempt.mVc9fU"
expected=("DF118RetireGraceFromRetirement","DF118CleanRule","DF118EconomicCleaner","DF118OnlineBundleHold","DF22RemoteOffloadReadRecallCollect")
binary=out/"tmp"/"owner-focus.test"
with log.open("rb") as src:
    assert hashlib.file_digest(src,"sha256").hexdigest()==(raw/"legacy-focus-group-log.sha256").read_text().strip()
if binary.is_file() and not binary.is_symlink():
    with binary.open("rb") as src:
        got=hashlib.file_digest(src,"sha256").hexdigest()
else:
    archive=binary.with_name(binary.name+".gz")
    if archive.is_symlink():
        dest=Path(os.readlink(archive))
        assert re.fullmatch(r"/tmp/zeros3-fingerprinted-tests\.[a-z0-9_]{8}/owner-focus\.test\.gz",str(dest))
        assert dest.is_file() and not dest.is_symlink() and not dest.parent.is_symlink()
    with gzip.open(archive,"rb") as src:
        got=hashlib.file_digest(src,"sha256").hexdigest()
assert got==(raw/"legacy-focus-binary.sha256").read_text().strip(),binary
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
